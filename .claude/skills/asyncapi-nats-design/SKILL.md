---
name: asyncapi-nats-design
description: >
  AsyncAPI 2.6 specification and NATS hybrid NATS (core request-reply + JetStream events) messaging patterns for
  multi-tenant microservice platforms. Covers per-service stream definitions
  with auto-creation, subject hierarchy design with tenant scoping
  (tenant.{tenant_id}.{service}.{entity}.{action}), JetStream reply-topic
  request-reply pattern, mandatory queue-group consumers, CloudEvents
  envelope format, event naming conventions, dead letter subject handling,
  and idempotency strategies. JetStream is the SOLE inter-service transport
  — `nc.Publish()` is FORBIDDEN — use `nc.Request()` for RPC or `js.PublishMsg()` for events. Targets Go 1.26+ microservices on AWS
  EKS with NATS cluster deployed via Helm. Keywords: AsyncAPI, NATS,
  JetStream, event-driven, CloudEvents, pub/sub, queue group, durable
  consumer, dead letter, multi-tenant, microservices, reply topic,
  request-reply.
---

## NON-NEGOTIABLE: JetStream-Only Communication

This is the PRIMARY inter-service contract format. ALL service-to-service
communication uses NATS JetStream exclusively. **Core NATS APIs
(`nc.Publish`, `nc.Subscribe() without queue group is FORBIDDEN — use nc.QueueSubscribe() for request handlers or js.QueueSubscribe() for event subscribers (use `nc.Request()` for RPC instead).** Only
JetStream APIs are allowed. HTTP is ONLY for the API Gateway's
external-facing endpoints. AsyncAPI 2.6 is the authoritative contract
specification for all inter-service communication -- both pub/sub events
and JetStream reply-topic request-reply.

## When to Activate

Activate when designing event-driven communication between services,
defining NATS subjects and streams, writing AsyncAPI specs, implementing
publisher/subscriber patterns, or designing JetStream reply-topic
request-reply flows.

Used by: api-designer, infrastructure-architect, sdk-designer.

## Subject Hierarchy Design

### Naming Convention

```
# Events (domain events, notifications, audit)
tenant.{tenant_id}.{service}.{entity}.{action}

# Requests (synchronous-style queries via JetStream)
tenant.{tenant_id}.{target_service}.{entity}.request.{operation}

# Replies (routed back to requester via JetStream)
{requester_service}._reply.{correlation_id}
```

| Segment | Rule | Example |
|---------|------|---------|
| tenant | Literal prefix | `tenant` |
| {tenant_id} | UUID, enables per-tenant filtering | `a1b2c3d4-...` |
| {service} | Service name, kebab-case | `order-service`, `user-service` |
| {entity} | Entity/resource, plural noun | `orders`, `users`, `patients` |
| {action} | Past tense for events, operation name for requests | `created`, `get_by_id` |

### Subject Catalog Template

Define subjects per service. Examples:

**Order Service:**
```
# Events
tenant.{id}.order-service.orders.created
tenant.{id}.order-service.orders.updated
tenant.{id}.order-service.orders.status_changed
tenant.{id}.order-service.orders.cancelled

# Request endpoints (served by order-service)
tenant.{id}.order-service.orders.request.get_by_id
tenant.{id}.order-service.orders.request.list_by_status
```

**User Service:**
```
# Events
tenant.{id}.user-service.users.created
tenant.{id}.user-service.users.updated
tenant.{id}.user-service.users.deactivated

# Request endpoints (served by user-service)
tenant.{id}.user-service.users.request.get_by_id
tenant.{id}.user-service.users.request.get_by_email
```

**Notification Service:**
```
# Events
tenant.{id}.notification-service.notifications.requested
tenant.{id}.notification-service.notifications.delivered
tenant.{id}.notification-service.notifications.failed
```

**Cross-cutting (shared):**
```
_system.dlq.{original_subject}
_system.audit.{service}.{entity}.{action}
```

Adapt the `{service}`, `{entity}`, and `{action}` segments to your bounded contexts.

## Stream Definitions — Per-Service Model

### Stream Design Rules

1. **One stream per service** (NOT per domain or bounded context).
2. Stream name = `UPPER_SNAKE_CASE(service-name)` (e.g., `ORDER_SERVICE`).
3. Subjects include both event/request subjects AND reply subjects:
   `["tenant.*.{service}.>", ""]`.
4. Retention = `WorkQueuePolicy` for task-style processing.
5. Replicas = 3 in production (one per AZ), 1 in dev/test.
6. **Auto-creation on startup** — each service ensures its stream exists
   via an idempotent `EnsureStream` call at boot time.

### Stream Configuration

```yaml
# Per-service stream — auto-created by order-service on startup
name: ORDER_SERVICE
subjects:
  - "tenant.*.order-service.>"
  - "order-service._reply.>"
retention: workqueue
max_age: 168h        # 7 days
storage: file
num_replicas: 3      # 1 in dev
discard: old
duplicate_window: 120s
```

```yaml
# Per-service stream — auto-created by user-service on startup
name: USER_SERVICE
subjects:
  - "tenant.*.user-service.>"
  - "user-service._reply.>"
retention: workqueue
max_age: 168h
storage: file
num_replicas: 3
discard: old
duplicate_window: 120s
```

```yaml
# Per-service stream — auto-created by notification-service on startup
name: NOTIFICATION_SERVICE
subjects:
  - "tenant.*.notification-service.>"
  - "notification-service._reply.>"
retention: workqueue
max_age: 168h
storage: file
num_replicas: 3
discard: old
duplicate_window: 120s
```

```yaml
# Shared DLQ stream — created by any service (idempotent)
name: DLQ
subjects:
  - "_system.dlq.>"
retention: limits
max_age: 2160h       # 90 days
storage: file
num_replicas: 3
```

### Auto-Stream Creation (Go)

Every service calls this on startup:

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
            fmt.Sprintf("tenant.*.%s.>", serviceName),
            ,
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

## Consumer Patterns — Queue Groups MANDATORY

ALL consumers MUST use queue groups for load balancing. There is no valid
use case for subscribing without a queue group.

Queue group naming: `{service}-{handler-name}`.

### Queue Group Consumer (Primary Pattern)

Used for ALL event processing. Every subscriber is a queue group subscriber.

```go
// GOOD: Queue group ensures only one replica processes each message
sub, err := js.QueueSubscribe(
    "tenant.*.order-service.orders.created",
    "notification-service-order-watcher",  // queue group = {service}-{handler}
    handler,
    nats.Durable("notification-service-order-created"),
    nats.ManualAck(),
    nats.AckWait(30*time.Second),
    nats.MaxDeliver(5),
    nats.MaxAckPending(500),
)
```

### Consumer YAML Definition

```yaml
# nats/consumers/notification-order-watcher.yaml
stream: ORDER_SERVICE
durable_name: notification-service-order-watcher
filter_subject: "tenant.*.order-service.orders.status_changed"
ack_policy: explicit
ack_wait: 30s
max_deliver: 5
max_ack_pending: 1000
deliver_policy: last_per_subject
# Queue group is set in code via js.QueueSubscribe, not in YAML
```

### Pull Consumer (Batch Processing)

Used for analytics and reporting that process events in batches.
Still uses queue group semantics via durable name.

```go
sub, err := js.PullSubscribe(
    "tenant.*.order-service.orders.>",
    "analytics-batch-processor",
    nats.MaxAckPending(2000),
)

// Fetch batch of 100 messages with 5s timeout
msgs, err := sub.Fetch(100, nats.MaxWait(5*time.Second))
```

## JetStream Reply-Topic Request-Reply

This pattern replaces core NATS request-reply. The requester publishes to
a request subject with a `msg.Reply (core NATS auto-set)` header. The responder processes
the request and publishes the response to the reply subject via JetStream.
The requester maintains a single JetStream subscription on
`` with an in-memory correlation map.

### Request Flow

```
1. api-gateway publishes to:
     tenant.abc123.user-service.users.request.get_by_id
   with header: msg.Reply (core NATS auto-set): api-gateway._reply.{correlation-id}

2. user-service (queue group: user-service-get-user) receives request

3. user-service publishes response to:
     api-gateway._reply.{correlation-id}

4. api-gateway's core NATS request-reply routes reply to waiting goroutine
   via in-memory correlation map
```

### AsyncAPI Spec for Reply-Topic Pattern

```yaml
asyncapi: "2.6.0"
info:
  title: User Service Request-Reply API
  version: "1.0.0"
  description: JetStream reply-topic request-reply channels for User Service.

channels:
  tenant.{tenantId}.user-service.users.request.get_by_id:
    parameters:
      tenantId:
        schema:
          type: string
          format: uuid
    publish:
      operationId: requestGetUserById
      summary: Request a user by ID. Requester sets msg.Reply (core NATS auto-set) header.
      message:
        $ref: "#/components/messages/GetUserByIdRequest"
    subscribe:
      operationId: handleGetUserById
      summary: User service handles get-by-id requests.
      bindings:
        nats:
          queue: user-service-get-user
      message:
        $ref: "#/components/messages/GetUserByIdRequest"

  # Reply channel — lives on the REQUESTER's stream
  "{requesterService}._reply.{correlationId}":
    parameters:
      requesterService:
        schema:
          type: string
      correlationId:
        schema:
          type: string
          format: uuid
    subscribe:
      operationId: onGetUserByIdReply
      summary: Requester receives the reply via its core NATS request-reply.
      message:
        $ref: "#/components/messages/GetUserByIdResponse"

components:
  messages:
    GetUserByIdRequest:
      name: GetUserByIdRequest
      contentType: application/x-msgpack
      headers:
        type: object
        required: [msg.Reply (core NATS auto-set)]
        properties:
          msg.Reply (core NATS auto-set):
            type: string
            description: >
              JetStream subject for the reply. Format:
              {requester-service}._reply.{correlation-id}
          Tenant-ID:
            type: string
            format: uuid
          Nats-Msg-Id:
            type: string
            format: uuid
      payload:
        $ref: "#/components/schemas/GetUserByIdPayload"

    GetUserByIdResponse:
      name: GetUserByIdResponse
      contentType: application/x-msgpack
      headers:
        type: object
        properties:
          X-Error-Code:
            type: string
            description: Present only on error responses.
          X-Error-Message:
            type: string
      payload:
        $ref: "#/components/schemas/UserPayload"

  schemas:
    GetUserByIdPayload:
      type: object
      required: [user_id]
      properties:
        user_id:
          type: string
          format: uuid

    UserPayload:
      type: object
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
        tenantid:
          type: string
          format: uuid
        data:
          type: object
          properties:
            user_id:
              type: string
              format: uuid
            email:
              type: string
              format: email
            display_name:
              type: string
```

## CloudEvents Envelope

All domain events use CloudEvents 1.0 format as the message envelope.
**All CloudEvents are serialized as MsgPack (NOT JSON) for inter-service communication.**

```go
// pkg/events/cloudevent.go

import "github.com/vmihailenco/msgpack/v5"

type CloudEvent struct {
    SpecVersion     string              `msgpack:"specversion"`
    ID              string              `msgpack:"id"`
    Source          string              `msgpack:"source"`
    Type            string              `msgpack:"type"`
    Subject         string              `msgpack:"subject,omitempty"`
    Time            time.Time           `msgpack:"time"`
    DataContentType string              `msgpack:"datacontenttype"`
    TenantID        string              `msgpack:"tenantid"`
    TraceID         string              `msgpack:"traceid"`
    Data            msgpack.RawMessage  `msgpack:"data"`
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
| datacontenttype | `"application/x-msgpack"` | |
| tenantid | Extension: tenant UUID | `"a1b2c3d4-..."` |
| traceid | Extension: OpenTelemetry trace | `"4bf92f35-..."` |
| data | Domain event payload | `{"order_id": "..."}` |

### Event Naming Conventions

- **Type field**: `com.<org>.{domain}.{past_tense_verb}`
- **NATS subject**: `tenant.{id}.{service}.{entity}.{past_tense_verb}`
- Always past tense (something happened), never imperative (do something).
- Use snake_case for multi-word events: `status_changed`, not `statusChanged`.

## AsyncAPI Spec — Event Channel Example

```yaml
asyncapi: "2.6.0"
info:
  title: Order Service Events API
  version: "1.0.0"
  description: Domain events emitted by the Order Service.

servers:
  production:
    url: nats://nats.infrastructure:4222
    protocol: nats
    description: NATS JetStream cluster

channels:
  tenant.{tenantId}.order-service.orders.created:
    parameters:
      tenantId:
        schema:
          type: string
          format: uuid
    subscribe:
      operationId: onOrderCreated
      summary: Receive notification when an order is created.
      bindings:
        nats:
          queue: "{subscriberService}-order-created"
      message:
        $ref: "#/components/messages/OrderCreated"

  tenant.{tenantId}.order-service.orders.status_changed:
    parameters:
      tenantId:
        schema:
          type: string
          format: uuid
    subscribe:
      operationId: onOrderStatusChanged
      summary: Receive notification when an order status changes.
      bindings:
        nats:
          queue: "{subscriberService}-order-status-changed"
      message:
        $ref: "#/components/messages/OrderStatusChanged"

components:
  messages:
    OrderCreated:
      name: OrderCreated
      contentType: application/x-msgpack
      headers:
        type: object
        properties:
          Nats-Msg-Id:
            type: string
            format: uuid
      payload:
        $ref: "#/components/schemas/OrderCreatedPayload"

    OrderStatusChanged:
      name: OrderStatusChanged
      contentType: application/x-msgpack
      headers:
        type: object
        properties:
          Nats-Msg-Id:
            type: string
            format: uuid
      payload:
        $ref: "#/components/schemas/OrderStatusChangedPayload"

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

    OrderStatusChangedPayload:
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
          const: "com.example.orders.status_changed"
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
            previous_status:
              type: string
            new_status:
              type: string
```

**IMPORTANT:** Every `subscribe` operation MUST include `bindings.nats.queue`
to enforce queue group load balancing. Specs without queue bindings will
fail guardrail validation.

## Dead Letter Handling

Messages that exceed `max_deliver` are republished to the DLQ stream.

```go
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
    data, err := msgpack.Marshal(event)
    if err != nil {
        return fmt.Errorf("marshal event: %w", err)
    }

    subject := fmt.Sprintf("tenant.%s.%s.%s.%s",
        event.TenantID,
        p.serviceName,
        eventEntity(event.Type),
        eventVerb(event.Type),
    )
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

## Common Mistakes

1. **Using core NATS APIs (`nc.Publish`, `nc.Subscribe`, `nc.Request`).** This is the
   #1 mistake. ALL communication MUST go through JetStream APIs. Core NATS provides
   no persistence, no replay, no acknowledgments. It is FORBIDDEN.

2. **Flat subject namespace without tenant and service scoping.** Every subject must
   follow `tenant.{id}.{service}.{entity}.{action}`. Without it, consumers cannot
   filter by tenant and cross-tenant message leaks become possible.

3. **Subscribing without a queue group.** ALL subscribers MUST use queue groups.
   Without a queue group, every service replica receives every message, causing
   duplicate processing. Queue group name = `{service}-{handler-name}`.

4. **Using core NATS request-reply for inter-service queries.** Use the JetStream
   reply-topic pattern instead: publish request with `msg.Reply (core NATS auto-set)` header,
   responder publishes reply to that subject via JetStream.

5. **Defining streams per domain instead of per service.** Each service owns exactly
   one stream. Stream name = `UPPER_SNAKE_CASE(service-name)`. Subjects include
   `["tenant.*.{service}.>", ""]`.

6. **Using `auto` ack policy.** Auto-ack marks messages as delivered before
   processing completes. If the handler crashes, the message is lost.
   Always use `explicit` ack with `ManualAck()`.

7. **Setting MaxAckPending too high.** A crashed consumer with 10,000
   pending acks blocks redelivery for `ack_wait` duration. Keep
   MaxAckPending between 500-1000 for event handlers.

8. **Missing Nats-Msg-Id for deduplication.** Without the dedup header,
   retries or publisher restarts cause duplicate messages. Always set
   `Nats-Msg-Id` to the CloudEvent `id`.

9. **Using request-reply for fire-and-forget events.** Domain events are
   one-way notifications. Use JetStream publish, not request-reply.
   Request-reply (via JetStream reply topics) is for synchronous-style
   service-to-service queries only.

10. **No dead letter strategy.** Messages that fail `max_deliver` times
    vanish silently. Always implement DLQ republishing with failure context
    headers for debugging and reprocessing.

11. **Not calling EnsureStream on service startup.** Every service must
    auto-create its stream on startup. Without it, the first publish or
    subscribe will fail.

12. **Missing queue binding in AsyncAPI specs.** Every `subscribe` operation
    in AsyncAPI must include `bindings.nats.queue` to document the required
    queue group. Specs without this fail guardrail validation.
