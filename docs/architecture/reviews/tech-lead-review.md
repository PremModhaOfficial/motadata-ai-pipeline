<!-- Generated: 2026-03-16T10:45:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Tech Lead Review — Architecture Phase

**Reviewer:** Simulated Tech Lead
**Run:** 858978e0-72d7-4160-8f9a-9494cf138bb9
**Date:** 2026-03-16
**Verdict:** CONDITIONAL PASS
**Confidence:** High

---

## Event-Driven Gate (NON-NEGOTIABLE Check)

PASS. Zero inter-service HTTP or gRPC detected. All inter-service communication uses NATS
JetStream request-reply or pub/sub. HTTP is confined exclusively to the API Gateway external
boundary. `tenant.resolve` (no tenant prefix, pre-context lookup) is a deliberate design
choice — acceptable and well-documented. No blockers from the event-driven constraint.

---

## Verdict Summary

The architecture is buildable by a small Go team. The YAGNI gate was applied correctly — outbox
reduced from 4/5 services to 2/6, strategy pattern replaced with a switch statement, CQRS
deferred. The database-per-tenant decision adds operational complexity but is handled cleanly via
TenantDBResolver. Two conditions must be met before implementation starts.

**Conditions:**
1. TenantDBResolver pool growth must be bounded with a hard cap and eviction policy.
2. The outbox poller must be a shared SDK component, not reimplemented per service.

---

## 1. Implementation Feasibility

**Assessment: Buildable, with scope awareness required.**

A team of 3–5 Go engineers can build this in approximately 16–20 weeks assuming the SDK
libraries (NATS wrapper, TenantDBResolver, AppError, outbox poller) are built first and shared.

Services are well-scoped:
- identity-service: 8 tables, 11 NATS subjects — largest service, ~4 weeks for one engineer
- access-control-service: 4 tables, NATS KV cache — medium complexity, ~3 weeks
- tenant-service: 3 tables, provisioning saga — medium risk, ~3 weeks
- org-structure-service, notification-service, account-service: 2–4 tables each — ~2 weeks each

The API Gateway is the second-largest item: JWT validation, NATS request-reply translation,
WebSocket bridge, OPA integration, rate limiting — estimate 3–4 weeks independently.

Risk items:
- Tenant provisioning saga (CREATE DATABASE + migrations + seed in coordinated steps) is the
  highest-risk workflow. The non-transactional DDL step (CREATE DATABASE cannot be rolled back)
  requires careful stuck-state recovery logic.
- TenantDBResolver lazy pool init under concurrent first-requests for the same tenant needs a
  singleflight pattern to prevent N simultaneous pool creation attempts.

---

## 2. NATS-Only Inter-Service Communication

**Assessment: Correctly implemented. No blockers.**

The request-reply pattern as a gRPC replacement is sound and idiomatic for this stack. The 5-
second timeout on all request-reply calls is reasonable. The concern is observable failure modes:
when NATS is unavailable, every inter-service call fails immediately with `ErrExternal` and
propagates a 503 to the client. This is correct behavior and should be documented as the
expected degradation mode.

The `tenant.resolve` pre-context subject is the only subject without a tenant prefix. This is a
necessary bootstrap exception — the API Gateway must resolve the tenant before it can inject the
tenant context. The pattern is documented and intentional.

NATS KV as permission cache (replacing Redis) is a good YAGNI application. One concern: NATS KV
bucket-per-tenant (`permissions-{tenant_id}`) will create O(N) buckets as tenants grow. At
hundreds of tenants this is fine; at thousands, NATS KV management overhead needs revisiting.
This is a scale concern, not a blocker.

---

## 3. Database-Per-Tenant: Developer Experience

**Assessment: Higher DX cost than RLS, but manageable if TenantDBResolver is in the SDK.**

Every repository method must call `TenantDBResolver.PoolFor(ctx)` before any query. If this is
encapsulated in a base adapter or SDK helper, the DX is acceptable. If every engineer must
manually call it, bugs will occur (wrong pool returned, context missing tenant_id).

**Required:** TenantDBResolver must be a shared SDK component with a clean interface:

```go
// pkg/tenantdb/resolver.go
type Resolver interface {
    PoolFor(ctx context.Context) (*pgxpool.Pool, error)
}
```

The base repository adapter can embed this and expose a `pool(ctx)` helper, so individual
repository implementations never call TenantDBResolver directly.

**Gap identified:** Pool growth is unbounded. With lazy init and no eviction, a service running
for weeks will accumulate pools for all tenants it has served. At 1000 tenants with 5 connections
each (PgBouncer), a single service pod holds 5000 connections. This must be addressed:
- Add a hard cap (e.g., max 200 pools per service instance)
- Evict LRU pools when cap is reached
- Reconnect on next request if pool was evicted

This is a CONDITION for implementation. Without it, the system will leak connection pool
resources in long-running pods.

**PgBouncer transaction mode constraint:** Named prepared statements are not supported. This
constrains the SQL approach to either pgx `Exec` with positional parameters, or sqlc with
`simple` protocol. This must be enforced in coding guidelines; a developer who accidentally uses
`PREPARE` will see failures only under load.

