---
name: nats-patterns
description: >
  Hybrid NATS communication patterns for Go microservices. Core NATS
  request-reply (nc.Request) for synchronous RPC. JetStream WorkQueue
  streams for durable async events with queue-group subscribers.
  Covers connection options, per-service stream auto-creation,
  publish with retry, queue-group subscriptions (mandatory for events),
  core NATS request-reply (nc.Request for RPC), KV store (optional
  utility), tenant-scoped subject naming, trace context propagation,
  and DLQ handling.
  Keywords: NATS, JetStream, publish, subscribe, request-reply,
  nc.Request, KV, tenant, stream, consumer, subject, queue group,
  WorkQueue, reconnect.
---

# NATS Patterns — Hybrid Model

Standardizes NATS usage across all microservices for consistent
tenant isolation, error handling, and observability.

## Communication Model (TWO patterns)

| Pattern | Transport | Use Case | Durability | API |
|---------|-----------|----------|------------|-----|
| **Request-Reply (RPC)** | Core NATS | Synchronous queries, commands needing response | None (ephemeral) | `nc.Request()`, `nc.Subscribe()` |
| **Events (Pub/Sub)** | JetStream WorkQueue | Domain events, async notifications, audit trail | Durable (at-least-once) | `js.PublishMsg()`, `js.QueueSubscribe()` |

**Rule: Use the RIGHT transport for the RIGHT pattern.**
- `nc.Request()` → when you need a response (api-gateway→service, service→service RPC)
- `js.PublishMsg()` → when you fire-and-forget an event (user.created, password.reset_requested)
- `nc.Publish()` → FORBIDDEN (use `nc.Request()` for RPC or `js.PublishMsg()` for events)

## When to Activate
- When implementing messaging between services
- When designing NATS subject hierarchies or stream/consumer topology
- When implementing request-reply via core NATS
- When implementing event publishing via JetStream
- Used by: api-designer, infrastructure-architect, sdk-designer, code-generator, sdk-implementor

## Tenant-Scoped Subject Naming

```
# Request-Reply subjects (core NATS)
tenant.{tenant_id}.{target_service}.{entity}.request.{operation}
  tenant.abc123.identity.user.request.create
  tenant.abc123.access-control.permission.request.check

# Event subjects (JetStream)
tenant.{tenant_id}.{service}.{entity}.event.{action}
  tenant.abc123.identity.user.event.created
  tenant.abc123.identity.user.event.deactivated

# Control-plane subjects (no tenant prefix)
platform.tenant.request.provision
platform.tenant.event.provisioned

# Wildcards
tenant.*.identity.>              # All tenants, all identity subjects
tenant.abc123.identity.>         # Specific tenant, all identity subjects
```

Tenant ID is always the second segment. Service name is always the third.

## Connection Options

```go
func Connect(url string, logger *slog.Logger) (*nats.Conn, error) {
    return nats.Connect(url,
        nats.MaxReconnects(-1), nats.ReconnectWait(2*time.Second),
        nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
            logger.Warn("nats disconnected", "error", err)
        }),
        nats.ReconnectHandler(func(nc *nats.Conn) {
            logger.Info("nats reconnected", "url", nc.ConnectedUrl())
        }),
        nats.ErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, err error) {
            logger.Error("nats async error", "error", err)
        }),
    )
}
```

## Per-Service Stream — Auto-Creation on Startup (Events Only)

Each service owns ONE JetStream stream for its **domain events**. The stream
uses `WorkQueuePolicy` — messages are removed once acknowledged.

Streams do NOT capture request-reply subjects (those use core NATS).

```go
func EnsureStream(js nats.JetStreamContext, serviceName string) error {
    streamName := strings.ToUpper(strings.ReplaceAll(serviceName, "-", "_"))
    _, err := js.StreamInfo(streamName)
    if err == nil {
        return nil // stream already exists
    }
    _, err = js.AddStream(&nats.StreamConfig{
        Name:       streamName,
        Subjects:   []string{
            fmt.Sprintf("tenant.*.%s.*.event.>", serviceName),
        },
        Retention:  nats.WorkQueuePolicy,
        Storage:    nats.FileStorage,
        Replicas:   3, // 1 in dev
        MaxAge:     7 * 24 * time.Hour,
        Discard:    nats.DiscardOld,
        Duplicates: 2 * time.Minute,
    })
    return err
}
```

**Stream design rules:**
1. One stream per service (NOT per domain or bounded context).
2. Stream name = `UPPER_SNAKE_CASE(service-name)` (e.g., `IDENTITY`).
3. Subjects capture ONLY event subjects (`*.event.>`), NOT request subjects.
4. Retention = `WorkQueuePolicy` — messages removed after ack.
5. Replicas = 3 in production (one per AZ), 1 in dev/test.

