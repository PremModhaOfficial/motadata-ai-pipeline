// Package main is the entry point for the tenant service.
// [traces-to: ALL]
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	dalpkg "github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/pkg/health"
	"github.com/motadata/platform/pkg/middleware"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/observability"
	dalrepo "github.com/motadata/platform/services/tenant-service/internal/adapters/dal"
	natsadapter "github.com/motadata/platform/services/tenant-service/internal/adapters/nats"
	"github.com/motadata/platform/services/tenant-service/internal/application"
	"github.com/motadata/platform/services/tenant-service/internal/config"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	cfg := config.Load()

	otel, err := observability.Init(ctx,
		observability.WithServiceName(cfg.Base.ServiceName),
		observability.WithServiceVersion(cfg.Base.ServiceVersion),
		observability.WithEnvironment(cfg.Base.Environment),
	)
	if err != nil {
		slog.Error("observability init failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer otel.Shutdown(context.Background())
	logger := otel.Logger

	nc, err := natspkg.NewClient(ctx,
		natspkg.WithURL(cfg.Base.NATSURL),
		natspkg.WithName("tenant-service"),
		natspkg.WithLogger(logger),
		natspkg.WithTracer(otel.Tracer),
		natspkg.WithMeter(otel.Meter),
	)
	if err != nil {
		logger.Error("nats connect failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer nc.Drain()

	if err := nc.EnsureStream(natspkg.DefaultStreamConfig("tenant")); err != nil {
		logger.Error("ensure stream failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	dalClient := dalpkg.NewClient(nc)
	tenantRepo := dalrepo.NewTenantDALRepo(dalClient)
	publisher := natsadapter.NewPublisher(nc)
	tenantSvc := application.NewTenantService(tenantRepo, publisher)

	handler := natsadapter.NewHandler(tenantSvc)

	mw := []natspkg.MiddlewareFunc{
		middleware.TenantExtractor(),
		middleware.Logging(logger),
		middleware.Tracing(otel.Tracer),
		middleware.Recovery(logger),
	}

	if err := handler.RegisterAll(nc, mw...); err != nil {
		logger.Error("handler registration failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	healthSrv := health.NewServer(cfg.Base.HealthPort)
	healthSrv.AddCheck("nats", func(_ context.Context) error { return nc.Status() })
	go healthSrv.Start(ctx)

	logger.Info("tenant-service started")
	<-ctx.Done()
	logger.Info("tenant-service shutting down")
}
