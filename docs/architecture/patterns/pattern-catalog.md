<!-- Generated: 2026-03-16T10:35:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->
<!-- RERUN — previous run (4f5f5de0) over-engineered: outbox on 4/5 svcs, Strategy for fixed scopes, unjustified CQRS, Null Object for sessions. YAGNI gate applied this run. -->

# Pattern Catalog — Platform Foundation

Patterns are **advisory**. Owning agents make binding decisions. Every pattern below passed the YAGNI gate. Deferred patterns are noted with the simpler alternative to use now.

---

## YAGNI Gate Reference

Before every pattern, three questions are asked:

- **Q1 (subscriber exists?)** — Does a subscriber already act on this pattern's output?
- **Q2 (needed at current scale?)** — Is the problem real today, not hypothetical at 10x?
- **Q3 (simpler alternative?)** — Can a switch statement, direct call, or in-process cache achieve the same?

**Verdict:** RECOMMENDED when Q1=YES and Q3=NO. DEFERRED when Q3=YES.

---

## 1. Cross-Cutting Patterns (All 6 Backend Services)

### 1.1 Hexagonal Architecture (Ports & Adapters)

**YAGNI Gate Result:**
- Q1: YES — every service has PostgreSQL + NATS adapters that must be swappable for tests
- Q2: YES — needed from day 1 for testability; integration tests require mock ports
- Q3: NO — a flat package layout does not provide adapter isolation at all

**Verdict:** RECOMMENDED

**Go package layout (all 6 backend services):**
```
internal/<service>/
  domain/        # Entities, value objects, domain errors — zero external deps
  port/          # Interfaces: Repository, EventPublisher, NATSClient
  app/           # Application services (use cases) — orchestrate ports
  adapter/
    postgres/    # Repository implementations (pgx/sqlc)
    nats/        # NATS subscriber/publisher/request-reply adapters
    smtp/        # (notification-service only)
  cmd/           # main.go — wires adapters to ports via constructor injection
```

Key rule: `domain/` and `port/` MUST NOT import `adapter/`. Dependency direction: `adapter/ -> port/ -> domain/`.

---

### 1.2 Repository Pattern

**YAGNI Gate Result:**
- Q1: YES — every service queries PostgreSQL; tenant DB routing must be encapsulated somewhere
- Q2: YES — database-per-tenant routing is live from the first API call
- Q3: NO — inline SQL in handlers spreads tenant DB routing logic everywhere

**Verdict:** RECOMMENDED

```go
// port/repository.go
type UserRepository interface {
    FindByID(ctx context.Context, id uuid.UUID) (domain.User, error)
    FindByEmail(ctx context.Context, email string) (domain.User, error)
    Create(ctx context.Context, u domain.User) (domain.User, error)
    Update(ctx context.Context, u domain.User) (domain.User, error)
    List(ctx context.Context, f UserFilter, p Pagination) ([]domain.User, int64, error)
}
```

Every PostgreSQL adapter method MUST call `TenantDBResolver.PoolFor(ctx)` to obtain the tenant-scoped connection pool. The tenant ID is extracted from `context.Context`. No `tenant_id` columns in queries — connection routing provides isolation.

---

### 1.3 Tenant Context Propagation

**YAGNI Gate Result:**
- Q1: YES — every request path requires tenant_id for DB routing and NATS subject namespacing
- Q2: YES — the 5-layer isolation strategy mandates this from the first deployment
- Q3: NO — passing tenant_id as a function parameter on every call signature is unworkable

**Verdict:** RECOMMENDED

```go
// pkg/tenant/context.go
type contextKey struct{}

func WithTenantID(ctx context.Context, tid uuid.UUID) context.Context {
    return context.WithValue(ctx, contextKey{}, tid)
}

func FromContext(ctx context.Context) (uuid.UUID, error) {
    tid, ok := ctx.Value(contextKey{}).(uuid.UUID)
    if !ok {
        return uuid.Nil, ErrMissingTenantID
    }
    return tid, nil
}
```

