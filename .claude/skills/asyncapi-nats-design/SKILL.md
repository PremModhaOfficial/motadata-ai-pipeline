---
name: asyncapi-nats-design
description: >
  AsyncAPI 2.6 specification and NATS JetStream messaging patterns for
  multi-tenant microservice platforms. Covers subject hierarchy design
  with tenant scoping (tenant.{id}.<domain>.<event_type>), JetStream
  stream definitions (retention policies, replica count, max age),
  consumer patterns (queue groups, durable consumers, MaxAckPending,
  ack wait), CloudEvents envelope format for all domain events, event
  naming conventions, dead letter subject handling, and idempotency
  strategies. Targets Go 1.22+ microservices on AWS EKS with NATS
  cluster deployed via Helm. Keywords: AsyncAPI, NATS, JetStream,
  event-driven, CloudEvents, pub/sub, queue group, durable consumer,
  dead letter, multi-tenant, microservices.
---

## NON-NEGOTIABLE: Primary Inter-Service Contract Format

This is the PRIMARY inter-service contract format. ALL service-to-service
communication uses NATS JetStream exclusively. No HTTP or gRPC between
services. HTTP is ONLY for the API Gateway's external-facing endpoints.
AsyncAPI 2.6 is the authoritative contract specification for all inter-service
communication -- both pub/sub events and request-reply queries.

## When to Activate

Activate when designing event-driven communication between services,
defining NATS subjects and streams, writing AsyncAPI specs, implementing
publisher/subscriber patterns, or replacing synchronous inter-service
calls with NATS request-reply.

Used by: api-designer, infrastructure-architect, sdk-designer.

## Subject Hierarchy Design

### Naming Convention

```
tenant.{tenant_id}.{domain}.{event_type}
```

| Segment | Rule | Example |
|---------|------|---------|
| tenant | Literal prefix | `tenant` |
| {tenant_id} | UUID, enables per-tenant filtering | `a1b2c3d4-...` |
| {domain} | Bounded context, plural noun | `orders`, `products`, `patients` |
| {event_type} | Past tense verb describing what happened | `created`, `status_changed` |

### Subject Catalog Template

Define subjects per bounded context. Examples across domains:

**E-commerce:**
```
tenant.{id}.orders.created
tenant.{id}.orders.updated
tenant.{id}.orders.status_changed
tenant.{id}.orders.cancelled
tenant.{id}.orders.refunded

tenant.{id}.products.created
tenant.{id}.products.updated
tenant.{id}.products.discontinued

tenant.{id}.inventory.adjusted
tenant.{id}.inventory.reserved
tenant.{id}.inventory.released

tenant.{id}.payments.processed
tenant.{id}.payments.failed
tenant.{id}.payments.refunded
```

**Healthcare:**
```
tenant.{id}.appointments.scheduled
tenant.{id}.appointments.cancelled
tenant.{id}.appointments.completed

tenant.{id}.patients.registered
tenant.{id}.patients.updated
```

**Cross-cutting (all domains):**
```
tenant.{id}.notifications.requested
tenant.{id}.notifications.delivered
tenant.{id}.notifications.failed

_system.dlq.{original_subject}
_system.audit.{domain}.{event_type}
```

Adapt the `{domain}` and `{event_type}` segments to your bounded contexts.

## Stream Definitions

### Stream Design Rules

1. One stream per bounded context (domain).
2. Stream name is UPPER_SNAKE_CASE of the domain.
3. Retention is `limits` for event sourcing subjects, `workqueue` for
   task-style subjects.
4. Replicas = 3 in production (one per AZ), 1 in dev/test.
5. Max age aligns with data retention policy (default 30 days).

### Stream Configuration

```yaml
# nats/streams/<domain>.yaml
# Example: Orders stream for an e-commerce platform
name: ORDERS
subjects:
  - "tenant.*.orders.>"
retention: limits
max_msgs_per_subject: 100000
max_age: 720h        # 30 days
max_bytes: 10737418240  # 10 GB
storage: file
num_replicas: 3
discard: old
duplicate_window: 120s  # dedup window for idempotent publish
```

```yaml
# nats/streams/notifications.yaml
name: NOTIFICATIONS
subjects:
  - "tenant.*.notifications.>"
retention: workqueue
max_age: 168h        # 7 days
storage: file
num_replicas: 3
discard: old
```

```yaml
# nats/streams/dlq.yaml
name: DLQ
subjects:
  - "_system.dlq.>"
retention: limits
max_age: 2160h       # 90 days
storage: file
num_replicas: 3
```

## Consumer Patterns