---

## 4. Go Module Organization

**Assessment: Clean. No circular dependencies visible.**

The hexagonal package layout is correct:
```
internal/<service>/domain/    -- zero deps
internal/<service>/port/      -- depends only on domain/
internal/<service>/app/       -- depends on port/ (not adapter/)
internal/<service>/adapter/   -- depends on port/ + external libs
cmd/<service>/main.go         -- wires everything
pkg/                          -- shared SDK (tenantdb, apperr, tenant context, nats, outbox)
```

The dependency rule (`domain/ < port/ < app/ < adapter/`) prevents circular imports. Each
service is an independent Go binary. `pkg/` shared libraries are the only cross-service
dependency path.

One concern: the data summary lists `outbox_events` as a table in all 6 services (not just the
2 where outbox is recommended). If all 6 services have the table in their schema but only 2 run
the poller, the table is dead weight in 4 services. Either remove the table from the 4 deferred
services' schemas, or accept the table exists but is unused. Recommend removing — it reduces
confusion for new engineers who will ask why there is an outbox table but no poller.

---

## 5. Testing Strategy

**Assessment: Testable. NATS interactions are mockable at the port level.**

The hexagonal architecture makes unit testing straightforward. Application services depend on
`port.UserRepository` and `port.EventPublisher` interfaces — these can be mocked with
`gomock` or simple stub structs. No real NATS or PostgreSQL needed for unit tests.

Integration tests can use testcontainers:
- `testcontainers-go` for PostgreSQL (one container per test package)
- `nats-server` embedded test server for NATS (nats.io/nats-server/v2/server package)
- For database-per-tenant: create a test database per test run, apply migrations, clean up

The TenantDBResolver in tests can be swapped for a test implementation that always returns the
test database pool — clean and predictable.

One concern: the outbox poller is a background goroutine. Testing it requires either a real
PostgreSQL container or a careful fake. The integration test must control the poll cycle (inject
a ticker) to avoid flaky timing-dependent tests.

Idempotency checks on NATS consumers (duplicate event `id` detection) must be testable in
isolation — the consumer should accept an `IdempotencyChecker` port rather than using a global
map or Redis.

---

## 6. Code Patterns: YAGNI Gate Review

**Assessment: Gate applied correctly. Two minor observations.**

The pattern advisor correctly deferred:
- Strategy pattern for scope evaluation (switch is right for 4 fixed constants)
- CQRS on access-control (read/write models are identical today)
- Outbox on 4 of 6 services (no critical subscribers)
- Null Object for sessions (SessionResult struct is cleaner)

Observations:

**6a. Outbox in all schema files.** The data-summary and schema files include `outbox_events`
in all 6 services. This contradicts the YAGNI gate that deferred outbox for 4 services. The
SQL schemas for access-control, org-structure, notification, and account services should not
include the outbox table if the poller will not be implemented. Remove the table from those 4
schemas to avoid dead code from day 1.

**6b. Closure table maintenance at application layer.** The org-structure schema uses a closure
table for departments but states maintenance is at the application layer, not via DB triggers.
This is correct for testability, but the application-layer closure maintenance is non-trivial
(insert N rows per new department node). It must be fully specified in the algorithm design
phase. A bug here causes incorrect ABAC scope resolution.

**6c. Worker pool in notification-service.** The worker pool is appropriate. The DeliveryPool
implementation in the pattern catalog is clean. One addition needed: the pool must expose a
`Shutdown(ctx context.Context) error` method that drains in-flight jobs before closing, so
graceful shutdown works correctly.

---

## 7. Error Handling

**Assessment: Good foundation. One gap in request-reply timeout handling.**

The AppError hierarchy is correct and idiomatic Go. The error wrapping chain
(`domain -> app -> adapter`) with `fmt.Errorf("OperationName: %w", err)` follows Go best
practices and makes `errors.Is` / `errors.As` work throughout.

Gap: The NATS request-reply timeout scenario maps to `ErrExternal` and returns 503. This is
correct. However, the caller-side retry policy for request-reply is not specified. Should the
API Gateway retry a timed-out NATS request? For most operations the answer is no (mutations are
not idempotent without an idempotency key). For read operations (user.get, access.check),
retrying once is safe. This must be specified before implementation.

The error reply envelope is well-designed (CloudEvents wrapper with `code`, `message`,
`details`). Ensure the NATS adapter serializes `AppError` into this envelope consistently rather
than letting each handler define its own error shape.

---

## 8. Concurrency Safety

**Assessment: No obvious races identified. Two areas to verify in implementation.**

**8a. TenantDBResolver concurrent pool init.** The lazy pool initialization note in the data
summary does not mention singleflight. If two goroutines simultaneously make the first request
for a new tenant, both will try to create a pool. Use `golang.org/x/sync/singleflight` on the
pool creation path.

