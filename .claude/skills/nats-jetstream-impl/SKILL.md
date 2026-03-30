---
name: nats-jetstream-impl
description: >
  Concrete Go implementation patterns for hybrid NATS communication.
  Core NATS nc.Request() for synchronous RPC. JetStream WorkQueue streams
  for durable async events. Covers per-service event stream bootstrapping,
  core NATS request handlers with queue groups, JetStream event publishers
  with retry, JetStream event subscribers with queue groups, CloudEvents
  publishing, and the separation between request-reply (core) and events
  (JetStream). PRIMARY reference for sdk-implementor and code-generator.
---

# NATS Implementation Patterns — Hybrid Model

Concrete Go implementation patterns for the hybrid NATS communication model:
- **Core NATS** for synchronous request-reply (RPC)
- **JetStream** for durable async events (pub/sub with WorkQueue retention)

## When to Activate
- When sdk-implementor builds the NATS SDK library (`src/pkg/nats/`)
- When code-generator writes NATS adapter code for any service
- When test-generator writes NATS integration tests
- Used by: sdk-implementor, code-generator, test-spec-generator, guardrail-validator

## Communication Model Summary

| Pattern | NATS Layer | Go API | Stream Needed? | Use When |
|---------|-----------|--------|----------------|----------|
| Synchronous RPC | Core NATS | `nc.RequestMsg()`, `nc.QueueSubscribe()` | NO | API gateway → service, service → service queries |
| Domain Events | JetStream | `js.PublishMsg()`, `js.QueueSubscribe()` | YES (WorkQueue) | State changes, notifications, audit trail |
| Fire-and-forget publish | — | `nc.Publish()` — **FORBIDDEN** | — | Never — use nc.Request or js.PublishMsg |

## 1. Per-Service Event Stream Bootstrap

Each service creates ONE JetStream stream for its **domain events** at startup.
Request-reply subjects do NOT go through JetStream — they use core NATS.

```go
package nats

import (
    "fmt"
    "strings"
    "time"

    "github.com/nats-io/nats.go"
)

// EnsureEventStream creates or updates the service's JetStream stream for
// domain events (idempotent). Request-reply uses core NATS, not JetStream.
func EnsureEventStream(js nats.JetStreamContext, serviceName string, replicas int) error {
    streamName := strings.ToUpper(strings.ReplaceAll(serviceName, "-", "_"))

    // Only capture event subjects — request subjects use core NATS
    subjects := []string{
        fmt.Sprintf("tenant.*.%s.*.event.>", serviceName),
    }

    cfg := &nats.StreamConfig{
        Name:       streamName,
        Subjects:   subjects,
        Retention:  nats.WorkQueuePolicy, // Messages removed after ack
        Storage:    nats.FileStorage,
        Replicas:   replicas,
        MaxAge:     72 * time.Hour,
        MaxBytes:   1 << 30, // 1GB
        Discard:    nats.DiscardOld,
        Duplicates: 2 * time.Minute,
    }

    _, err := js.StreamInfo(streamName)
    if err == nil {
        _, err = js.UpdateStream(cfg)
        return err
    }
    _, err = js.AddStream(cfg)
    return err
}
```

## 2. Core NATS Request-Reply (RPC)

### 2a. Requester — nc.RequestMsg()

Used by api-gateway and services that need synchronous responses.

```go
// Request sends a synchronous request via core NATS and waits for a reply.
// This is the standard pattern for RPC (api-gateway → service, service → service).
func (c *Client) Request(ctx context.Context, subject string, payload []byte, timeout time.Duration) (*nats.Msg, error) {
    msg := nats.NewMsg(subject)
    msg.Data = payload

    // Inject tenant context
    if tid := TenantIDFromContext(ctx); tid != "" {
        msg.Header.Set("Nats-Tenant-Id", tid)
    }
    if uid := UserIDFromContext(ctx); uid != "" {
        msg.Header.Set("Nats-User-Id", uid)
    }

    // Inject trace context for distributed tracing
    InjectTraceHeaders(ctx, msg.Header)

    reply, err := c.nc.RequestMsg(msg, timeout)
    if err != nil {
        return nil, fmt.Errorf("request to %s: %w", subject, err)
    }
    return reply, nil
}
```

