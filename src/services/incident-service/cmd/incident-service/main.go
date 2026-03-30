// Package main is the entry point for the incident service.
// [traces-to: ALL]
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
	dalrepo "github.com/motadata/platform/services/incident-service/internal/adapters/dal"
	natsadapter "github.com/motadata/platform/services/incident-service/internal/adapters/nats"
	"github.com/motadata/platform/services/incident-service/internal/application"
	"github.com/motadata/platform/services/incident-service/internal/config"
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
		natspkg.WithName("incident-service"),
		natspkg.WithLogger(logger),
		natspkg.WithTracer(otel.Tracer),
		natspkg.WithMeter(otel.Meter),
	)
	if err != nil {
		logger.Error("nats connect failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer nc.Drain()

	if err := nc.EnsureStream(natspkg.DefaultStreamConfig("incident")); err != nil {
		logger.Error("ensure stream failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	dalClient := dalpkg.NewClient(nc)
	l1Cache := cache.NewCache(cfg.L1CacheSize, cache.WithLogger(logger))

	_, _ = nc.JetStreamQueueSubscribe(
		"tenant.*.dal.cache.event.invalidated",
		"incident-cache-invalidation",
		l1Cache.HandleCacheInvalidation,
	)

	// Wire repos
	incidentRepo := dalrepo.NewIncidentDALRepo(dalClient, l1Cache)
	categoryRepo := dalrepo.NewCategoryDALRepo(dalClient, l1Cache)
	fieldRepo := dalrepo.NewCustomFieldDALRepo(dalClient)
	auditRepo := dalrepo.NewAuditDALRepo(dalClient)
	convRepo := dalrepo.NewCollabDALRepo(dalClient, "incident_conversations")
	wlRepo := dalrepo.NewCollabDALRepo(dalClient, "incident_worklogs")
	watcherRepo := dalrepo.NewWatcherDALRepo(dalClient)
	taskRepo := dalrepo.NewTaskDALRepo(dalClient)
	linkRepo := dalrepo.NewLinkDALRepo(dalClient)
	presetRepo := dalrepo.NewFilterPresetDALRepo(dalClient)

	publisher := natsadapter.NewPublisher(nc)

	incidentSvc := application.NewIncidentService(incidentRepo, auditRepo, publisher)
	categorySvc := application.NewCategoryService(categoryRepo, incidentRepo, publisher)
	fieldSvc := application.NewCustomFieldService(fieldRepo, publisher)
	auditSvc := application.NewAuditService(auditRepo)
	collabSvc := application.NewCollaborationService(convRepo, wlRepo, watcherRepo, taskRepo, auditRepo, linkRepo, presetRepo, publisher)
	taskSvc := application.NewTaskService(taskRepo, auditRepo, publisher)
	linkSvc := application.NewLinkService(linkRepo, auditRepo, publisher)
	viewSvc := application.NewIncidentViewService(incidentRepo, publisher)
	presetSvc := application.NewFilterPresetService(presetRepo, publisher)

	handler := natsadapter.NewHandler(incidentSvc, categorySvc, fieldSvc, auditSvc, collabSvc, taskSvc, linkSvc, viewSvc, presetSvc)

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

	logger.Info("incident-service started")
	<-ctx.Done()
	logger.Info("incident-service shutting down")
}
