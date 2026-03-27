// Package main is the entry point for the api-gateway.
// [traces-to: api-gateway]
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	pkgconfig "github.com/motadata/platform/pkg/config"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/observability"
	httpAdapter "github.com/motadata/platform/gateway/internal/adapters/http"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	// 1. Load config from environment
	baseCfg := pkgconfig.LoadBase()
	httpPort := 8080
	if portStr := os.Getenv("HTTP_PORT"); portStr != "" {
		if _, err := fmt.Sscanf(portStr, "%d", &httpPort); err != nil {
			httpPort = 8080
		}
	}

	// 2. Initialize observability
	otel, err := observability.Init(ctx,
		observability.WithServiceName(baseCfg.ServiceName),
		observability.WithServiceVersion(baseCfg.ServiceVersion),
		observability.WithEnvironment(baseCfg.Environment),
	)
	if err != nil {
		slog.Error("observability init failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		if shutErr := otel.Shutdown(context.Background()); shutErr != nil {
			slog.Error("observability shutdown error", slog.String("error", shutErr.Error()))
		}
	}()

	logger := otel.Logger
	logger.Info("starting api-gateway", slog.Int("port", httpPort))

	// 3. Connect to NATS (for request-reply proxying to backend services)
	devMode := baseCfg.DevMode || os.Getenv("AUTH_MODE") == "dev"
	var natsClient *natspkg.Client

	natsClient, err = natspkg.NewClient(ctx,
		natspkg.WithURL(baseCfg.NATSURL),
		natspkg.WithName("api-gateway"),
		natspkg.WithLogger(logger),
		natspkg.WithTracer(otel.Tracer),
		natspkg.WithMeter(otel.Meter),
	)
	if err != nil {
		if devMode {
			logger.Warn("NATS not available — running in dev-fallback mode", slog.String("error", err.Error()))
			natsClient = nil // proxy router handles nil client with dev fallbacks
		} else {
			logger.Error("failed to connect to NATS", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}

	if natsClient != nil {
		defer func() {
			if closeErr := natsClient.Close(context.Background()); closeErr != nil {
				logger.Warn("NATS close error", slog.String("error", closeErr.Error()))
			}
		}()

		// Ensure API_GATEWAY event stream (for any gateway-originated events)
		streamCfg := natspkg.DefaultStreamConfig("api-gateway")
		if streamErr := natsClient.EnsureStream(streamCfg); streamErr != nil {
			logger.Warn("failed to ensure API_GATEWAY stream", slog.String("error", streamErr.Error()))
			// Non-fatal: gateway primarily proxies, stream is optional
		}
	}

	// 4. Build HTTP router with NATS proxy — all routes from route table
	router := httpAdapter.NewProxyRouter(natsClient, logger, devMode)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", httpPort),
		Handler:      router.Handler(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		if listenErr := server.ListenAndServe(); listenErr != nil && listenErr != http.ErrServerClosed {
			logger.Error("server error", slog.String("error", listenErr.Error()))
			cancel()
		}
	}()

	logger.Info("api-gateway started", slog.Int("port", httpPort), slog.Bool("dev_mode", devMode))
	<-ctx.Done()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), baseCfg.ShutdownTimeout)
	defer shutdownCancel()

	logger.Info("api-gateway shutting down")
	if shutErr := server.Shutdown(shutdownCtx); shutErr != nil {
		logger.Error("shutdown error", slog.String("error", shutErr.Error()))
	}
}
