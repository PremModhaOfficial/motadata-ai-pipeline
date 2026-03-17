---
name: nats-patterns
description: >
  NATS JetStream-ONLY code patterns for Go microservices. JetStream is the
  sole communication layer — core NATS APIs (nc.Publish, nc.Subscribe,
  nc.Request) are FORBIDDEN. Covers per-service stream auto-creation,
  publish with retry, queue-group subscriptions (mandatory), JetStream
  reply-topic request-reply (ReplyRouter pattern), KV store (optional
  utility), tenant-scoped subject naming
  (tenant.{tenant_id}.{service}.{entity}.{action}), trace context
  propagation via message headers, connection options, and DLQ handling.
  Keywords: NATS, JetStream, publish, subscribe, request-reply, ReplyRouter,
  KV, tenant, stream, consumer, subject, queue group, reconnect.
---

# NATS Patterns — JetStream Only

Standardizes NATS JetStream usage across all microservices for consistent
tenant isolation, error handling, and observability.

**CRITICAL RULE: JetStream ONLY. Core NATS APIs are FORBIDDEN.**
`nc.Publish()`, `nc.Subscribe()`, `nc.Request()`, `nc.RequestWithContext()`,
`nc.RequestMsgWithContext()` — NEVER use these. ALL communication goes
through JetStream APIs (`js.PublishMsg`, `js.QueueSubscribe`, etc.).

## When to Activate
- When implementing async messaging between services
- When designing NATS subject hierarchies or stream/consumer topology
- When implementing request-reply via JetStream reply topics
- When implementing KV store for local caching or feature flags (NOT inter-service communication)
- Used by: api-designer, infrastructure-architect, sdk-designer, code-generator, sdk-implementor

## Tenant-Scoped Subject Naming

```
# Events
tenant.{tenant_id}.{service}.{entity}.{action}
  tenant.abc123.order-service.orders.created
  tenant.abc123.order-service.orders.status_changed

# Requests (synchronous-style queries via JetStream)
tenant.{tenant_id}.{target_service}.{entity}.request.{operation}
  tenant.abc123.user-service.users.request.get_by_id
  tenant.abc123.order-service.orders.request.list_by_status

# Replies (routed back to requester via JetStream)
{requester_service}._reply.{correlation_id}
  api-gateway._reply.550e8400-e29b-41d4-a716-446655440000

# Wildcards
tenant.*.order-service.>         # All tenants, all order-service subjects
tenant.abc123.order-service.>    # Specific tenant, all order-service subjects
```

Tenant ID is always the second segment. Service name is always the third.
Use `>` for multi-level, `*` for single level.

## Connection Options

```go
func Connect(url string, logger *zap.Logger) (*nats.Conn, error) {
    return nats.Connect(url,
        nats.MaxReconnects(-1), nats.ReconnectWait(2*time.Second),
        nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
            logger.Warn("nats disconnected", zap.Error(err))
        }),
        nats.ReconnectHandler(func(nc *nats.Conn) {
            logger.Info("nats reconnected", zap.String("url", nc.ConnectedUrl()))
        }),
        nats.ErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, err error) {
            logger.Error("nats async error", zap.Error(err))
        }),
    )
}
```

## Per-Service Stream — Auto-Creation on Startup

Each service owns exactly ONE JetStream stream. The stream name is the
service name in UPPER_SNAKE_CASE. On startup, the service checks if its
stream exists and creates it if not (idempotent).

```go
// EnsureStream is called once on service startup. It creates the service's
// stream if it doesn't already exist. This is idempotent — safe to call
// on every restart.
func EnsureStream(js nats.JetStreamContext, serviceName string) error {
    streamName := strings.ToUpper(strings.ReplaceAll(serviceName, "-", "_"))
    _, err := js.StreamInfo(streamName)
    if err == nil {
        return nil // stream already exists
    }
    _, err = js.AddStream(&nats.StreamConfig{
        Name:       streamName,
        Subjects:   []string{fmt.Sprintf("tenant.*.%s.>", serviceName), fmt.Sprintf("%s._reply.>", serviceName)},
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
2. Stream name = `UPPER_SNAKE_CASE(service-name)` (e.g., `ORDER_SERVICE`).
3. Subjects include both event/request subjects and reply subjects.
4. Replicas = 3 in production (one per AZ), 1 in dev/test.
5. Retention = `WorkQueuePolicy` for task-style processing.

### DLQ Stream (Shared)

```go
func EnsureDLQStream(js nats.JetStreamContext) error {
    _, err := js.StreamInfo("DLQ")
    if err == nil {
        return nil
    }
    _, err = js.AddStream(&nats.StreamConfig{
        Name:       "DLQ",
        Subjects:   []string{"_system.dlq.>"},
        Retention:  nats.LimitsPolicy,
        Storage:    nats.FileStorage,
        Replicas:   3,
        MaxAge:     90 * 24 * time.Hour,
        Discard:    nats.DiscardOld,
    })
    return err
}
```

## Publish with Retry

```go
type Publisher struct { js nats.JetStreamContext }