**8b. Outbox poller.** The pattern shows `FOR UPDATE SKIP LOCKED` — this is correct for
multi-instance polling. However, the background goroutine must use a context tied to the service
lifecycle (not `context.Background()`) so it terminates cleanly during graceful shutdown.

**8c. Branding cache in notification-service.** The pattern summary mentions `atomic.Value`
for the branding cache. This is correct for a single-value cache. Ensure the stored type is
immutable (value type or pointer to a struct that is never mutated after storage).

---

## 9. Migration Path and Developer Onboarding

**Assessment: Clear path. Onboarding complexity is medium.**

A new Go engineer can understand the hexagonal package layout within 1–2 days. The NATS subject
hierarchy is a learning curve (not every developer has used NATS request-reply). The SDK must
include a getting-started guide that shows:
1. How to subscribe to a NATS subject and respond
2. How to extract tenant context from NATS headers
3. How to call TenantDBResolver.PoolFor(ctx)
4. How to write a unit test with mock ports

The local dev setup requires: Docker Compose with NATS, PostgreSQL (one control-plane DB), and
optionally all 6 services. This is reasonable. The `tenant-service` must be started first in
local dev since it provisions databases that other services need. This startup ordering must be
documented.

Migration path from previous run (4f5f5de0): the previous run used RLS and gRPC. Moving to
database-per-tenant is a breaking change — no migration path from the old design. Since this is
greenfield (no production data), this is acceptable.

---

## 10. Over-Engineering Assessment

| Item | Assessment |
|---|---|
| Outbox on all 6 services (schema level) | OVER-ENGINEERED — remove from 4 deferred services |
| NATS KV per-tenant bucket for permissions | Acceptable at current scale |
| Closure table for departments | Justified — ABAC scope requires subtree queries |
| CloudEvents envelope on all NATS messages | Slight over-engineering — `id`, `type`, `time`, `data` are needed; `specversion` and `datacontenttype` fields add bytes with no functional benefit internally. Accept for standard compliance. |
| 7 streams in NATS (one per service + DLQ) | Justified — per-service stream isolation |
| ElastiCache Redis alongside NATS KV | REDUNDANT at this scale — if NATS KV covers all cache use cases, Redis is dead weight. Confirm whether Redis is actually needed or can be removed. |
| OPA per endpoint | Justified — ABAC enforcement requires policy evaluation per request |

**Specific concern — ElastiCache Redis:** The infra summary lists ElastiCache Redis for
"permission cache, session validation, branding cache overflow" but the pattern catalog uses
NATS KV for permissions and branding. If NATS KV handles all three cache use cases, Redis is
redundant. Either document what Redis handles that NATS KV does not, or remove Redis to reduce
cost and operational complexity. This should be resolved before infrastructure is provisioned.

---

## 11. Gaps from Previous Run

The previous run (4f5f5de0) used gRPC and RLS — both fully replaced. No degraded agents in
Wave 2 of this run. All Wave 2 agents completed successfully. No capability gaps that would
block implementation.

---

## Conditions for PASS

| # | Condition | Owner | Priority |
|---|---|---|---|
| C1 | TenantDBResolver must implement LRU eviction with a hard pool cap (e.g., 200 pools per instance) | sdk-designer | MUST |
| C2 | Outbox SDK component must be shared (single implementation in `pkg/outbox/`) — not reimplemented per service | sdk-designer | MUST |
| C3 | Remove `outbox_events` table from the 4 deferred services' SQL schemas (access-control, org-structure, notification, account) | database-architect | SHOULD |
| C4 | Clarify Redis vs NATS KV scope — either document Redis use cases or remove ElastiCache from the infrastructure plan | infrastructure-architect | SHOULD |
| C5 | Specify API Gateway retry policy for NATS request-reply timeouts (reads: retry once; mutations: no retry) | api-designer | SHOULD |

---

## Risk Register

| ID | Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|---|
| R1 | Tenant provisioning saga stuck state (CREATE DATABASE non-transactional) | Medium | High | Status=provisioning cleanup job (already documented) + idempotent retry |
| R2 | TenantDBResolver pool exhaustion in long-running pods | Medium | High | C1 above — LRU eviction cap |
| R3 | NATS KV bucket proliferation at scale (O(N) buckets per tenant) | Low | Medium | Acceptable now; revisit at 500+ tenants |
| R4 | PgBouncer transaction-mode constraint breaks named prepared statements | Medium | Medium | Enforce in coding guidelines; lint rule to detect PREPARE usage |
| R5 | Closure table application-layer bugs causing incorrect ABAC scope | Low | High | Algorithm design phase must fully specify all tree mutation operations |

---

## Summary for Architecture Lead

The architecture is implementable and correctly applies YAGNI. The event-driven constraint is
fully satisfied. The two MUST conditions (C1: pool eviction, C2: shared outbox SDK) are
prerequisite to starting implementation — without them, connection pool leaks and duplicated
outbox poller logic are certain. The SHOULD conditions (C3–C5) reduce confusion and operational
cost but are not blockers.

Recommend proceeding to detailed design with these conditions tracked as open items.
