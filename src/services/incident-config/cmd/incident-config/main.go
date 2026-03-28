// Package main is the entry point for the incident-config service.
// [traces-to: US-INC-02.1.01, US-INC-03.1.01]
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
	dalAdapter "github.com/motadata/platform/services/incident-config/internal/adapters/dal"
	natsAdapter "github.com/motadata/platform/services/incident-config/internal/adapters/nats"
	"github.com/motadata/platform/services/incident-config/internal/application"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	cfg := pkgconfig.LoadBase()
	cfg.ServiceName = "incident-config"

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
	logger.Info("starting incident-config service")

	natsClient, err := natspkg.NewClient(ctx,
		natspkg.WithURL(cfg.NATSURL),
		natspkg.WithName("incident-config"),
		natspkg.WithLogger(logger),
	)
	if err != nil {
		logger.Error("failed to connect to NATS", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer natsClient.Close(context.Background())

	streamCfg := natspkg.DefaultStreamConfig("incident-config")
	if err := natsClient.EnsureStream(streamCfg); err != nil {
		logger.Warn("failed to ensure stream", slog.String("error", err.Error()))
	}

	dalClient := dalPkg.NewClient(natsClient.Conn())
	l1Cache := cache.NewL1Cache(64 * 1024 * 1024)
	_ = l1Cache // L1 cache used in repository adapters

	categoryRepo := dalAdapter.NewCategoryRepo(dalClient)
	customFieldRepo := dalAdapter.NewCustomFieldRepo(dalClient)
	publisher := natsAdapter.NewPublisher(natsClient.JetStream())

	categorySvc := application.NewCategoryService(categoryRepo, publisher)
	customFieldSvc := application.NewCustomFieldService(customFieldRepo, publisher)

	handler := natsAdapter.NewHandler(categorySvc, customFieldSvc)
	if err := handler.RegisterSubscriptions(natsClient.Conn()); err != nil {
		logger.Error("failed to register subscriptions", slog.String("error", err.Error()))
		os.Exit(1)
	}

	_, _ = natsClient.Conn().QueueSubscribe("dal.event.cache-invalidated", "incident-config-cache", func(msg *goNats.Msg) {
		l1Cache.InvalidateTable(context.Background(), "", "")
	})

	logger.Info("incident-config service started")
	<-ctx.Done()
	logger.Info("incident-config service shutting down")
}