func (p *Publisher) Publish(ctx context.Context, subject string, data []byte, headers map[string]string) error {
    msg := &nats.Msg{Subject: subject, Data: data, Header: nats.Header{}}
    for k, v := range headers { msg.Header.Set(k, v) }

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
    return fmt.Errorf("publish to %s after 3 attempts: %w", subject, lastErr)
}
```

## Subscribe with Queue Group — The ONLY Way to Subscribe

ALL subscribers MUST use queue groups for load balancing. There is no
valid use case for subscribing without a queue group.

Queue group naming: `{service}-{handler-name}`.

```go
// SubscribeWithQueueGroup is the ONLY sanctioned way to subscribe to NATS
// subjects. Direct subscribes without queue groups are forbidden.
func SubscribeWithQueueGroup(
    js nats.JetStreamContext,
    subject, queueGroup, durable string,
    handler func(*nats.Msg),
    opts ...nats.SubOpt,
) (*nats.Subscription, error) {
    defaultOpts := []nats.SubOpt{
        nats.Durable(durable),
        nats.ManualAck(),
        nats.AckWait(30 * time.Second),
        nats.MaxDeliver(5),
    }
    allOpts := append(defaultOpts, opts...)
    return js.QueueSubscribe(subject, queueGroup, handler, allOpts...)
}
```

### Handler Wrapper with Trace Extraction and Error Handling

```go
func Subscribe(
    js nats.JetStreamContext, subject, service, handlerName, durable string,
    handler func(ctx context.Context, msg *nats.Msg) error, logger *zap.Logger,
) (*nats.Subscription, error) {
    queueGroup := fmt.Sprintf("%s-%s", service, handlerName)
    return SubscribeWithQueueGroup(js, subject, queueGroup, durable, func(msg *nats.Msg) {
        ctx := extractTraceContext(context.Background(), msg.Header)
        if err := handler(ctx, msg); err != nil {
            logger.Error("message handling failed",
                zap.String("subject", subject),
                zap.String("queue_group", queueGroup),
                zap.Error(err),
            )
            _ = msg.Nak()
            return
        }
        _ = msg.Ack()
    })
}
```

## Request-Reply via JetStream Reply Topics

**NOT core NATS request-reply.** This pattern uses JetStream publish to a
request subject with a `Reply-Subject` header. The responder publishes the
response to the reply subject via JetStream. The requester maintains a
single JetStream subscription on `{service}._reply.>` with an in-memory
correlation map to route replies to waiting goroutines.

### ReplyRouter — Single Subscription for All Replies

```go
// ReplyRouter manages JetStream-based request-reply for a service.
// It maintains a single subscription on {service}._reply.> and routes
// incoming replies to waiting goroutines via correlation ID.
type ReplyRouter struct {
    mu       sync.RWMutex
    pending  map[string]chan *nats.Msg
    sub      *nats.Subscription
}

func NewReplyRouter(js nats.JetStreamContext, serviceName string) (*ReplyRouter, error) {
    r := &ReplyRouter{pending: make(map[string]chan *nats.Msg)}
    sub, err := js.QueueSubscribe(
        fmt.Sprintf("%s._reply.>", serviceName),
        fmt.Sprintf("%s-reply-router", serviceName),
        r.handleReply,
        nats.ManualAck(),
    )
    if err != nil { return nil, err }
    r.sub = sub
    return r, nil
}

func (r *ReplyRouter) handleReply(msg *nats.Msg) {
    // Extract correlation ID from subject: {service}._reply.{correlationID}
    parts := strings.SplitN(msg.Subject, "._reply.", 2)
    if len(parts) != 2 { msg.Ack(); return }
    correlationID := parts[1]

    r.mu.RLock()
    ch, ok := r.pending[correlationID]
    r.mu.RUnlock()

    if ok {
        ch <- msg
    }
    msg.Ack()
}

