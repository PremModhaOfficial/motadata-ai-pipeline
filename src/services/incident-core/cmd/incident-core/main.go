// Package main is the entry point for the incident-core service.
// [traces-to: US-INC-01.1.01]
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	goNats "github.com/nats-io/nats.go"

	"github.com/motadata/platform/pkg/cache"
	pkgconfig "github.com/motadata/platform/pkg/config"
	dalPkg "github.com/motadata/platform/pkg/dal"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/observability"
	dalAdapter "github.com/motadata/platform/services/incident-core/internal/adapters/dal"
	natsAdapter "github.com/motadata/platform/services/incident-core/internal/adapters/nats"
	"github.com/motadata/platform/services/incident-core/internal/application"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	// 1. Load config
	cfg := pkgconfig.LoadBase()
	cfg.ServiceName = "incident-core"

	// 2. Init observability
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
	logger.Info("starting incident-core service")

	// 3. Connect NATS
	natsClient, err := natspkg.NewClient(ctx,
		natspkg.WithURL(cfg.NATSURL),
		natspkg.WithName("incident-core"),
		natspkg.WithLogger(logger),
	)
	if err != nil {
		logger.Error("failed to connect to NATS", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer natsClient.Close(context.Background())

	// 4. Ensure JetStream event stream
	streamCfg := natspkg.DefaultStreamConfig("incident-core")
	if err := natsClient.EnsureStream(streamCfg); err != nil {
		logger.Warn("failed to ensure stream", slog.String("error", err.Error()))
	}

	// 5. Create SDK clients
	dalClient := dalPkg.NewClient(natsClient.Conn())
	l1Cache := cache.NewL1Cache(64 * 1024 * 1024) // 64MB
	_ = l1Cache // L1 cache will be used in repository adapters

	// 6. Wire dependencies
	incidentRepo := dalAdapter.NewIncidentRepo(dalClient)
	// Audit and link repos will be wired as stories are implemented
	publisher := natsAdapter.NewPublisher(natsClient.JetStream())
	incidentSvc := application.NewIncidentService(incidentRepo, nil, publisher)

	// 7. Register NATS handlers
	handler := natsAdapter.NewHandler(incidentSvc)
	if err := handler.RegisterSubscriptions(natsClient.Conn()); err != nil {
		logger.Error("failed to register subscriptions", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// 8. Subscribe to cache invalidation events
	_, _ = natsClient.Conn().QueueSubscribe("dal.event.cache-invalidated", "incident-core-cache", func(msg *goNats.Msg) {
		// Clear L1 cache on invalidation events
		l1Cache.InvalidateTable(context.Background(), "", "")
	})

	logger.Info("incident-core service started")
	<-ctx.Done()
	logger.Info("incident-core service shutting down")
}