### Durable Push Consumer (Primary Pattern)

Used for service-to-service event processing.

```yaml
# nats/consumers/<consumer-name>.yaml
# Example: notification service consuming order events
stream: ORDERS
durable_name: notification-order-watcher
deliver_subject: _inbox.notification.order-events
filter_subject: "tenant.*.orders.status_changed"
ack_policy: explicit
ack_wait: 30s
max_deliver: 5
max_ack_pending: 1000
deliver_policy: last_per_subject
```

### Queue Group Consumer (Scaling Pattern)

Used when multiple replicas of a service must load-balance messages.

```go
// GOOD: Queue group ensures only one replica processes each message
sub, err := js.QueueSubscribe(
    "tenant.*.orders.created",
    "notification-workers",
    handler,
    nats.Durable("notification-order-created"),
    nats.ManualAck(),
    nats.AckWait(30*time.Second),
    nats.MaxDeliver(5),
    nats.MaxAckPending(500),
)
```

### Pull Consumer (Batch Processing)

Used for analytics and reporting that process events in batches.

```go
// GOOD: Pull consumer for batch analytics processing
sub, err := js.PullSubscribe(
    "tenant.*.orders.>",
    "analytics-batch",
    nats.MaxAckPending(2000),
)

// Fetch batch of 100 messages with 5s timeout
msgs, err := sub.Fetch(100, nats.MaxWait(5*time.Second))
```

## CloudEvents Envelope

All domain events use CloudEvents 1.0 format as the message envelope.

```go
// pkg/events/cloudevent.go

type CloudEvent struct {
    SpecVersion     string          `json:"specversion"`
    ID              string          `json:"id"`
    Source          string          `json:"source"`
    Type            string          `json:"type"`
    Subject         string          `json:"subject,omitempty"`
    Time            time.Time       `json:"time"`
    DataContentType string          `json:"datacontenttype"`
    TenantID        string          `json:"tenantid"`
    TraceID         string          `json:"traceid"`
    Data            json.RawMessage `json:"data"`
}
```

### Field Mapping

| Field | Value | Example |
|-------|-------|---------|
| specversion | `"1.0"` | `"1.0"` |
| id | UUID v7 (time-ordered) | `"0190a5e4-..."` |
| source | Service URI | `"/order-service"` |
| type | `com.<org>.{domain}.{event}` | `"com.example.orders.created"` |
| subject | Aggregate ID | `"order-0190a5e4-..."` |
| time | RFC 3339 timestamp | `"2026-03-09T10:30:00Z"` |
| datacontenttype | `"application/json"` | |
| tenantid | Extension: tenant UUID | `"a1b2c3d4-..."` |
| traceid | Extension: OpenTelemetry trace | `"4bf92f35-..."` |
| data | Domain event payload | `{"order_id": "..."}` |

### Event Naming Conventions

- **Type field**: `com.<org>.{domain}.{past_tense_verb}`
- **NATS subject**: `tenant.{id}.{domain}.{past_tense_verb}`
- Always past tense (something happened), never imperative (do something).
- Use snake_case for multi-word events: `status_changed`, not `statusChanged`.

## Dead Letter Handling

Messages that exceed `max_deliver` are republished to the DLQ stream.

```go
// GOOD: Dead letter publisher with full context
func (h *EventHandler) handleWithDLQ(msg *nats.Msg) {
    err := h.process(msg)
    if err == nil {
        if ackErr := msg.Ack(); ackErr != nil {
            h.logger.Error("failed to ack message", "error", ackErr)
        }
        return
    }

    metadata, _ := msg.Metadata()
    if metadata.NumDelivered >= uint64(h.maxDeliveries) {
        dlqSubject := fmt.Sprintf("_system.dlq.%s", msg.Subject)
        dlqHeaders := nats.Header{}
        dlqHeaders.Set("X-Original-Subject", msg.Subject)
        dlqHeaders.Set("X-Failure-Reason", err.Error())
        dlqHeaders.Set("X-Delivery-Count", fmt.Sprintf("%d", metadata.NumDelivered))

        dlqMsg := &nats.Msg{
            Subject: dlqSubject,
            Data:    msg.Data,
            Header:  dlqHeaders,
        }
        if _, pubErr := h.js.PublishMsg(dlqMsg); pubErr != nil {
            h.logger.Error("failed to publish to DLQ", "error", pubErr)
        }
        if termErr := msg.Term(); termErr != nil {
            h.logger.Error("failed to term message", "error", termErr)
        }
        return
    }

    if nakErr := msg.Nak(); nakErr != nil {
        h.logger.Error("failed to nak message", "error", nakErr)
    }
}
```

