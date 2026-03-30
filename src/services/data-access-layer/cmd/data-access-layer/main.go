// Package main is the entry point for the data-access-layer service.
// [traces-to: ALL]
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/motadata/platform/pkg/health"
	"github.com/motadata/platform/pkg/middleware"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/observability"
	dalcache "github.com/motadata/platform/services/data-access-layer/internal/cache"
	"github.com/motadata/platform/services/data-access-layer/internal/config"
	"github.com/motadata/platform/services/data-access-layer/internal/crossjoin"
	"github.com/motadata/platform/services/data-access-layer/internal/executor"
	"github.com/motadata/platform/services/data-access-layer/internal/handler"
	"github.com/motadata/platform/services/data-access-layer/internal/pool"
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
		natspkg.WithName("data-access-layer"),
		natspkg.WithLogger(logger),
		natspkg.WithTracer(otel.Tracer),
		natspkg.WithMeter(otel.Meter),
	)
	if err != nil {
		logger.Error("nats connect failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer nc.Drain()

	// DAL event stream for cache invalidation events
	if err := nc.EnsureStream(natspkg.DefaultStreamConfig("dal")); err != nil {
		logger.Error("ensure stream failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// Initialize pool manager
	poolMgr := pool.NewManager(cfg.DatabaseDSN)
	defer poolMgr.Close()

	// Initialize L2 cache
	l2Cache := dalcache.NewDragonflyClient(cfg.DragonflyAddr)
	defer l2Cache.Close()

	// Initialize cache invalidator (with L2 reference for direct invalidation)
	invalidator := dalcache.NewInvalidator(nc, l2Cache)

	// Initialize query router
	router := executor.NewRouter(poolMgr)

	// Initialize cross-join resolver
	cjResolver := crossjoin.NewResolver(cfg.MaxCrossJoinWorkers, poolMgr)

	// Register NATS handlers
	h := handler.NewHandler(router, l2Cache, invalidator, cjResolver)

	mw := []natspkg.MiddlewareFunc{
		middleware.TenantExtractor(),
		middleware.Logging(logger),
		middleware.Tracing(otel.Tracer),
		middleware.Recovery(logger),
	}

	if err := h.RegisterAll(nc, mw...); err != nil {
		logger.Error("handler registration failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// Health server
	healthSrv := health.NewServer(cfg.Base.HealthPort)
	healthSrv.AddCheck("nats", func(_ context.Context) error { return nc.Status() })
	go healthSrv.Start(ctx)

	logger.Info("data-access-layer started")
	<-ctx.Done()
	logger.Info("data-access-layer shutting down")
}
