---
name: go-service-scaffold
description: >
  Template for bootstrapping a new Go microservice. Covers cmd/main.go
  with graceful shutdown (signal.NotifyContext), config loading, DI wiring,
  health check endpoint, standard hexagonal directory layout, Makefile
  targets (build, test, lint, run, docker-build), and multi-stage
  Dockerfile with distroless/static runtime.
  Keywords: scaffold, microservice, main, graceful shutdown, DI, health
  check, config, Dockerfile, Makefile, directory layout.
---

# Go Service Scaffold

Production-ready template for new Go microservices with consistent
structure, config loading, health checks, and graceful shutdown.

## When to Activate
- When creating a new Go microservice from scratch
- When reviewing a service's main.go for proper startup/shutdown
- When setting up build tooling (Makefile, Dockerfile)
- Used by: component-designer, simulated-senior-developer

## Standard Directory Layout

```
services/<service-name>/
├── cmd/server/main.go           # Composition root: config, DI, shutdown
├── internal/
│   ├── config/config.go         # Config struct, env var loading
│   ├── domain/model/            # Entities, value objects
│   ├── domain/service/          # Pure domain logic
│   ├── application/command/     # Write use-case handlers
│   ├── application/query/       # Read use-case handlers
│   ├── ports/inbound/           # Inbound port interfaces
│   ├── ports/outbound/          # Repository, messaging ports
│   └── adapters/{inbound,outbound}/ # HTTP, NATS, PostgreSQL adapters
├── migrations/                  # SQL migration files
├── Makefile
└── Dockerfile
```

## Config with Env Var Loading

```go
package config

import ("fmt"; "os"; "strconv"; "time")

type Config struct {
    Port            int
    NATSUrl         string
    DALTimeout      time.Duration
    LogLevel        string
    ShutdownTimeout time.Duration
}

func Load() (Config, error) {
    port, err := strconv.Atoi(getEnv("PORT", "8080"))
    if err != nil { return Config{}, fmt.Errorf("invalid PORT: %w", err) }
    return Config{
        Port: port,
        NATSUrl: getEnv("NATS_URL", "nats://localhost:4222"),
        DALTimeout: 5 * time.Second,
        LogLevel: getEnv("LOG_LEVEL", "info"), ShutdownTimeout: 30 * time.Second,
    }, nil
}

func getEnv(key, fallback string) string {
    if v := os.Getenv(key); v != "" { return v }
    return fallback
}
```

## Main with Graceful Shutdown

For domain services (NOT the API Gateway), the primary inbound transport is
NATS subscriptions, not HTTP. HTTP is only used for health/readiness probes
and Kubernetes liveness checks. All inter-service communication uses NATS
JetStream (pub/sub for events, request-reply for queries).

### Domain Service (NATS-primary)

```go
func main() {
    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()
    cfg, err := config.Load()
    if err != nil { log.Fatalf("loading config: %v", err) }
    logger, _ := zap.NewProduction()
    defer logger.Sync()

    // L1 Cache (in-process, for GET-by-ID)
    l1Cache := freecache.NewCache(100 * 1024 * 1024) // 100MB

    // NATS connection (primary communication transport)
    nc, err := nats.Connect(cfg.NATSUrl,
        nats.MaxReconnects(-1), nats.ReconnectWait(2*time.Second),
        nats.ErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, err error) {
            logger.Error("nats async error", zap.Error(err))
        }),
    )
    if err != nil { logger.Fatal("connecting to nats", zap.Error(err)) }
    js, err := nc.JetStream()
    if err != nil { logger.Fatal("creating jetstream context", zap.Error(err)) }

    // Auto-create per-service JetStream stream (MUST be before subscriptions)
    _, err = js.AddStream(&nats.StreamConfig{
        Name:     "ORDER-SERVICE",
        Subjects: []string{"tenant.*.order-service.>", "order-service._reply.>"},
        Storage:  nats.FileStorage,
        Replicas: 3,
    })
    if err != nil { logger.Fatal("creating stream", zap.Error(err)) }

    // DAL client (all DB operations via NATS to data-access-layer)
    dalClient := dal.NewClient(nc, dal.WithTimeout(5*time.Second))

    // Initialize core NATS request-reply for JetStream-based request-reply
    replyRouter := Newcore NATS request-reply(js, "order-service")
    if err := replyRouter.Start(ctx); err != nil {
        logger.Fatal("starting request handler", zap.Error(err))
    }

    // Register JetStream queue group subscription handlers (inbound adapters)
    // ALL subscriptions MUST use QueueSubscribe -- bare Subscribe is FORBIDDEN
    sub, err := js.QueueSubscribe("tenant.*.order-service.order.>", "order-service",
        orderHandler(dalClient, l1Cache, js, logger),
        nats.Durable("order-service-main"), nats.ManualAck(),
    )
    if err != nil { logger.Fatal("subscribing to orders", zap.Error(err)) }

    // Register request-reply handlers via JetStream queue subscribe
    // (NOT core NATS nc.QueueSubscribe -- use JetStream js.QueueSubscribe)
    reqSub, err := js.QueueSubscribe("tenant.*.order-service.query.>", "order-service",
        orderQueryHandler(dalClient, l1Cache, replyRouter, logger),
        nats.Durable("order-service-queries"), nats.ManualAck(),
    )
    if err != nil { logger.Fatal("subscribing to order queries", zap.Error(err)) }

    // HTTP only for health/readiness probes (NOT business endpoints)
    mux := http.NewServeMux()
    mux.HandleFunc("GET /healthz", healthHandler(nc))
    srv := &http.Server{Addr: fmt.Sprintf(":%d", cfg.Port), Handler: mux}
    go func() {
        if err := srv.ListenAndServe(); err != http.ErrServerClosed {
            logger.Fatal("http server error", zap.Error(err))
        }
    }()

    <-ctx.Done()
    shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
    defer cancel()
    _ = sub.Drain()           // Drain JetStream subscriptions first
    _ = reqSub.Drain()        // Drain JetStream query subscriptions
    _ = replyRouter.Stop()    // Stop request handler
    _ = dalClient.Close()     // Close DAL client
    nc.Close()                // Close NATS connection
    _ = srv.Shutdown(shutdownCtx)
}
```

