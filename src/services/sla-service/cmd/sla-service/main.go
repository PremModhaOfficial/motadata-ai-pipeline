// Package main is the entry point for the SLA service.
// [traces-to: US-INC-05.0.01, US-INC-05.1.01, US-INC-05.3.01]
// [traces-to: US-INC-05.2.01, US-INC-05.2.07, US-INC-05.4.01]
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/motadata/platform/pkg/cache"
	dalpkg "github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/pkg/health"
	"github.com/motadata/platform/pkg/middleware"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/observability"
	dalrepo "github.com/motadata/platform/services/sla-service/internal/adapters/dal"
	natsadapter "github.com/motadata/platform/services/sla-service/internal/adapters/nats"
	"github.com/motadata/platform/services/sla-service/internal/application"
	"github.com/motadata/platform/services/sla-service/internal/config"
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
		natspkg.WithName("sla-service"),
		natspkg.WithLogger(logger),
		natspkg.WithTracer(otel.Tracer),
		natspkg.WithMeter(otel.Meter),
	)
	if err != nil {
		logger.Error("nats connect failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer nc.Drain()

	if err := nc.EnsureStream(natspkg.DefaultStreamConfig("sla")); err != nil {
		logger.Error("ensure stream failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// L1 in-process cache for GET-by-ID lookups
	l1Cache := cache.NewCache(cfg.L1CacheSize, cache.WithLogger(logger))

	// Subscribe to cache invalidation events from DAL
	_, err = nc.JetStreamQueueSubscribe(
		"tenant.*.dal.cache.event.invalidated",
		"sla-cache-invalidation",
		l1Cache.HandleCacheInvalidation,
	)
	if err != nil {
		logger.Warn("cache invalidation subscription failed", slog.String("error", err.Error()))
	}

	dalClient := dalpkg.NewClient(nc)

	// Repositories
	bhRepo := dalrepo.NewBusinessHoursDALRepo(dalClient, l1Cache)
	holidayRepo := dalrepo.NewHolidayDALRepo(dalClient)
	policyRepo := dalrepo.NewSLAPolicyDALRepo(dalClient, l1Cache)
	targetRepo := dalrepo.NewSLATargetDALRepo(dalClient)
	escRepo := dalrepo.NewEscalationDALRepo(dalClient, l1Cache)
	timerRepo := dalrepo.NewSLATimerDALRepo(dalClient)

	// Event publisher
	publisher := natsadapter.NewPublisher(nc)

	// Application services
	bhSvc := application.NewBusinessHoursService(bhRepo, holidayRepo, policyRepo, publisher)
	policySvc := application.NewSLAPolicyService(policyRepo, targetRepo, publisher)
	timerSvc := application.NewSLATimerService(timerRepo, publisher)
	escSvc := application.NewEscalationService(escRepo, publisher)

	// Timer runtime service (handles incident events, timer ticks, escalation execution)
	timerRuntime := application.NewTimerRuntimeService(
		timerRepo, policyRepo, targetRepo, escRepo, publisher, nc, logger,
	)

	// NATS handler
	handler := natsadapter.NewHandler(bhSvc, policySvc, timerSvc, escSvc, timerRuntime)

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

	// Start timer ticker (60-second interval for breach/warning detection)
	tenantIDsFn := func() []string {
		return []string{} // populated from tenant-service in production
	}
	timerTicker := application.NewTimerTicker(timerRuntime, logger, tenantIDsFn)
	go timerTicker.Start(ctx)

	healthSrv := health.NewServer(cfg.Base.HealthPort)
	healthSrv.AddCheck("nats", func(_ context.Context) error { return nc.Status() })
	go healthSrv.Start(ctx)

	logger.Info("sla-service started")
	<-ctx.Done()
	logger.Info("sla-service shutting down")
}