// Request publishes a request to the target service via JetStream and waits
// for a reply on the service's reply subject. The reply is routed back via
// the in-memory correlation map.
func (r *ReplyRouter) Request(
    ctx context.Context,
    js nats.JetStreamContext,
    subject string,
    data []byte,
    headers nats.Header,
    serviceName string,
) (*nats.Msg, error) {
    correlationID := uuid.New().String()
    replySubject := fmt.Sprintf("%s._reply.%s", serviceName, correlationID)

    ch := make(chan *nats.Msg, 1)
    r.mu.Lock()
    r.pending[correlationID] = ch
    r.mu.Unlock()
    defer func() {
        r.mu.Lock()
        delete(r.pending, correlationID)
        r.mu.Unlock()
    }()

    if headers == nil { headers = nats.Header{} }
    headers.Set("Reply-Subject", replySubject)
    InjectTraceHeaders(ctx, headers)
    if tenantID, ok := tenant.IDFrom(ctx); ok {
        headers.Set("Tenant-ID", tenantID.String())
    }

    msg := &nats.Msg{Subject: subject, Data: data, Header: headers}
    if _, err := js.PublishMsg(msg); err != nil {
        return nil, fmt.Errorf("publishing request to %s: %w", subject, err)
    }

    select {
    case reply := <-ch:
        return reply, nil
    case <-ctx.Done():
        return nil, fmt.Errorf("request to %s timed out: %w", subject, ctx.Err())
    }
}
```

### Request Responder — Handling Incoming Requests

The responder subscribes to request subjects via queue group and publishes
the response to the `Reply-Subject` header value via JetStream.

```go
// HandleRequest registers a JetStream queue-group subscriber that processes
// requests and publishes responses to the Reply-Subject header via JetStream.
func HandleRequest(
    js nats.JetStreamContext,
    subject, service, handlerName, durable string,
    handler func(ctx context.Context, data []byte) ([]byte, error),
    logger *zap.Logger,
) (*nats.Subscription, error) {
    queueGroup := fmt.Sprintf("%s-%s", service, handlerName)
    return SubscribeWithQueueGroup(js, subject, queueGroup, durable, func(msg *nats.Msg) {
        ctx := extractTraceContext(context.Background(), msg.Header)

        resp, err := handler(ctx, msg.Data)

        replySubject := msg.Header.Get("Reply-Subject")
        if replySubject == "" {
            logger.Warn("request missing Reply-Subject header", zap.String("subject", subject))
            msg.Ack()
            return
        }

        replyMsg := &nats.Msg{
            Subject: replySubject,
            Header:  nats.Header{},
        }

        if err != nil {
            replyMsg.Data = []byte(`{}`)
            replyMsg.Header.Set("X-Error-Code", "INTERNAL_ERROR")
            replyMsg.Header.Set("X-Error-Message", err.Error())
        } else {
            replyMsg.Data = resp
        }

        if _, pubErr := js.PublishMsg(replyMsg); pubErr != nil {
            logger.Error("failed to publish reply", zap.String("reply_subject", replySubject), zap.Error(pubErr))
        }
        msg.Ack()
    })
}
```

### Request-Reply Subject Conventions

```
# Request subjects — target service's stream picks these up
tenant.{tenant_id}.{target_service}.{entity}.request.{operation}
  tenant.abc123.user-service.users.request.get_by_id
  tenant.abc123.order-service.orders.request.list_by_status
  tenant.abc123.auth-service.permissions.request.check_access

# Reply subjects — requester's stream picks these up
{requester_service}._reply.{correlation_id}
  api-gateway._reply.550e8400-e29b-41d4-a716-446655440000

# Wildcard responder subscribes to all requests for a service
tenant.*.order-service.*.request.>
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
All inter-service communication MUST use JetStream pub/sub or request-reply.

```go
type KVStore struct { kv nats.KeyValue }

func NewKVStore(js nats.JetStreamContext, bucket string) (*KVStore, error) {
    kv, err := js.CreateKeyValue(&nats.KeyValueConfig{
        Bucket: bucket, TTL: 24 * time.Hour, Storage: nats.FileStorage,
    })
    if err != nil { return nil, fmt.Errorf("creating KV bucket %s: %w", bucket, err) }
    return &KVStore{kv: kv}, nil
}

func (s *KVStore) Put(tenantID, key string, value []byte) error {
    _, err := s.kv.Put(fmt.Sprintf("%s.%s", tenantID, key), value)
    return err
}

func (s *KVStore) Get(tenantID, key string) ([]byte, error) {
    entry, err := s.kv.Get(fmt.Sprintf("%s.%s", tenantID, key))
    if err != nil { return nil, err }
    return entry.Value(), nil
}
```

## Dead Letter Queue Pattern

Messages that exceed max delivery attempts are republished to a dead letter
subject with failure context for debugging and reprocessing.