Middleware chain at API Gateway: JWT validation -> extract `tenant_id` claim -> call `tenant.resolve` NATS subject -> inject into `context.Context` -> propagate via NATS message headers for inter-service calls.

---

### 1.4 Structured Error Hierarchy

**YAGNI Gate Result:**
- Q1: YES — NATS reply handlers must map domain errors to structured error responses; HTTP handlers map to status codes
- Q2: YES — needed from the first endpoint
- Q3: NO — returning raw `error` strings requires string matching at every consumer

**Verdict:** RECOMMENDED

```go
// pkg/apperr/errors.go
type AppError struct {
    Code    ErrorCode
    Message string
    Err     error
}

type ErrorCode string

const (
    ErrNotFound     ErrorCode = "NOT_FOUND"
    ErrConflict     ErrorCode = "CONFLICT"
    ErrValidation   ErrorCode = "VALIDATION"
    ErrUnauthorized ErrorCode = "UNAUTHORIZED"
    ErrForbidden    ErrorCode = "FORBIDDEN"
    ErrInternal     ErrorCode = "INTERNAL"
    ErrExternal     ErrorCode = "EXTERNAL_FAILED"
)

func (e *AppError) Error() string { return fmt.Sprintf("[%s] %s", e.Code, e.Message) }
func (e *AppError) Unwrap() error { return e.Err }
```

Domain returns `AppError`. App layer wraps with `fmt.Errorf("CreateUser: %w", err)`. NATS adapter serializes `AppError.Code` into reply payload. HTTP adapter maps code to HTTP status.

---

### 1.5 Graceful Shutdown

**YAGNI Gate Result:**
- Q1: YES — Kubernetes sends SIGTERM; without handling it, in-flight requests fail and DB connections leak
- Q2: YES — needed for any Kubernetes deployment
- Q3: NO — there is no simpler way to drain in-flight NATS messages and DB connections

**Verdict:** RECOMMENDED

Shutdown sequence:
1. Stop accepting new NATS subscriptions (unsubscribe / drain)
2. Wait for in-flight handlers to complete (configurable timeout, default 30s)
3. Close PostgreSQL connection pools
4. Flush OpenTelemetry spans and metrics
5. Exit

Use `signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)` in `cmd/main.go`.

---

### 1.6 Request-Scoped Observability

**YAGNI Gate Result:**
- Q1: YES — Prometheus, Jaeger, and Loki are live; every log/trace/metric must carry `tenant_id`, `service`, `request_id`
- Q2: YES — needed from the first deployment for production debugging
- Q3: NO — manually passing logger/tracer fields on every function is error-prone

**Verdict:** RECOMMENDED

Use OpenTelemetry SDK for traces. Inject trace context into NATS message headers when publishing events. Extract and propagate on the consumer side. Every Zap log call uses the logger extracted from context so `tenant_id` is always included.

---

## 2. Outbox Pattern — YAGNI Analysis (Service-by-Service)

The outbox pattern was applied to 4/5 services in the previous run without verifying whether subscribers exist. This section applies the gate per-service.

**Pattern description:** Write domain events to an `outbox` table in the same DB transaction as the state change. A background goroutine polls the outbox and publishes to NATS. Guarantees no lost events when the process crashes between DB commit and NATS publish.

