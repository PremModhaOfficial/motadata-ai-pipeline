// Package main is the entry point for the incident-config-service.
// [traces-to: scaffold]
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	sdkdb "github.com/motadata/platform/pkg/sdk/database"
	"github.com/motadata/platform/pkg/sdk/health"
	sdknats "github.com/motadata/platform/pkg/sdk/nats"
	sdkotel "github.com/motadata/platform/pkg/sdk/otel"
	"github.com/motadata/platform/services/incident-config/internal/adapters/nats"
	"github.com/motadata/platform/services/incident-config/internal/adapters/postgres"
	"github.com/motadata/platform/services/incident-config/internal/application"
	"github.com/motadata/platform/services/incident-config/internal/domain"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	natsURL := envOrDefault("NATS_URL", "nats://localhost:4222")
	dbDSN := envOrDefault("DATABASE_URL", "postgres://localhost:5432/motadata_incident?sslmode=disable")
	otelEndpoint := envOrDefault("OTEL_ENDPOINT", "localhost:4318")

	slog.Info("starting incident-config-service", "nats_url", natsURL)

	// OTel
	telemetry, err := sdkotel.NewTelemetry(ctx, "incident-config-service",
		sdkotel.WithEndpoint(otelEndpoint), sdkotel.WithInsecure())
	if err != nil {
		slog.Error("failed to init telemetry", "error", err)
		os.Exit(1)
	}

	// PG Pool
	pool, err := sdkdb.NewPool(ctx, dbDSN)
	if err != nil {
		slog.Error("failed to create database pool", "error", err)
		os.Exit(1)
	}

	// NATS
	nc, err := sdknats.NewNATSClient(ctx, sdknats.WithURL(natsURL))
	if err != nil {
		slog.Error("failed to connect to NATS", "error", err)
		os.Exit(1)
	}

	// EnsureStream
	streamCfg := sdknats.BuildStreamConfig("INCIDENT_CONFIG", "incident-config")
	streamCfg.Replicas = replicaCount()
	if err := nc.EnsureStream(ctx, streamCfg); err != nil {
		slog.Error("failed to ensure stream", "error", err)
		os.Exit(1)
	}

	// Wire Dependencies
	publisher := nats.NewPublisher(nc)
	domainSvc := domain.NewService()

	catRepo := postgres.NewCategoryRepo()
	cfRepo := postgres.NewCustomFieldRepo()
	doRepo := postgres.NewDropdownOptionRepo()
	csRepo := postgres.NewCategorySettingRepo()

	catApp := application.NewCategoryAppService(pool, catRepo, publisher)
	cfApp := application.NewCustomFieldAppService(pool, cfRepo, doRepo, publisher, domainSvc)
	csApp := application.NewCategorySettingAppService(pool, csRepo)

	// Register NATS RPC Handlers
	handler := nats.NewHandler(nc, catApp, cfApp, csApp)
	if err := handler.RegisterAll(); err != nil {
		slog.Error("failed to register NATS handlers", "error", err)
		os.Exit(1)
	}

	// Health Server
	hs := health.NewHealthServer(nc, pool)

	slog.Info("incident-config-service started successfully")

	// Graceful Shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	<-sigCh

	slog.Info("shutting down incident-config-service")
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

	slog.Info("incident-config-service stopped")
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