### BAD: Silently Dropping Failed Messages

```go
// BAD: No DLQ, no logging, silently acks failures
func handler(msg *nats.Msg) {
    _ = process(msg)
    msg.Ack()
}
```

## Idempotency Strategy

Use NATS JetStream `duplicate_window` combined with CloudEvent `id` as
the `Nats-Msg-Id` header for publish-side deduplication.

```go
// GOOD: Idempotent publish using CloudEvent ID
func (p *Publisher) Publish(ctx context.Context, event CloudEvent) error {
    data, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("marshal event: %w", err)
    }

    subject := fmt.Sprintf("tenant.%s.%s.%s", event.TenantID, eventDomain(event.Type), eventVerb(event.Type))
    msg := &nats.Msg{
        Subject: subject,
        Data:    data,
        Header:  nats.Header{},
    }
    msg.Header.Set("Nats-Msg-Id", event.ID)

    if _, err := p.js.PublishMsg(msg, nats.MsgId(event.ID)); err != nil {
        return fmt.Errorf("publish to %s: %w", subject, err)
    }
    return nil
}
```

Consumer-side idempotency uses a processed event ID table:

```sql
CREATE TABLE IF NOT EXISTS <schema>.processed_events (
    event_id   UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Periodic cleanup of old entries
DELETE FROM <schema>.processed_events
WHERE processed_at < now() - INTERVAL '48 hours';
```

## Examples

### GOOD: AsyncAPI Channel Definition

```yaml
asyncapi: "2.6.0"
info:
  title: Order Events API
  version: "1.0.0"
  description: Domain events emitted by the Ordering bounded context.

channels:
  tenant.{tenantId}.orders.created:
    parameters:
      tenantId:
        schema:
          type: string
          format: uuid
    subscribe:
      operationId: onOrderCreated
      summary: Receive notification when an order is created.
      message:
        $ref: "#/components/messages/OrderCreated"

  tenant.{tenantId}.orders.status_changed:
    parameters:
      tenantId:
        schema:
          type: string
          format: uuid
    subscribe:
      operationId: onOrderStatusChanged
      message:
        $ref: "#/components/messages/OrderStatusChanged"

components:
  messages:
    OrderCreated:
      name: OrderCreated
      contentType: application/json
      headers:
        type: object
        properties:
          Nats-Msg-Id:
            type: string
            format: uuid
      payload:
        $ref: "#/components/schemas/OrderCreatedPayload"

  schemas:
    OrderCreatedPayload:
      type: object
      required: [specversion, id, source, type, time, tenantid, data]
      properties:
        specversion:
          type: string
          const: "1.0"
        id:
          type: string
          format: uuid
        source:
          type: string
        type:
          type: string
          const: "com.example.orders.created"
        time:
          type: string
          format: date-time
        tenantid:
          type: string
          format: uuid
        data:
          type: object
          properties:
            order_id:
              type: string
              format: uuid
            total_amount:
              type: number
            status:
              type: string
              enum: [pending, processing, shipped, delivered, cancelled]
```

### BAD: No Tenant Scoping in Subjects

```yaml
# BAD: Subject has no tenant isolation
channels:
  orders.created:
    subscribe:
      message:
        payload:
          type: object
          properties:
            orderId:
              type: string
```

## Common Mistakes

1. **Flat subject namespace without tenant scoping.** Every subject must
   include `tenant.{id}` prefix. Without it, consumers cannot filter by
   tenant and cross-tenant message leaks become possible.

2. **Using `auto` ack policy.** Auto-ack marks messages as delivered before
   processing completes. If the handler crashes, the message is lost.
   Always use `explicit` ack with `ManualAck()`.

3. **Setting MaxAckPending too high.** A crashed consumer with 10,000
   pending acks blocks redelivery for `ack_wait` duration. Keep
   MaxAckPending between 500-1000 for event handlers.

4. **Missing Nats-Msg-Id for deduplication.** Without the dedup header,
   retries or publisher restarts cause duplicate messages. Always set
   `Nats-Msg-Id` to the CloudEvent `id`.

5. **Using request-reply for fire-and-forget events.** Domain events are
   one-way notifications. Use JetStream publish, not NATS request-reply.
   Request-reply is for synchronous RPC-style service-to-service queries
   (replacing HTTP/gRPC inter-service calls).

6. **No dead letter strategy.** Messages that fail `max_deliver` times
   vanish silently. Always implement DLQ republishing with failure context
   headers for debugging and reprocessing.