| Service | Events Published | Subscribers That Act | Q1 | Q3 Simpler Alt | Verdict |
|---|---|---|---|---|---|
| identity-service | user.created, user.deactivated, password-reset.requested, role.*, group.* | notification-svc (user.created, password-reset), access-ctrl-svc (user.deactivated, role.*, group.*) | YES | NO — lost events cause missing emails and stale permission caches | **RECOMMENDED** |
| access-control-service | role.created, role.updated, permission.changed | (audit only — no service reacts) | NO | YES — publish inline; if lost, audit gap only | **DEFERRED** |
| org-structure-service | location.*, department.*, user.assignment.changed | (audit only — access-ctrl-svc uses NATS request-reply, not events) | NO | YES — publish inline | **DEFERRED** |
| account-service | branding.updated, locale.updated | notification-svc (branding.updated — refreshes cache) | YES | Borderline: branding cache miss is tolerable (fallback to DB read) — use inline publish with idempotent consumer | **DEFERRED — use inline publish** |
| tenant-service | tenant.provisioned | ALL services (seed initial data) | YES | NO — losing tenant.provisioned means services never seed; provisioning is rare but critical | **RECOMMENDED** |
| notification-service | email.sent, email.failed | (audit only) | NO | YES — publish inline | **DEFERRED** |

**Summary:** Outbox RECOMMENDED only for identity-service and tenant-service. Others use inline NATS publish (best-effort, idempotent consumers tolerate redelivery).

**Outbox implementation (identity-service, tenant-service):**
```
Transaction:
  1. INSERT/UPDATE domain entity
  2. INSERT INTO outbox (id, subject, payload, created_at) VALUES (uuid, 'tenant.{tid}.identity.user.created', '...', now())
  COMMIT

Background goroutine (10s poll interval):
  1. SELECT * FROM outbox WHERE published_at IS NULL ORDER BY created_at LIMIT 100 FOR UPDATE SKIP LOCKED
  2. For each: nc.Publish(row.subject, row.payload)
  3. UPDATE outbox SET published_at = now() WHERE id = row.id
  Retention: DELETE FROM outbox WHERE published_at < now() - interval '7 days'
```

---

## 3. NATS-Specific Patterns

### 3.1 Subject Hierarchy (Non-Negotiable)

```
tenant.{tenant_id}.identity.user.created
tenant.{tenant_id}.identity.user.deactivated
tenant.{tenant_id}.identity.user.password-reset.requested
tenant.{tenant_id}.identity.user.role.assigned / .removed
tenant.{tenant_id}.identity.group.role.assigned / .removed
tenant.{tenant_id}.access.role.created / .updated / .deactivated
tenant.{tenant_id}.access.permission.changed
tenant.{tenant_id}.org.location.created / .updated / .deleted
tenant.{tenant_id}.org.department.created / .updated / .deleted
tenant.{tenant_id}.account.branding.updated
tenant.{tenant_id}.notification.email.sent / .failed
tenant.{tenant_id}.tenant.provisioned / .suspended
```

Subject hierarchy enables per-tenant consumer filtering (`tenant.{tid}.>`), domain wildcards, and fine-grained subscriptions.

### 3.2 Queue Groups (Load Distribution)

Every service that consumes NATS events MUST use a durable consumer with a queue group. This ensures exactly-once delivery across horizontally scaled replicas.

```go
// Queue group = service name. All replicas of notification-service share one group.
nc.QueueSubscribe("tenant.*.identity.user.created", "notification-service", handler)
```

### 3.3 Durable Consumers (Restart Resilience)

All JetStream consumers MUST be durable. Consumer name format: `{service-name}-{event-name}`. On restart, the consumer resumes from the last acknowledged message. No missed events.

### 3.4 Ack / Nak with Backoff

Consumers ACK on success. NAK on transient failures (SMTP timeout, DB unavailable). NATS redelivers after configurable backoff. Consumers MUST implement idempotency checks on event `id` field to handle redeliveries safely.

### 3.5 Event Envelope (Standard)

```go
type Event struct {
    ID        string          `json:"id"`        // UUID v4 — idempotency key
    Type      string          `json:"type"`      // e.g., "identity.user.created"
    TenantID  string          `json:"tenant_id"` // repeated for consumer convenience
    Timestamp time.Time       `json:"timestamp"`
    Source    string          `json:"source"`    // e.g., "identity-service"
    Data      json.RawMessage `json:"data"`
}
```