### API Gateway Service (HTTP-primary)

Only the API Gateway exposes HTTP business endpoints to external clients.
It translates HTTP requests into NATS request-reply calls to domain services.

```go
func main() {
    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()
    cfg, err := config.Load()
    if err != nil { log.Fatalf("loading config: %v", err) }
    logger, _ := zap.NewProduction()
    defer logger.Sync()

    // NATS connection (for forwarding to domain services via JetStream)
    nc, err := nats.Connect(cfg.NATSUrl)
    if err != nil { logger.Fatal("connecting to nats", zap.Error(err)) }
    defer nc.Close()
    js, err := nc.JetStream()
    if err != nil { logger.Fatal("creating jetstream context", zap.Error(err)) }

    // Auto-create API Gateway stream for reply routing
    _, err = js.AddStream(&nats.StreamConfig{
        Name:     "API-GATEWAY",
        Subjects: []string{"api-gateway._reply.>"},
        Storage:  nats.FileStorage,
    })
    if err != nil { logger.Fatal("creating gateway stream", zap.Error(err)) }

    // Initialize core NATS request-reply for JetStream-based request-reply
    replyRouter := Newcore NATS request-reply(js, "api-gateway")
    if err := replyRouter.Start(ctx); err != nil {
        logger.Fatal("starting request handler", zap.Error(err))
    }
    defer replyRouter.Stop()

    // HTTP handlers that translate to JetStream request-reply via core NATS request-reply
    mux := http.NewServeMux()
    mux.HandleFunc("GET /healthz", healthHandler(nil, nc))
    mux.Handle("GET /api/v1/orders", gatewayHandler(js, replyRouter, "tenant.*.order-service.query.list", logger))
    mux.Handle("POST /api/v1/orders", gatewayPublishHandler(js, "tenant.*.order-service.order.created", logger))
    srv := &http.Server{Addr: fmt.Sprintf(":%d", cfg.Port), Handler: mux}

    go func() {
        if err := srv.ListenAndServe(); err != http.ErrServerClosed {
            logger.Fatal("http server error", zap.Error(err))
        }
    }()
    <-ctx.Done()
    shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
    defer cancel()
    _ = srv.Shutdown(shutdownCtx)
}
```

## Health Check Handler

Health check verifies NATS connectivity. Entity services do not have a database
pool -- all DB operations go through the DAL service via NATS.

```go
func healthHandler(nc *nats.Conn) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if nc != nil && !nc.IsConnected() {
            http.Error(w, `{"status":"unhealthy","reason":"nats"}`, http.StatusServiceUnavailable)
            return
        }
        w.Header().Set("Content-Type", "application/x-msgpack")
        _, _ = w.Write([]byte(`{"status":"healthy"}`))
    }
}
```

## Makefile Template

```makefile
APP_NAME  := <service-name>
GO_FLAGS  := -trimpath -ldflags="-s -w"

build:
	go build $(GO_FLAGS) -o bin/$(APP_NAME) ./cmd/server/
test:
	go test -race -count=1 -coverprofile=coverage.out ./...
lint:
	golangci-lint run ./...
run:
	go run ./cmd/server/
docker-build:
	docker build -t $(APP_NAME):latest .
```

## Dockerfile (Multi-Stage)

```dockerfile
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/server ./cmd/server/

FROM gcr.io/distroless/static:nonroot
COPY --from=builder /app/server /server
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/server"]
```

## Common Mistakes

1. **Missing graceful shutdown** -- The running server must drain JetStream subscriptions before closing connections. Call `sub.Drain()` before `nc.Close()`.
2. **Hardcoded config values** -- Load everything from environment variables.
3. **Skipping health check** -- Every service needs `/healthz` for K8s probes, including NATS connectivity status.
4. **Using `context.Background()` in handlers** -- Derive from the incoming context (request context for HTTP, extracted trace context for NATS messages).
5. **Using HTTP handlers for inter-service communication** -- Domain services receive requests via NATS subscriptions, not HTTP handlers. Only the API Gateway exposes HTTP business endpoints.
6. **Missing NATS connection setup in service bootstrap** -- Every domain service must establish a NATS connection, JetStream context, and auto-create its per-service stream during initialization, alongside the database pool.
7. **Using core NATS subscribe/request** -- All subscriptions MUST use JetStream `QueueSubscribe` with queue groups. Core NATS `nc.Subscribe() without queue group is FORBIDDEN — use nc.QueueSubscribe() for request handlers or js.QueueSubscribe() for event subscribers (use `nc.Request()` for RPC instead). Use `js.QueueSubscribe` for subscriptions and the core NATS request-reply pattern for request-reply.
8. **Missing per-service stream creation** -- Every service must create its own JetStream stream on startup with subjects `["tenant.*.{service}.>", ""]`. This must happen after NATS connection but before registering any subscription handlers.
9. **Connecting entity services to PostgreSQL** -- Entity services use DAL via NATS, not pgxpool. Only the data-access-layer service imports pgxpool and manages database connections.
