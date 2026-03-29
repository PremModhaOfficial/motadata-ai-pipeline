// Package main is the entry point for the notification service.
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
	dalrepo "github.com/motadata/platform/services/notification-service/internal/adapters/dal"
	natsadapter "github.com/motadata/platform/services/notification-service/internal/adapters/nats"
	"github.com/motadata/platform/services/notification-service/internal/adapters/smtp"
	"github.com/motadata/platform/services/notification-service/internal/application"
	"github.com/motadata/platform/services/notification-service/internal/config"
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
		natspkg.WithName("notification-service"),
		natspkg.WithLogger(logger),
		natspkg.WithTracer(otel.Tracer),
		natspkg.WithMeter(otel.Meter),
	)
	if err != nil {
		logger.Error("nats connect failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer nc.Drain()

	if err := nc.EnsureStream(natspkg.DefaultStreamConfig("notification")); err != nil {
		logger.Error("ensure stream failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	dalClient := dalpkg.NewClient(nc)

	smtpRepo := dalrepo.NewSMTPConfigDALRepo(dalClient)
	tmplRepo := dalrepo.NewTemplateDALRepo(dalClient)
	deliveryRepo := dalrepo.NewDeliveryDALRepo(dalClient)
	sender := smtp.NewSender()

	publisher := natsadapter.NewPublisher(nc)

	smtpSvc := application.NewSMTPService(smtpRepo)
	tmplSvc := application.NewTemplateService(tmplRepo)
	deliverySvc := application.NewEmailDeliveryService(deliveryRepo, smtpRepo, tmplRepo, sender, publisher)

	handler := natsadapter.NewHandler(smtpSvc, tmplSvc, deliverySvc)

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

	logger.Info("notification-service started")
	<-ctx.Done()
	logger.Info("notification-service shutting down")
}