### 2b. Responder — nc.QueueSubscribe()

Services register request handlers using core NATS queue subscriptions.
Queue groups ensure only one replica handles each request.

```go
// RegisterRequestHandler subscribes to a request subject via core NATS
// with a queue group. The handler processes the request and replies directly.
func RegisterRequestHandler(
    nc *nats.Conn,
    subject string,
    service string,
    handlerName string,
    handler func(ctx context.Context, req []byte) (resp []byte, err error),
    logger *slog.Logger,
) (*nats.Subscription, error) {
    queue := fmt.Sprintf("%s-%s", service, handlerName)

    return nc.QueueSubscribe(subject, queue, func(msg *nats.Msg) {
        ctx := ExtractTraceContext(context.Background(), msg.Header)

        resp, err := handler(ctx, msg.Data)

        reply := nats.NewMsg(msg.Reply) // core NATS sets msg.Reply automatically
        if err != nil {
            reply.Header.Set("Nats-Reply-Status", "error")
            reply.Data = marshalError(err)
        } else {
            reply.Header.Set("Nats-Reply-Status", "success")
            reply.Data = resp
        }
        InjectTraceHeaders(ctx, reply.Header)

        if err := msg.RespondMsg(reply); err != nil {
            logger.Error("failed to send reply", "subject", subject, "error", err)
        }
    })
}

func marshalError(err error) []byte {
    // MsgPack is the sole wire format for all inter-service communication
    data, _ := msgpack.Marshal(map[string]interface{}{
        "success": false,
        "error":   map[string]string{"code": "INTERNAL_ERROR", "message": err.Error()},
    })
    return data
}
```

## 3. JetStream Event Publishing

For domain events that need durability, at-least-once delivery, and replay.

```go
// PublishEvent publishes a domain event to JetStream with retry.
func (p *EventPublisher) PublishEvent(ctx context.Context, subject string, payload []byte) error {
    msg := nats.NewMsg(subject)
    msg.Data = payload
    InjectTraceHeaders(ctx, msg.Header)

    if tid := TenantIDFromContext(ctx); tid != "" {
        msg.Header.Set("Nats-Tenant-Id", tid)
    }

    // Retry up to 3 times with backoff
    var lastErr error
    for attempt := range 3 {
        if ctx.Err() != nil {
            return ctx.Err()
        }
        _, err := p.js.PublishMsg(msg)
        if err == nil {
            return nil
        }
        lastErr = err
        time.Sleep(time.Duration(attempt+1) * 100 * time.Millisecond)
    }
    return fmt.Errorf("publish event to %s after 3 attempts: %w", subject, lastErr)
}
```

### CloudEvents Envelope

```go
// PublishCloudEvent publishes a CloudEvents 1.0 domain event via JetStream.
func (p *EventPublisher) PublishCloudEvent(ctx context.Context, event CloudEvent) error {
    msg := nats.NewMsg(event.Subject)
    msg.Data = event.Data
    msg.Header.Set("ce-specversion", "1.0")
    msg.Header.Set("ce-type", event.Type)
    msg.Header.Set("ce-source", event.Source)
    msg.Header.Set("ce-id", event.ID)
    msg.Header.Set("ce-time", event.Time.Format(time.RFC3339))
    msg.Header.Set("Nats-Tenant-Id", event.TenantID)
    InjectTraceHeaders(ctx, msg.Header)

    _, err := p.js.PublishMsg(msg)
    return err
}
```

## 4. JetStream Event Subscription

Event subscribers use JetStream queue groups for durable, load-balanced processing.