```go
// DLQPublisher republishes failed messages to a dead letter stream.
type DLQPublisher struct {
    js     nats.JetStreamContext
    logger *zap.Logger
}

// PublishToDLQ sends a failed message to the DLQ with full failure context.
func (d *DLQPublisher) PublishToDLQ(msg *nats.Msg, reason error, deliveryCount uint64) error {
    dlqSubject := fmt.Sprintf("_system.dlq.%s", msg.Subject)
    dlqMsg := &nats.Msg{
        Subject: dlqSubject,
        Data:    msg.Data,
        Header:  nats.Header{},
    }
    dlqMsg.Header.Set("X-Original-Subject", msg.Subject)
    dlqMsg.Header.Set("X-Failure-Reason", reason.Error())
    dlqMsg.Header.Set("X-Delivery-Count", fmt.Sprintf("%d", deliveryCount))
    dlqMsg.Header.Set("X-DLQ-Timestamp", time.Now().UTC().Format(time.RFC3339))

    // Copy original headers for traceability
    for k, v := range msg.Header {
        if !strings.HasPrefix(k, "X-") {
            dlqMsg.Header[k] = v
        }
    }

    if _, err := d.js.PublishMsg(dlqMsg); err != nil {
        return fmt.Errorf("publishing to DLQ %s: %w", dlqSubject, err)
    }
    d.logger.Warn("message sent to DLQ",
        zap.String("original_subject", msg.Subject),
        zap.String("reason", reason.Error()),
        zap.Uint64("delivery_count", deliveryCount),
    )
    return nil
}
```

## Event Envelope Format

All NATS messages (both pub/sub events and request-reply payloads) use a
consistent envelope format based on CloudEvents 1.0.

```go
// EventEnvelope is the standard wrapper for all NATS messages.
type EventEnvelope struct {
    SpecVersion     string          `json:"specversion"`     // "1.0"
    ID              string          `json:"id"`              // UUID v7
    Source          string          `json:"source"`          // "/<service-name>"
    Type            string          `json:"type"`            // "com.<org>.<domain>.<action>"
    Subject         string          `json:"subject"`         // aggregate ID
    Time            time.Time       `json:"time"`            // RFC 3339
    DataContentType string          `json:"datacontenttype"` // "application/json"
    TenantID        string          `json:"tenantid"`        // tenant UUID
    TraceID         string          `json:"traceid"`         // OpenTelemetry trace
    Data            json.RawMessage `json:"data"`            // typed payload
}
```

## Service Startup Initialization

Every service follows this initialization sequence on startup:

```go
func InitNATS(ctx context.Context, nc *nats.Conn, serviceName string, logger *zap.Logger) (nats.JetStreamContext, *ReplyRouter, error) {
    js, err := nc.JetStream()
    if err != nil {
        return nil, nil, fmt.Errorf("creating JetStream context: %w", err)
    }

    // 1. Ensure this service's stream exists (idempotent)
    if err := EnsureStream(js, serviceName); err != nil {
        return nil, nil, fmt.Errorf("ensuring stream for %s: %w", serviceName, err)
    }

    // 2. Ensure DLQ stream exists (idempotent)
    if err := EnsureDLQStream(js); err != nil {
        return nil, nil, fmt.Errorf("ensuring DLQ stream: %w", err)
    }

    // 3. Create reply router for request-reply pattern
    router, err := NewReplyRouter(js, serviceName)
    if err != nil {
        return nil, nil, fmt.Errorf("creating reply router for %s: %w", serviceName, err)
    }

    logger.Info("NATS initialized",
        zap.String("service", serviceName),
        zap.String("stream", strings.ToUpper(strings.ReplaceAll(serviceName, "-", "_"))),
    )
    return js, router, nil
}
```

## Common Mistakes

1. **Using core NATS APIs (`nc.Publish`, `nc.Subscribe`, `nc.Request`).** This is the #1 mistake.
   ALL communication MUST go through JetStream APIs. Core NATS provides no persistence,
   no replay, no acknowledgments. It is FORBIDDEN in this architecture.

2. **Subscribing without a queue group.** Every `QueueSubscribe` call MUST include a queue
   group name (`{service}-{handler-name}`). Without it, every service replica receives
   every message, causing duplicate processing.

3. **Using core NATS request-reply (`nc.Request`, `nc.RequestWithContext`).** Use the
   JetStream ReplyRouter pattern instead. Core NATS request-reply has no persistence
   and no retry on failure.

4. **Omitting tenant ID from subjects.** Cross-tenant data leakage risk. Every subject
   must follow `tenant.{tenant_id}.{service}.{entity}.{action}`.

5. **Ignoring publish acknowledgments.** Cannot detect failed persistence. Always check
   the error from `js.PublishMsg`.

6. **Not propagating trace context.** Breaks distributed tracing. Always call
   `InjectTraceHeaders` before publishing and `extractTraceContext` in handlers.

7. **Closing connection before draining.** Call `sub.Drain()` before `nc.Close()`.

8. **Not calling EnsureStream on startup.** Every service must auto-create its stream
   on startup. Without it, the first publish or subscribe will fail.

9. **Using HTTP or gRPC for inter-service calls.** ALL inter-service communication
   must use NATS JetStream. HTTP is only for the API Gateway's external endpoints.
