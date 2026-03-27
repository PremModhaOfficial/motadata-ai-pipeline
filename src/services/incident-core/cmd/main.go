// Package main is the entry point for the incident-core-service.
// It wires all dependencies, registers NATS subscriptions, and handles graceful shutdown.
// [traces-to: scaffold]
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	sdkdb "github.com/motadata/platform/pkg/sdk/database"
	"github.com/motadata/platform/pkg/sdk/health"
	sdknats "github.com/motadata/platform/pkg/sdk/nats"
	sdkotel "github.com/motadata/platform/pkg/sdk/otel"
	"github.com/motadata/platform/services/incident-core/internal/adapters/nats"
	"github.com/motadata/platform/services/incident-core/internal/adapters/postgres"
	"github.com/motadata/platform/services/incident-core/internal/application"
	"github.com/motadata/platform/services/incident-core/internal/domain"

	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ---- Configuration from environment ----
	natsURL := envOrDefault("NATS_URL", "nats://localhost:4222")
	dbDSN := envOrDefault("DATABASE_URL", "postgres://localhost:5432/motadata_incident?sslmode=disable")
	authMode := envOrDefault("AUTH_MODE", "dev")
	otelEndpoint := envOrDefault("OTEL_ENDPOINT", "localhost:4318")

	slog.Info("starting incident-core-service",
		"nats_url", natsURL,
		"auth_mode", authMode,
	)

	// ---- OTel Init ----
	telemetry, err := sdkotel.NewTelemetry(ctx, "incident-core-service",
		sdkotel.WithEndpoint(otelEndpoint),
		sdkotel.WithInsecure(),
	)
	if err != nil {
		slog.Error("failed to init telemetry", "error", err)
		os.Exit(1)
	}

	// ---- PostgreSQL Pool ----
	pool, err := sdkdb.NewPool(ctx, dbDSN)
	if err != nil {
		slog.Error("failed to create database pool", "error", err)
		os.Exit(1)
	}

	// ---- NATS Client ----
	nc, err := sdknats.NewNATSClient(ctx, sdknats.WithURL(natsURL))
	if err != nil {
		slog.Error("failed to connect to NATS", "error", err)
		os.Exit(1)
	}

	// ---- EnsureStream for domain events ----
	streamCfg := sdknats.BuildStreamConfig("INCIDENT_CORE", "incident-core")
	streamCfg.Replicas = replicaCount()
	if err := nc.EnsureStream(ctx, streamCfg); err != nil {
		slog.Error("failed to ensure stream", "error", err)
		os.Exit(1)
	}

	// ---- Wire Dependencies ----
	devMode := strings.EqualFold(authMode, "dev")

	incidentRepo := postgres.NewIncidentRepo()
	auditRepo := postgres.NewAuditRepo()
	linkRepo := postgres.NewLinkRepo()
	presetRepo := postgres.NewFilterPresetRepo()
	publisher := nats.NewPublisher(nc)
	domainSvc := domain.NewService()

	incidentApp := application.NewIncidentAppService(pool, incidentRepo, auditRepo, publisher, domainSvc)
	auditApp := application.NewAuditAppService(pool, auditRepo)
	linkApp := application.NewLinkAppService(pool, linkRepo)
	presetApp := application.NewFilterPresetAppService(pool, presetRepo)

	// ---- Register NATS RPC Handlers ----
	handler := nats.NewHandler(nc, incidentApp, auditApp, linkApp, presetApp)
	if err := handler.RegisterAll(); err != nil {
		slog.Error("failed to register NATS handlers", "error", err)
		os.Exit(1)
	}

	// ---- Register Event Handlers (from collab and SLA services) ----
	eventHandler := nats.NewEventHandler(nc)
	if err := eventHandler.RegisterAll(ctx); err != nil {
		slog.Warn("failed to register event handlers (upstream streams may not exist)", "error", err)
	}

	// suppress unused import for dev mode flag
	_ = devMode

	// ---- Health Server ----
	hs := health.NewHealthServer(nc, pool)

	slog.Info("incident-core-service started successfully")

	// ---- Graceful Shutdown ----
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	<-sigCh

	slog.Info("shutting down incident-core-service")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15_000_000_000)
	defer shutdownCancel()

	if err := hs.Shutdown(shutdownCtx); err != nil {
		slog.Error("health server shutdown error", "error", err)
	}
	if err := nc.Drain(); err != nil {
		slog.Error("NATS drain error", "error", err)
	}
	pool.Close()
	if err := telemetry.Shutdown(shutdownCtx); err != nil {
		slog.Error("telemetry shutdown error", "error", err)
	}

	slog.Info("incident-core-service stopped")
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func replicaCount() int {
	env := os.Getenv("ENVIRONMENT")
	if env == "production" || env == "staging" {
		return 3
	}
	return 1
}

// Ensure jetstream import is used at build time.
var _ jetstream.StreamConfig