### 3.6 Request-Reply (Synchronous Inter-Service Calls)

NATS request-reply replaces all gRPC/HTTP inter-service calls. Every request includes tenant context in the NATS message header (`Nats-Tenant-Id`). Consumer middleware extracts and injects into `context.Context`.

```go
// Caller
reply, err := nc.RequestWithContext(ctx, "tenant."+tid+".identity.user.get", payload, 5*time.Second)

// Handler
nc.Subscribe("tenant.*.identity.user.get", func(msg *nats.Msg) {
    tid := msg.Header.Get("Nats-Tenant-Id")
    // ... process and msg.Respond(replyPayload)
})
```

Timeout: 5 seconds default. Caller returns `ErrExternal` on timeout. No fallback cache on timeout (stale data risks security decisions).

---

## 4. Service-Specific Patterns (Summary)

| Service | Recommended Patterns | Deferred Patterns | Simpler Alt Used Instead |
|---|---|---|---|
| identity-service | Hexagonal, Repository, Tenant Context, Aggregate Root (User), Outbox, Graceful Shutdown | Null Object (Session) | SessionResult is a plain struct with an `IsValid bool` field |
| access-control-service | Hexagonal, Repository, NATS KV cache, Guard Clause (seed role protection), Graceful Shutdown | Strategy (scope eval), CQRS, Outbox | `switch scope` statement; no read/write split needed yet; inline publish |
| org-structure-service | Hexagonal, Repository, Closure Table (Department), Materialized Path (Location + Dept), Guard Clause (no delete with users), Graceful Shutdown | Outbox | Inline NATS publish |
| notification-service | Hexagonal, Pipeline (resolve → bind → render → send), Circuit Breaker (SMTP), Retry + Exponential Backoff (SMTP), Worker Pool (bounded goroutines), Queue Group | Outbox | Inline publish (email.sent/failed are audit only) |
| account-service | Hexagonal, Repository, NATS KV (branding cache), Graceful Shutdown | Outbox, Read-Through Cache | Inline publish; NATS KV as cache (no separate Redis needed) |
| tenant-service | Hexagonal, Repository, Saga (provisioning steps), Outbox (tenant.provisioned is critical), Graceful Shutdown | — | — |

---

## 5. Patterns Explicitly Deferred (Not Recommended at Current Scale)

| Pattern | Why Deferred | Scale Threshold to Reconsider |
|---|---|---|
| CQRS (access-control-service) | Write and read models are identical at current scale. Permissions table < 10k rows per tenant. | Reconsider when permission resolution latency > 50ms p99 AND read:write ratio exceeds 1000:1 |
| Strategy Pattern (scope evaluation) | INV-6 declares 4 fixed scope levels as platform constants. Not extensible. A `switch scope` statement is correct. | Never — scope levels are invariants, not extension points |
| Null Object (Session) | A plain struct `SessionResult{Session, IsValid bool}` achieves the same nil-safety with zero complexity | Never — the problem is small enough to be solved by a bool field |
| Event Sourcing | No audit trail requirement in Foundation (PRD: each module owns its own audit). Querying current state from event stream adds unnecessary complexity. | Reconsider if Foundation is required to provide an immutable audit stream for compliance |
| Saga Orchestration (Orchestrator) | Only tenant-service has a multi-step workflow (provisioning). Choreography via NATS events is sufficient and keeps tenant-service stateless. | Reconsider if provisioning gains conditional branches that require central coordination |
| Outbox (access-control, org-structure, notification, account) | Subscribers are audit-only or do not exist. Inline NATS publish with idempotent consumers is sufficient. | Reconsider when these services gain subscribers that perform critical business actions on their events |

---

## 6. Anti-Patterns Identified

