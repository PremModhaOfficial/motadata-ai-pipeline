---
name: nats-patterns
description: >
  NATS JetStream code patterns for Go microservices. Covers publish with
  retry, subscribe with queue groups, request-reply, KV store operations,
  tenant-scoped subject naming (tenant.<tenant_id>.<service>.<action>),
  trace context propagation via message headers, connection options
  (reconnect, error handler), and stream/consumer creation patterns.
  Keywords: NATS, JetStream, publish, subscribe, request-reply, KV,
  tenant, stream, consumer, subject, queue group, reconnect.
---

# NATS Patterns

Standardizes NATS JetStream usage across all microservices for consistent
tenant isolation, error handling, and observability.

## When to Activate
- When implementing async messaging between services
- When designing NATS subject hierarchies or stream/consumer topology
- When implementing request-reply or KV store patterns
- Used by: api-designer, infrastructure-architect, sdk-designer

## Tenant-Scoped Subject Naming

```
tenant.<tenant_id>.<service>.<action>
  tenant.abc123.order.created
  tenant.*.order.>              # Wildcard: all tenants, all order actions
```
Tenant ID is always the second segment. Use `>` for multi-level, `*` for single level.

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

## Stream and Consumer Creation

```go
func EnsureStream(js nats.JetStreamContext, name string, subjects []string) error {
    _, err := js.AddStream(&nats.StreamConfig{
        Name: name, Subjects: subjects, Retention: nats.WorkQueuePolicy,
        Storage: nats.FileStorage, Replicas: 3, MaxAge: 7 * 24 * time.Hour,
        Discard: nats.DiscardOld, Duplicates: 2 * time.Minute,
    })
    return err
}

func EnsureConsumer(js nats.JetStreamContext, stream, durable, filter string) error {
    _, err := js.AddConsumer(stream, &nats.ConsumerConfig{
        Durable: durable, FilterSubject: filter,
        AckPolicy: nats.AckExplicitPolicy, AckWait: 30 * time.Second,
        MaxDeliver: 5, DeliverPolicy: nats.DeliverAllPolicy,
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

## Subscribe with Queue Group

```go
func Subscribe(js nats.JetStreamContext, subject, queue, durable string,
    handler func(ctx context.Context, msg *nats.Msg) error, logger *zap.Logger,
) (*nats.Subscription, error) {
    return js.QueueSubscribe(subject, queue, func(msg *nats.Msg) {
        ctx := extractTraceContext(context.Background(), msg.Header)
        if err := handler(ctx, msg); err != nil {
            logger.Error("message handling failed", zap.String("subject", subject), zap.Error(err))
            _ = msg.Nak()
            return
        }
        _ = msg.Ack()
    }, nats.Durable(durable), nats.ManualAck())
}
```

## Request-Reply (Replaces gRPC/HTTP for Inter-Service Queries)

NATS request-reply is the standard pattern for synchronous-style
service-to-service queries. It replaces gRPC and HTTP for all inter-service
calls. HTTP is only for the API Gateway's external-facing endpoints.

### Basic Request-Reply

```go
func Request(ctx context.Context, nc *nats.Conn, subject string, data []byte) ([]byte, error) {
    msg, err := nc.RequestWithContext(ctx, subject, data)
    if err != nil { return nil, fmt.Errorf("request to %s: %w", subject, err) }
    return msg.Data, nil
}
```

### Service-to-Service Query with Timeout and Error Handling

```go
// RequestWithEnvelope performs a typed request-reply with the standard
// CloudEvents envelope for both request and response payloads.
func (c *Client) RequestWithEnvelope(ctx context.Context, subject string, req any) ([]byte, error) {
    data, err := json.Marshal(req)
    if err != nil {
        return nil, fmt.Errorf("marshaling request: %w", err)
    }

    msg := &nats.Msg{
        Subject: subject,
        Data:    data,
        Header:  nats.Header{},
    }
    InjectTraceHeaders(ctx, msg.Header)
    if tenantID, ok := tenant.IDFrom(ctx); ok {
        msg.Header.Set("Tenant-ID", tenantID.String())
    }

    // Use JetStream-aware request with configurable timeout
    timeout := 5 * time.Second
    reqCtx, cancel := context.WithTimeout(ctx, timeout)
    defer cancel()

    reply, err := c.conn.RequestMsgWithContext(reqCtx, msg)
    if err != nil {
        if errors.Is(err, nats.ErrTimeout) || errors.Is(err, context.DeadlineExceeded) {
            return nil, fmt.Errorf("request to %s timed out after %v: %w", subject, timeout, err)
        }
        return nil, fmt.Errorf("request to %s: %w", subject, err)
    }

    // Check for error responses in reply headers
    if errCode := reply.Header.Get("X-Error-Code"); errCode != "" {
        return nil, fmt.Errorf("service error on %s: %s: %s", subject, errCode, reply.Header.Get("X-Error-Message"))
    }

    return reply.Data, nil
}
```

### NATS-Based RPC Responder

```go
// HandleRequest registers a request-reply handler for a service endpoint.
// This replaces gRPC service handlers for inter-service communication.
func HandleRequest(nc *nats.Conn, subject string, handler func(ctx context.Context, data []byte) ([]byte, error), logger *zap.Logger) (*nats.Subscription, error) {
    return nc.Subscribe(subject, func(msg *nats.Msg) {
        ctx := extractTraceContext(context.Background(), msg.Header)

        resp, err := handler(ctx, msg.Data)
        if err != nil {
            replyMsg := &nats.Msg{
                Subject: msg.Reply,
                Data:    []byte(`{}`),
                Header:  nats.Header{},
            }
            replyMsg.Header.Set("X-Error-Code", "INTERNAL_ERROR")
            replyMsg.Header.Set("X-Error-Message", err.Error())
            if pubErr := msg.RespondMsg(replyMsg); pubErr != nil {
                logger.Error("failed to send error reply", zap.Error(pubErr))
            }
            return
        }

        if pubErr := msg.Respond(resp); pubErr != nil {
            logger.Error("failed to send reply", zap.Error(pubErr))
        }
    })
}
```

### Request-Reply Subject Conventions

```
# Query subjects use .query. segment to distinguish from events
tenant.{tenant_id}.<domain>.query.<operation>
  tenant.abc123.user.query.get_by_id
  tenant.abc123.order.query.list_by_status
  tenant.abc123.permission.query.check_access

# Wildcard responder subscribes to all queries for a domain
tenant.*.user.query.>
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

## KV Store Operations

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

## Common Mistakes

1. **Omitting tenant ID from subjects** -- Cross-tenant data leakage risk.
2. **Push subscribe without queue groups** -- Causes duplicate delivery across instances.
3. **Ignoring publish acknowledgments** -- Cannot detect failed persistence.
4. **Not propagating trace context** -- Breaks distributed tracing.
5. **Closing connection before draining** -- Call `sub.Drain()` before `nc.Close()`.
6. **Using HTTP or gRPC for inter-service calls** -- ALL inter-service communication must use NATS JetStream (pub/sub for events, request-reply for queries). HTTP is only for the API Gateway's external endpoints.
7. **Not handling request-reply timeouts** -- NATS request-reply can time out. Always use context deadlines and handle `nats.ErrTimeout` with circuit breaker patterns.
