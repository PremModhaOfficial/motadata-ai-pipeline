<!-- Generated: 2026-03-16T10:40:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Pattern Advisor — Context Summary

## Key Patterns Applied

### Cross-Cutting (All 6 Backend Services)

| Pattern | Services | Why |
|---|---|---|
| **Hexagonal Architecture** | All 6 | PostgreSQL + NATS adapters must be swappable for tests. `domain/` and `port/` never import `adapter/`. |
| **Repository Pattern** | All 6 | Encapsulates TenantDBResolver routing. Every adapter method extracts tenant_id from context and routes to the correct pool. |
| **Tenant Context Propagation** | All 6 | `context.WithValue` carries tenant_id. Middleware chain: JWT → extract claim → inject context → propagate in NATS headers. |
| **Structured Error Hierarchy** | All 6 | `AppError{Code, Message, Err}` with typed codes (NOT_FOUND, CONFLICT, etc.). Domain returns typed errors; NATS/HTTP adapters translate. |
| **Graceful Shutdown** | All 6 | SIGTERM → drain NATS → wait in-flight → close pools → flush telemetry. |
| **Observability (tenant-scoped)** | All 6 | Every log/trace/metric includes tenant_id. NATS headers carry OTel trace context. |

### Outbox Pattern (YAGNI-gated — only where critical subscribers exist)

| Service | Decision | Reason |
|---|---|---|
| identity-service | **RECOMMENDED** | Subscribers: notification-svc (email) + access-ctrl-svc (cache invalidation). Lost events = missing emails + stale permission caches. |
| tenant-service | **RECOMMENDED** | Subscriber: ALL services seed on tenant.provisioned. Lost event = unusable tenant. Most critical outbox in system. |
| access-control-service | **DEFERRED** | Events are audit-only. No service performs business action on role/permission change events. Use inline publish. |
| org-structure-service | **DEFERRED** | Events are audit-only. access-control-service uses NATS request-reply to query subtrees, not events. Use inline publish. |
| account-service | **DEFERRED** | branding.updated subscriber (notification-svc) tolerates cache miss via 5-minute TTL. Use inline publish. |
| notification-service | **DEFERRED** | email.sent/failed are audit-only. Use inline publish. |

### Per-Service Key Patterns

| Service | Patterns Recommended | Patterns Deferred (use simpler alt) |
|---|---|---|
| identity-service | Hexagonal, Repository, Outbox, Aggregate Root (User + Group), PasswordHasher Port | Null Object (Session) → SessionResult struct |
| access-control-service | Hexagonal, Repository, NATS KV Cache, Seed Role Bootstrap, Guard Clause (seed protection) | Strategy Pattern → `switch scope`; CQRS → deferred; Outbox → inline publish |
| org-structure-service | Hexagonal, Repository, Closure Table (Dept), Materialized Path, Guard Clause (delete protection) | Outbox → inline publish |
| notification-service | Hexagonal, Repository, Pipeline, Circuit Breaker (SMTP), Retry+Backoff (SMTP), Worker Pool | Outbox → inline; Template Method → `Render()` pure function |
| account-service | Hexagonal, Repository, Singleton-per-Tenant, Default Initialization, NATS Object Store (logo) | Outbox → inline; Read-Through Cache → notification-svc caches on its side |
| tenant-service | Hexagonal, Repository, Outbox (critical), Saga (choreography), Connection Pool Registry, Coordinated Migration | — |

## Anti-Patterns Identified and Avoided

| Anti-Pattern | Severity | Where Flagged |
|---|---|---|
| HTTP between services | CRITICAL | All services — NATS request-reply only |
| gRPC anywhere | CRITICAL | All services — removed from this run (was in 4f5f5de0) |
| Strategy Pattern for fixed enum | MEDIUM | access-control-service scope evaluation — `switch` is correct for INV-6 constants |
| Null Object for session | LOW | identity-service — `SessionResult` struct replaces it |
| Outbox on all services | MEDIUM | access-control, org-structure, notification, account — no critical subscribers |
| CQRS without justification | MEDIUM | access-control-service — deferred; cache already solves the read performance problem |
| Template Method for single rendering path | LOW | notification-service — `Render()` is a pure function; no variation |

## Go-Specific Implementation Notes

- **Immutability:** All domain mutations return new structs (e.g., `user.Deactivate() (User, error)`)
- **No `init()` functions:** All wiring in `cmd/main.go` via constructor injection
- **No global mutable state:** All state in structs passed via constructors
- **Error wrapping:** `fmt.Errorf("OperationName(%v): %w", param, err)` at app layer
- **NATS KV as permission cache:** Avoids Redis dependency at current scale; bucket per tenant with MaxAge TTL
- **Switch over Strategy:** INV-6 scope levels are constants; `switch scope` is idiomatic Go for a fixed enum
- **`atomic.Value` for branding cache:** In notification-service, simpler than Read-Through Cache interface
- **Pool registry rebuild on startup:** tenant-service loads active tenants from control-plane DB on start

## Pattern Concerns Flagged

### MEDIUM — Permission Cache Fan-Out on Role Change
When a role's permissions change, all users assigned that role need cache invalidation. Fan-out query (find all users with role X across potentially large tenants) may be slow. Mitigation: 5-minute TTL as safety net. Impact: at worst, 5 minutes of stale permissions after a role change. Acceptable at current scale.

### LOW — Tenant Provisioning Not Fully Transactional
`CREATE DATABASE` is DDL and cannot be wrapped in a PostgreSQL transaction. If the process crashes between step 2 (DB created) and step 6 (tenant activated), a dangling database may exist. Mitigation: status=`provisioning` until all steps complete; cleanup job for tenants stuck in provisioning > 30 minutes.

## Output Files

- `docs/architecture/patterns/pattern-catalog.md` (494 lines)
- `docs/architecture/patterns/per-service/identity-service.md`
- `docs/architecture/patterns/per-service/access-control-service.md`
- `docs/architecture/patterns/per-service/org-structure-service.md`
- `docs/architecture/patterns/per-service/notification-service.md`
- `docs/architecture/patterns/per-service/account-service.md`
- `docs/architecture/patterns/per-service/tenant-service.md` (NEW)

## Revision History

- 2026-03-10T05:15:00Z (Run 4f5f5de0): Initial pattern catalog. 5 services. Outbox on 4/5 services (over-engineered). Strategy Pattern for fixed scope levels (incorrect). CQRS on access-control without justification. Null Object for sessions (unnecessary). gRPC references throughout.
- 2026-03-16T10:40:00Z (Run 858978e0): Full YAGNI-gated rerun. Outbox reduced to 2/6 services. Strategy Pattern replaced with `switch`. CQRS deferred. Null Object replaced with SessionResult struct. All gRPC refs removed. tenant-service added. NATS KV replaces Redis for permission cache.
