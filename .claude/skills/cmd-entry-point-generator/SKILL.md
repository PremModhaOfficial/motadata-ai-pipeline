---
name: cmd-entry-point-generator
description: >
  Templates and guidance for generating cmd/{service}/main.go entry points
  for Go microservices. Covers NATS JetStream connection, DAL client,
  freecache L1, OTel setup, graceful shutdown, health check, and DI wiring.
  Keywords: cmd, main.go, entry point, scaffold, graceful shutdown,
  NATS, DAL, freecache, OTel, health check, DI, microservice.
---

# cmd Entry Point Generator

Standard templates for generating `cmd/{service}/main.go` files that wire
together all service components with graceful shutdown.

## When to Use
- When generating a new microservice entry point
- When a service has internal/ packages but no cmd/main.go
- When E2E tests need startable services
- Used by: sdk-implementor, code-generator, implementation-lead

## Origin
Feedback run-2: Missing cmd/main.go entry points blocked E2E test execution
in the testing phase and deployment. Services cannot start without cmd/ wiring.
This is a recurring cross-phase blocker (implementation + testing).

## Standard main.go Template

```go
package main

import (
    "context"
    "log/slog"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/nats-io/nats.go"

    "github.com/motadata/platform/internal/config"
    natspkg "github.com/motadata/platform/pkg/nats"
    "github.com/motadata/platform/pkg/observability"
)

const (
    serviceName     = "REPLACE_SERVICE_NAME"
    serviceVersion  = "0.1.0"
    shutdownTimeout = 30 * time.Second
)

func main() {
    // 1. Load configuration
    cfg := config.Load{ServiceName}Config()

    // 2. Initialize logger
    logger := observability.NewLogger(serviceName)

    // 3. Setup graceful shutdown
    ctx, stop := signal.NotifyContext(context.Background(),
        os.Interrupt, syscall.SIGTERM)
    defer stop()

    // 4. Initialize OpenTelemetry (if enabled)
    otelCfg := observability.DefaultConfig(serviceName)
    otelCfg.Enabled = cfg.OTLPEnabled
    shutdownTracer, err := observability.InitTracer(ctx, otelCfg)
    if err != nil {
        logger.Error("failed to initialize tracer", "error", err)
        os.Exit(1)
    }
    defer func() {
        if err := shutdownTracer(context.Background()); err != nil {
            logger.Error("tracer shutdown error", "error", err)
        }
    }()

    // 5. Connect to NATS
    nc, err := nats.Connect(cfg.NATSURL)
    if err != nil {
        logger.Error("failed to connect to NATS", "error", err)
        os.Exit(1)
    }
    defer nc.Close()

    js, err := nc.JetStream()
    if err != nil {
        logger.Error("failed to get JetStream context", "error", err)
        os.Exit(1)
    }

    // 6. Ensure service stream
    streamName := "REPLACE_STREAM_NAME" // e.g., "IDENTITY"
    streamSubjects := []string{
        "tenant.*.REPLACE_SUBJECT.>",     // inbound
        "REPLACE_SUBJECT._reply.>",       // reply routing
    }
    streamCfg := natspkg.DefaultStreamConfig(streamName, streamSubjects)
    if err := natspkg.EnsureStream(js, streamCfg); err != nil {
        logger.Error("failed to ensure stream", "error", err)
        os.Exit(1)
    }

    // 7. Create publisher and subscriber
    publisher := natspkg.NewPublisher(js)
    subscriber := natspkg.NewSubscriber(js)

    // 8. Initialize L1 cache (freecache, in-process)
    l1Cache := freecache.NewCache(100 * 1024 * 1024) // 100MB

    // 8a. Initialize DAL client (all DB operations via NATS)
    dalClient := dal.NewClient(nc, dal.WithTimeout(5*time.Second))

    // 9. TODO: Wire application services and handlers
    // svc := application.NewService(dalClient, l1Cache, publisher)
    // handlers := buildHandlers(logger, svc, publisher)

    // 10. TODO: Register NATS subscriptions
    // for _, h := range handlers {
    //     subCfg := natspkg.DefaultSubscriptionConfig(h.subject, h.queue)
    //     if err := subscriber.QueueSubscribe(subCfg, h.handler); err != nil {
    //         logger.Error("subscribe failed", "subject", h.subject, "error", err)
    //         os.Exit(1)
    //     }
    // }

    logger.Info("starting service",
        "service", serviceName,
        "version", serviceVersion,
        "nats_url", cfg.NATSURL,
    )

    // 11. Wait for shutdown signal
    <-ctx.Done()
    logger.Info("shutting down", "service", serviceName)

    shutdownCtx, cancel := context.WithTimeout(
        context.Background(), shutdownTimeout)
    defer cancel()

    // 12. Drain NATS subscriptions
    if err := subscriber.Drain(); err != nil {
        logger.Error("nats drain error", "error", err)
    }

    _ = shutdownCtx // use for HTTP server shutdown if applicable

    logger.Info("stopped", "service", serviceName)
}
```

## Checklist for Each Service

Replace these placeholders per service:

| Placeholder | identity-service | notification-service | tenant-service |
|------------|-----------------|---------------------|---------------|
| `REPLACE_SERVICE_NAME` | identity-service | notification-service | tenant-service |
| `REPLACE_STREAM_NAME` | IDENTITY | NOTIFICATION | TENANT |
| `REPLACE_SUBJECT` | identity | notification | tenant |
| Config loader | `LoadIdentityConfig()` | `LoadNotificationConfig()` | `LoadTenantConfig()` |

## Key Patterns

### Graceful Shutdown Order
1. Stop accepting new NATS messages (drain subscriptions)
2. Wait for in-flight handlers to complete (context timeout)
3. Close database connections
4. Flush telemetry providers
5. Close NATS connection

### Health Check (API Gateway only)
Only the API Gateway exposes HTTP. Backend services use NATS-based health
checks or rely on Kubernetes liveness probes checking the process.

### Handler Registration Pattern
```go
type handlerRegistration struct {
    subject string
    queue   string
    handler natspkg.HandlerFunc
}

func buildHandlers(logger *slog.Logger, svc *application.Service,
    pub *natspkg.Publisher) []handlerRegistration {
    return []handlerRegistration{
        {
            subject: "tenant.*.identity.user.request.create",
            queue:   "identity-user-create",
            handler: svc.HandleCreateUser,
        },
        // ... more handlers
    }
}
```