| Anti-Pattern | Severity | Why Dangerous | Correct Approach |
|---|---|---|---|
| HTTP between services | CRITICAL | Violates NATS-only constraint. Creates hidden HTTP dependencies. | ALL inter-service calls use NATS request-reply or pub/sub |
| gRPC anywhere | CRITICAL | Prohibited by project constraints (CLAUDE.md). | NATS request-reply replaces all gRPC patterns |
| Shared database across services | CRITICAL | Couples deployment, breaks independent scaling | Each service owns its schema in its tenant DB |
| Distributed transactions (2PC) | HIGH | No coordinator; partial commits create inconsistent state | Outbox + eventual consistency for cross-service state |
| Strategy pattern on fixed enum | MEDIUM | Adds an interface hierarchy to a `switch` statement. Scope levels are INV-6 constants, not extension points. | `switch scope { case "me": ... }` |
| Synchronous NATS publish blocking request | MEDIUM | If NATS is down, user request fails even though DB commit succeeded | Outbox pattern for critical events; inline publish for best-effort |
| Cache without event-driven invalidation | HIGH | Stale permission cache leads to incorrect access decisions | Event-driven invalidation via NATS events; TTL as safety net |
| Global mutable state | HIGH | Race conditions; impossible to test in isolation | Pass dependencies via constructor injection; all state in structs |
| `init()` functions | MEDIUM | Hidden initialization order; no error handling | Explicit initialization in `cmd/main.go` with dependency injection |

---

## 7. Go-Specific Implementation Notes

### Immutability in Domain Methods

```go
// domain/user.go — returns new value, does not mutate
func (u User) Deactivate() User {
    return User{
        ID:          u.ID,
        Email:       u.Email,
        Status:      StatusDeactivated,
        // ... copy other fields
        UpdatedAt:   time.Now(),
    }
}
```

### Constructor Injection (No Global State)

```go
// app/user_service.go
type UserService struct {
    users  port.UserRepository
    events port.EventPublisher
    hasher port.PasswordHasher
}

func NewUserService(users port.UserRepository, events port.EventPublisher, hasher port.PasswordHasher) *UserService {
    return &UserService{users: users, events: events, hasher: hasher}
}
```

### Error Wrapping Chain

```
domain:  ErrUserNotFound (sentinel AppError)
  app:   fmt.Errorf("GetUser(%s): %w", userID, err)
    nats adapter: serialize AppError.Code into reply JSON
    http adapter (api-gateway): map AppError.Code -> HTTP status
```

### Worker Pool (notification-service)

```go
type DeliveryPool struct {
    jobs    chan DeliveryJob
    size    int
}

func NewDeliveryPool(size int, bufSize int) *DeliveryPool {
    return &DeliveryPool{jobs: make(chan DeliveryJob, bufSize), size: size}
}

func (p *DeliveryPool) Start(ctx context.Context) {
    for i := 0; i < p.size; i++ {
        go p.worker(ctx)
    }
}

func (p *DeliveryPool) worker(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return
        case job := <-p.jobs:
            p.deliver(ctx, job)
        }
    }
}
```

### Circuit Breaker (notification-service, SMTP only)

Use `gobreaker` or equivalent. Wrap the `SMTPSender` interface:
```go
CircuitBreaker(Retry(ExponentialBackoff, SMTPSender))
```

Open after 5 consecutive SMTP failures. Half-open probe after 60s. Return `ErrExternal` immediately when open; do not block request threads waiting for SMTP.

### NATS KV as Permission Cache (access-control-service)

Use NATS JetStream KV store instead of Redis for permission result caching. Avoids an additional Redis dependency at current scale. Key: `perm:{user_id}`. TTL: 5 minutes. Invalidated on receipt of `identity.user.deactivated`, `identity.user.role.*`, `identity.group.role.*` events.

```go
// Bucket per tenant: "permissions-{tenant_id}"
kv, _ := js.KeyValue("permissions-" + tenantID)
kv.Put("user:"+userID, permissionsJSON)
kv.Delete("user:"+userID) // on invalidation event
```