```go
// SubscribeEvent registers a durable JetStream queue subscriber for domain events.
func SubscribeEvent(
    js nats.JetStreamContext,
    subject string,
    service string,
    handlerName string,
    handler func(ctx context.Context, msg *nats.Msg) error,
    logger *slog.Logger,
) (*nats.Subscription, error) {
    queue := fmt.Sprintf("%s-%s", service, handlerName)
    durable := fmt.Sprintf("%s_%s", service, handlerName)

    return js.QueueSubscribe(subject, queue, func(msg *nats.Msg) {
        ctx := ExtractTraceContext(context.Background(), msg.Header)

        if err := handler(ctx, msg); err != nil {
            logger.Error("event handler failed",
                "subject", subject, "queue", queue, "error", err)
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

## 5. Service Startup Pattern

```go
func main() {
    ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
    defer cancel()

    // 1. Connect to NATS (core connection)
    nc, err := nats.Connect(cfg.NATSURL, /* options */)

    // 2. Get JetStream context (for event pub/sub)
    js, err := nc.JetStream()

    // 3. Create event stream (idempotent, WorkQueue retention)
    EnsureEventStream(js, "identity", cfg.Replicas)

    // 4. Register REQUEST handlers (core NATS — nc.QueueSubscribe)
    RegisterRequestHandler(nc, "tenant.*.identity.user.request.create", "identity", "create-user", handler, logger)
    RegisterRequestHandler(nc, "tenant.*.identity.user.request.get",    "identity", "get-user",    handler, logger)

    // 5. Register EVENT subscribers (JetStream — js.QueueSubscribe)
    SubscribeEvent(js, "tenant.*.access-control.user-role.event.>", "identity", "role-events", handler, logger)

    // 6. Create event publisher (JetStream)
    publisher := NewEventPublisher(js)

    // 7. Graceful shutdown
    <-ctx.Done()
    nc.Drain()
    nc.Close()
}
```

## 6. Banned Patterns

```go
// FORBIDDEN — no durability, no acknowledgment
nc.Publish(subject, data)

// FORBIDDEN — use js.QueueSubscribe for events
js.Subscribe(subject, handler)  // missing queue group

// FORBIDDEN — JetStream is overkill for RPC, use nc.Request
js.PublishMsg(requestMsg)  // for request-reply (use nc.RequestMsg instead)
```

## 7. Guardrail Checks

The `no-fire-and-forget` guardrail checks:
```bash
# nc.Publish is FORBIDDEN (no durability, no response)
grep -rn "nc\.Publish(" src/services/ src/gateway/ src/pkg/ | grep -v "_test.go" | grep -v "// banned"

# JetStream for request-reply is FORBIDDEN (unnecessary overhead)
# Request subjects should NOT appear in stream configs
grep -rn "request\." src/pkg/nats/ | grep "StreamConfig\|AddStream\|Subjects"
```

## 8. Testing Patterns

```go
// For request-reply tests — use core NATS embedded server
func TestCreateUser(t *testing.T) {
    nc, _ := natstest.StartServer(t)
    // Register handler on test server
    nc.QueueSubscribe("tenant.*.identity.user.request.create", "test", func(msg *nats.Msg) {
        resp, _ := msgpack.Marshal(map[string]bool{"success": true})
        msg.Respond(resp)
    })
    // Send request
    reply, err := nc.Request("tenant.test.identity.user.request.create", payload, 5*time.Second)
    assert.NoError(t, err)
}

// For event tests — use JetStream test server
func TestUserCreatedEvent(t *testing.T) {
    js := jetsreamtest.StartServer(t)
    EnsureEventStream(js, "identity", 1)
    // Subscribe and publish event
    js.QueueSubscribe("tenant.*.identity.user.event.created", "test-handler", handler, nats.Durable("test"))
    js.PublishMsg(&nats.Msg{Subject: "tenant.test.identity.user.event.created", Data: payload})
}
```