## Request-Reply via Core NATS (nc.Request)

For synchronous RPC (api-gateway → service, service → service queries),
use core NATS `nc.Request()`. This is simple, fast, and has built-in timeout.

### Requester (e.g., API Gateway)

```go
// Request sends a synchronous request to a service and waits for a reply.
func (c *Client) Request(ctx context.Context, subject string, data []byte, timeout time.Duration) (*nats.Msg, error) {
    msg := &nats.Msg{
        Subject: subject,
        Data:    data,
        Header:  nats.Header{},
    }

    // Inject tenant context and trace headers
    if tenantID, ok := tenant.IDFrom(ctx); ok {
        msg.Header.Set("Nats-Tenant-Id", tenantID)
    }
    InjectTraceHeaders(ctx, msg.Header)

    reply, err := c.nc.RequestMsg(msg, timeout)
    if err != nil {
        return nil, fmt.Errorf("request to %s: %w", subject, err)
    }
    return reply, nil
}
```

### Responder (e.g., identity-service)

Services subscribe to request subjects using core NATS `nc.Subscribe()` with
a queue group for load balancing across replicas.

```go
// HandleRequest registers a core NATS subscription (with queue group) that
// processes synchronous requests and replies directly.
func HandleRequest(
    nc *nats.Conn,
    subject, service, handlerName string,
    handler func(ctx context.Context, data []byte) ([]byte, error),
    logger *slog.Logger,
) (*nats.Subscription, error) {
    queueGroup := fmt.Sprintf("%s-%s", service, handlerName)
    return nc.QueueSubscribe(subject, queueGroup, func(msg *nats.Msg) {
        ctx := extractTraceContext(context.Background(), msg.Header)

        resp, err := handler(ctx, msg.Data)
        if err != nil {
            errData, _ := msgpack.Marshal(map[string]interface{}{
                "success": false,
                "error":   map[string]string{"code": "INTERNAL_ERROR", "message": err.Error()},
            })
            errReply := &nats.Msg{
                Data:   errData,
                Header: nats.Header{},
            }
            errReply.Header.Set("Nats-Reply-Status", "error")
            msg.RespondMsg(errReply)
            return
        }

        reply := &nats.Msg{
            Data:   resp,
            Header: nats.Header{},
        }
        reply.Header.Set("Nats-Reply-Status", "success")
        msg.RespondMsg(reply)
    })
}
```

### Request-Reply Subject Conventions

```
# Request subjects — core NATS (no stream needed)
tenant.{tenant_id}.{target_service}.{entity}.request.{operation}
  tenant.abc123.identity.user.request.create
  tenant.abc123.access-control.permission.request.check

# The responder subscribes with a wildcard:
tenant.*.identity.user.request.>     (identity-service)
tenant.*.access-control.*.request.>  (access-control-service)
```

## Event Publishing via JetStream

For domain events (fire-and-forget, durable, at-least-once delivery),
use JetStream `js.PublishMsg()`.

```go
type EventPublisher struct { js nats.JetStreamContext }

func (p *EventPublisher) PublishEvent(ctx context.Context, subject string, data []byte, headers map[string]string) error {
    msg := &nats.Msg{Subject: subject, Data: data, Header: nats.Header{}}
    for k, v := range headers { msg.Header.Set(k, v) }
    InjectTraceHeaders(ctx, msg.Header)

    var lastErr error
    for attempt := range 3 {
        if ctx.Err() != nil { return ctx.Err() }
        if _, err := p.js.PublishMsg(msg); err != nil {
            lastErr = err
            time.Sleep(time.Duration(attempt+1) * 100 * time.Millisecond)
            continue
        }
        return nil
    }
    return fmt.Errorf("publish event to %s after 3 attempts: %w", subject, lastErr)
}
```

## Event Subscription via JetStream Queue Group

ALL event subscribers MUST use JetStream queue groups for load balancing.
Queue group naming: `{service}-{handler-name}`.

```go
func SubscribeEvent(
    js nats.JetStreamContext,
    subject, service, handlerName, durable string,
    handler func(ctx context.Context, msg *nats.Msg) error,
    logger *slog.Logger,
) (*nats.Subscription, error) {
    queueGroup := fmt.Sprintf("%s-%s", service, handlerName)
    return js.QueueSubscribe(subject, queueGroup, func(msg *nats.Msg) {
        ctx := extractTraceContext(context.Background(), msg.Header)
        if err := handler(ctx, msg); err != nil {
            logger.Error("event handling failed",
                "subject", subject, "queue_group", queueGroup, "error", err)
            _ = msg.Nak()
            return
        }
        _ = msg.Ack()
    },
        nats.Durable(durable),
        nats.ManualAck(),
        nats.AckWait(30*time.Second),
        nats.MaxDeliver(5),
    )
}
```

