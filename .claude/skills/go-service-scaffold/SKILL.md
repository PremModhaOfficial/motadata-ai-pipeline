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
    DatabaseURL     string
    NATSUrl         string
    LogLevel        string
    ShutdownTimeout time.Duration
}

func Load() (Config, error) {
    port, err := strconv.Atoi(getEnv("PORT", "8080"))
    if err != nil { return Config{}, fmt.Errorf("invalid PORT: %w", err) }
    dbURL := os.Getenv("DATABASE_URL")
    if dbURL == "" { return Config{}, fmt.Errorf("DATABASE_URL is required") }
    return Config{
        Port: port, DatabaseURL: dbURL,
        NATSUrl: getEnv("NATS_URL", "nats://localhost:4222"),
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

    // Database connection
    pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
    if err != nil { logger.Fatal("connecting to database", zap.Error(err)) }
    defer pool.Close()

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

    // Register NATS subscription handlers (inbound adapters)
    sub, err := js.QueueSubscribe("tenant.*.orders.>", "order-service",
        orderHandler(pool, js, logger),
        nats.Durable("order-service-main"), nats.ManualAck(),
    )
    if err != nil { logger.Fatal("subscribing to orders", zap.Error(err)) }

    // Register NATS request-reply handlers (replaces gRPC endpoints)
    reqSub, err := nc.QueueSubscribe("tenant.*.order.query.>", "order-service",
        orderQueryHandler(pool, logger))
    if err != nil { logger.Fatal("subscribing to order queries", zap.Error(err)) }

    // HTTP only for health/readiness probes (NOT business endpoints)
    mux := http.NewServeMux()
    mux.HandleFunc("GET /healthz", healthHandler(pool, nc))
    srv := &http.Server{Addr: fmt.Sprintf(":%d", cfg.Port), Handler: mux}
    go func() {
        if err := srv.ListenAndServe(); err != http.ErrServerClosed {
            logger.Fatal("http server error", zap.Error(err))
        }
    }()

    <-ctx.Done()
    shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
    defer cancel()
    _ = sub.Drain()
    _ = reqSub.Drain()
    nc.Close()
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

    // NATS connection (for forwarding to domain services)
    nc, err := nats.Connect(cfg.NATSUrl)
    if err != nil { logger.Fatal("connecting to nats", zap.Error(err)) }
    defer nc.Close()

    // HTTP handlers that translate to NATS request-reply
    mux := http.NewServeMux()
    mux.HandleFunc("GET /healthz", healthHandler(nil, nc))
    mux.Handle("GET /api/v1/orders", gatewayHandler(nc, "order.query.list", logger))
    mux.Handle("POST /api/v1/orders", gatewayPublishHandler(nc, "order.created", logger))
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

Health check includes both database and NATS connectivity.

```go
func healthHandler(pool *pgxpool.Pool, nc *nats.Conn) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if pool != nil {
            if err := pool.Ping(r.Context()); err != nil {
                http.Error(w, `{"status":"unhealthy","reason":"database"}`, http.StatusServiceUnavailable)
                return
            }
        }
        if nc != nil && !nc.IsConnected() {
            http.Error(w, `{"status":"unhealthy","reason":"nats"}`, http.StatusServiceUnavailable)
            return
        }
        w.Header().Set("Content-Type", "application/json")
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
FROM golang:1.22-alpine AS builder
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

1. **Missing graceful shutdown** -- The running server must drain NATS subscriptions before closing connections. Call `sub.Drain()` before `nc.Close()`.
2. **Hardcoded config values** -- Load everything from environment variables.
3. **Skipping health check** -- Every service needs `/healthz` for K8s probes, including NATS connectivity status.
4. **Using `context.Background()` in handlers** -- Derive from the incoming context (request context for HTTP, extracted trace context for NATS messages).
5. **Using HTTP handlers for inter-service communication** -- Domain services receive requests via NATS subscriptions, not HTTP handlers. Only the API Gateway exposes HTTP business endpoints.
6. **Missing NATS connection setup in service bootstrap** -- Every domain service must establish a NATS connection and JetStream context during initialization, alongside the database pool.
