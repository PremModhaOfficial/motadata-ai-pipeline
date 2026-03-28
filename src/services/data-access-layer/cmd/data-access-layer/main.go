// Package main is the entry point for the data-access-layer service.
// The DAL is the SOLE PostgreSQL client in the platform.
// [traces-to: DAL]
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	pkgconfig "github.com/motadata/platform/pkg/config"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/observability"
	"github.com/motadata/platform/services/data-access-layer/internal/handler"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	cfg := pkgconfig.LoadBase()
	cfg.ServiceName = "data-access-layer"

	otel, err := observability.Init(ctx,
		observability.WithServiceName(cfg.ServiceName),
		observability.WithServiceVersion(cfg.ServiceVersion),
		observability.WithEnvironment(cfg.Environment),
	)
	if err != nil {
		slog.Error("observability init failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer otel.Shutdown(context.Background())
	logger := otel.Logger
	logger.Info("starting data-access-layer service")

	// Connect NATS
	natsClient, err := natspkg.NewClient(ctx,
		natspkg.WithURL(cfg.NATSURL),
		natspkg.WithName("data-access-layer"),
		natspkg.WithLogger(logger),
	)
	if err != nil {
		logger.Error("failed to connect to NATS", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer natsClient.Close(context.Background())

	// Note: In production, this would initialize pgxpool and Dragonfly connections.
	// For now, the DAL is wired up with NATS handlers that will process QueryStruct requests.
	// The actual pgxpool initialization requires database connectivity which is handled
	// at deployment time via environment variables.

	// Register NATS request handlers for DAL operations
	h := handler.NewHandler(logger)
	if err := h.RegisterSubscriptions(natsClient.Conn()); err != nil {
		logger.Error("failed to register subscriptions", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger.Info("data-access-layer service started")
	<-ctx.Done()
	logger.Info("data-access-layer service shutting down")
}