## Trace Context Propagation

```go
func InjectTraceHeaders(ctx context.Context, headers nats.Header) {
    otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(headers))
}

func extractTraceContext(ctx context.Context, headers nats.Header) context.Context {
    return otel.GetTextMapPropagator().Extract(ctx, propagation.HeaderCarrier(headers))
}
```

## KV Store Operations (Optional Utility)

KV Store is an **optional local utility** for caching, feature flags, and
lightweight shared state. It is **NOT for inter-service communication**.

```go
type KVStore struct { kv nats.KeyValue }

func NewKVStore(js nats.JetStreamContext, bucket string) (*KVStore, error) {
    kv, err := js.CreateKeyValue(&nats.KeyValueConfig{
        Bucket: bucket, TTL: 24 * time.Hour, Storage: nats.FileStorage,
    })
    if err != nil { return nil, fmt.Errorf("creating KV bucket %s: %w", bucket, err) }
    return &KVStore{kv: kv}, nil
}
```

## Dead Letter Queue Pattern

```go
func (d *DLQPublisher) PublishToDLQ(msg *nats.Msg, reason error, deliveryCount uint64) error {
    dlqSubject := fmt.Sprintf("_system.dlq.%s", msg.Subject)
    dlqMsg := &nats.Msg{Subject: dlqSubject, Data: msg.Data, Header: nats.Header{}}
    dlqMsg.Header.Set("X-Original-Subject", msg.Subject)
    dlqMsg.Header.Set("X-Failure-Reason", reason.Error())
    dlqMsg.Header.Set("X-Delivery-Count", fmt.Sprintf("%d", deliveryCount))
    dlqMsg.Header.Set("X-DLQ-Timestamp", time.Now().UTC().Format(time.RFC3339))
    _, err := d.js.PublishMsg(dlqMsg)
    return err
}
```

## Service Startup Initialization

```go
func InitNATS(ctx context.Context, natsURL, serviceName string, logger *slog.Logger) (*nats.Conn, nats.JetStreamContext, error) {
    // 1. Connect to NATS (core connection — used for request-reply)
    nc, err := Connect(natsURL, logger)
    if err != nil {
        return nil, nil, fmt.Errorf("nats connect: %w", err)
    }

    // 2. Get JetStream context (used for event pub/sub)
    js, err := nc.JetStream()
    if err != nil {
        return nil, nil, fmt.Errorf("jetstream context: %w", err)
    }

    // 3. Ensure this service's event stream exists (idempotent)
    if err := EnsureStream(js, serviceName); err != nil {
        return nil, nil, fmt.Errorf("ensure stream: %w", err)
    }

    // 4. Register request handlers via nc.QueueSubscribe (core NATS)
    // 5. Register event subscribers via js.QueueSubscribe (JetStream)

    logger.Info("NATS initialized",
        "service", serviceName,
        "stream", strings.ToUpper(strings.ReplaceAll(serviceName, "-", "_")),
    )
    return nc, js, nil
}
```

## Common Mistakes

1. **Using `nc.Publish()` for fire-and-forget.** Use `js.PublishMsg()` for events
   (durable) or `nc.Request()` for RPC (gets a response). `nc.Publish()` has no
   acknowledgment and no durability — it is FORBIDDEN.

2. **Using JetStream for request-reply.** JetStream adds unnecessary storage overhead
   and latency for synchronous RPC. Use core NATS `nc.Request()` instead.

3. **Subscribing to events without a queue group.** Every JetStream event subscriber
   MUST use `js.QueueSubscribe()`. Without it, every replica processes every message.

4. **Omitting tenant ID from subjects.** Cross-tenant data leakage risk. Every subject
   must follow `tenant.{tenant_id}.{service}.{entity}.{request|event}.{action}`.

5. **Not propagating trace context.** Breaks distributed tracing. Always call
   `InjectTraceHeaders` before publishing/requesting and `extractTraceContext` in handlers.

6. **Closing connection before draining.** Call `sub.Drain()` before `nc.Close()`.

7. **Not calling EnsureStream on startup.** Every service must auto-create its event
   stream on startup. Without it, event publishing will fail.

8. **Using HTTP or gRPC for inter-service calls.** ALL inter-service communication
   must use NATS (core for RPC, JetStream for events). HTTP is only for the API
   Gateway's external endpoints.

9. **Mixing request and event subjects in the same stream.** Streams should only capture
   event subjects (`*.event.>`). Request subjects use core NATS (no stream needed).
