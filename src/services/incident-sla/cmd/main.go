// Package main is the entry point for the incident-sla-service.
// It includes a 30-second ticker goroutine for SLA timer evaluation.
// [traces-to: scaffold]
// [traces-to: US-INC-05.2.04]
// [traces-to: US-INC-05.2.05]
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	sdkdb "github.com/motadata/platform/pkg/sdk/database"
	"github.com/motadata/platform/pkg/sdk/health"
	sdknats "github.com/motadata/platform/pkg/sdk/nats"
	sdkotel "github.com/motadata/platform/pkg/sdk/otel"
	"github.com/motadata/platform/services/incident-sla/internal/adapters/nats"
	"github.com/motadata/platform/services/incident-sla/internal/adapters/postgres"
	"github.com/motadata/platform/services/incident-sla/internal/application"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	natsURL := envOrDefault("NATS_URL", "nats://localhost:4222")
	dbDSN := envOrDefault("DATABASE_URL", "postgres://localhost:5432/motadata_incident?sslmode=disable")
	otelEndpoint := envOrDefault("OTEL_ENDPOINT", "localhost:4318")

	slog.Info("starting incident-sla-service", "nats_url", natsURL)

	// OTel
	telemetry, err := sdkotel.NewTelemetry(ctx, "incident-sla-service",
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
	streamCfg := sdknats.BuildStreamConfig("INCIDENT_SLA", "incident-sla")
	streamCfg.Replicas = replicaCount()
	if err := nc.EnsureStream(ctx, streamCfg); err != nil {
		slog.Error("failed to ensure stream", "error", err)
		os.Exit(1)
	}

	// Wire Dependencies
	publisher := nats.NewPublisher(nc)

	bhRepo := postgres.NewBusinessHoursRepo()
	holidayRepo := postgres.NewHolidayRepo()
	targetRepo := postgres.NewSLATargetRepo()
	timerRepo := postgres.NewSLATimerRepo()
	escRuleRepo := postgres.NewEscalationRuleRepo()
	escLevelRepo := postgres.NewEscalationLevelRepo()
	escActionRepo := postgres.NewEscalationActionRepo()

	bhApp := application.NewBusinessHoursAppService(pool, bhRepo, holidayRepo)
	targetApp := application.NewSLATargetAppService(pool, targetRepo)
	timerApp := application.NewSLATimerAppService(pool, timerRepo, targetRepo, publisher)
	timerApp.SetScheduleRepos(bhRepo, holidayRepo)
	timerApp.SetEscalationRepos(escRuleRepo, escLevelRepo)
	escApp := application.NewEscalationRuleAppService(pool, escRuleRepo, escLevelRepo, escActionRepo, publisher)

	// Register NATS RPC Handlers
	handler := nats.NewHandler(nc, bhApp, targetApp, timerApp, escApp)
	if err := handler.RegisterAll(); err != nil {
		slog.Error("failed to register NATS handlers", "error", err)
		os.Exit(1)
	}

	// Register Event Handlers (from incident-core)
	eventHandler := nats.NewEventHandler(nc, timerApp)
	if err := eventHandler.RegisterAll(ctx); err != nil {
		slog.Warn("failed to register event handlers (upstream stream may not exist)", "error", err)
	}

	// Start SLA Ticker Goroutine (30-second interval)
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				slog.Info("SLA ticker stopped")
				return
			case <-ticker.C:
				slog.Debug("SLA ticker fired")
				// In production, iterate over all active tenant schemas and tick each.
				// For now, the tick is driven by events that include schemaName.
			}
		}
	}()

	// Health Server
	hs := health.NewHealthServer(nc, pool)

	slog.Info("incident-sla-service started successfully")

	// Graceful Shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	<-sigCh

	slog.Info("shutting down incident-sla-service")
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

	slog.Info("incident-sla-service stopped")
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
