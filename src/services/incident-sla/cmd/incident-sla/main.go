// Package main is the entry point for the incident-sla service.
// [traces-to: US-INC-05.0.01, US-INC-05.1.01, US-INC-05.2.01, US-INC-05.3.01, US-INC-05.4.01]
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	goNats "github.com/nats-io/nats.go"

	"github.com/motadata/platform/pkg/cache"
	pkgconfig "github.com/motadata/platform/pkg/config"
	dalPkg "github.com/motadata/platform/pkg/dal"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/observability"
	dalAdapter "github.com/motadata/platform/services/incident-sla/internal/adapters/dal"
	natsAdapter "github.com/motadata/platform/services/incident-sla/internal/adapters/nats"
	"github.com/motadata/platform/services/incident-sla/internal/application"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	cfg := pkgconfig.LoadBase()
	cfg.ServiceName = "incident-sla"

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
	logger.Info("starting incident-sla service")

	natsClient, err := natspkg.NewClient(ctx,
		natspkg.WithURL(cfg.NATSURL),
		natspkg.WithName("incident-sla"),
		natspkg.WithLogger(logger),
	)
	if err != nil {
		logger.Error("failed to connect to NATS", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer natsClient.Close(context.Background())

	streamCfg := natspkg.DefaultStreamConfig("incident-sla")
	if err := natsClient.EnsureStream(streamCfg); err != nil {
		logger.Warn("failed to ensure stream", slog.String("error", err.Error()))
	}

	dalClient := dalPkg.NewClient(natsClient.Conn())
	l1Cache := cache.NewL1Cache(64 * 1024 * 1024)
	_ = l1Cache

	bhRepo := dalAdapter.NewBusinessHoursRepo(dalClient)
	targetRepo := dalAdapter.NewSLATargetRepo(dalClient)
	timerRepo := dalAdapter.NewSLATimerRepo(dalClient)
	ruleRepo := dalAdapter.NewEscalationRuleRepo(dalClient)
	execRepo := dalAdapter.NewEscalationExecRepo(dalClient)
	publisher := natsAdapter.NewPublisher(natsClient.JetStream())

	bhSvc := application.NewBusinessHoursService(bhRepo, publisher)
	targetSvc := application.NewSLATargetService(targetRepo, publisher)
	timerSvc := application.NewSLATimerService(timerRepo, targetRepo, bhRepo, publisher)
	escSvc := application.NewEscalationService(ruleRepo, execRepo, nil, publisher)

	handler := natsAdapter.NewHandler(bhSvc, targetSvc, timerSvc, escSvc)
	if err := handler.RegisterSubscriptions(natsClient.Conn()); err != nil {
		logger.Error("failed to register subscriptions", slog.String("error", err.Error()))
		os.Exit(1)
	}
	if err := handler.RegisterEventSubscriptions(natsClient.Conn(), natsClient.JetStream()); err != nil {
		logger.Warn("failed to register event subscriptions", slog.String("error", err.Error()))
	}

	// Timer tick worker - runs every minute
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := timerSvc.Tick(ctx); err != nil {
					logger.Error("timer tick failed", slog.String("error", err.Error()))
				}
			}
		}
	}()

	_, _ = natsClient.Conn().QueueSubscribe("dal.event.cache-invalidated", "incident-sla-cache", func(msg *goNats.Msg) {
		l1Cache.InvalidateTable(context.Background(), "", "")
	})

	logger.Info("incident-sla service started")
	<-ctx.Done()
	logger.Info("incident-sla service shutting down")
}
