<!-- Generated: 2026-03-16T10:35:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->
<!-- RERUN — prev run had Null Object for Session (unnecessary). Removed gRPC refs. Added YAGNI gate per pattern. -->

# Pattern Recommendations — identity-service

[traces-to: identity-service]

## Service Profile

- **Bounded Contexts:** BC-1 (Identity & Auth), User Mgmt, Group Mgmt
- **Entities:** User, Session, PasswordResetToken, Group, UserRoleAssignment, UserGroupMembership, GroupRoleAssignment
- **Scale:** 2 replicas; scales on CPU/RPS; on the path of every auth request
- **Communication:** NATS request-reply (server), NATS pub/sub (event publisher and consumer)

---

## Pattern 1: Hexagonal Architecture (Ports & Adapters)

**YAGNI Gate Result:**
- Q1 (subscriber exists?): YES — PostgreSQL and NATS adapters must be swappable for integration tests
- Q2 (needed at current scale?): YES — testability is a day-1 requirement; argon2id hasher must be mockable
- Q3 (simpler alternative?): NO — flat package coupling makes unit testing impossible

**Verdict:** RECOMMENDED

**Package layout:**
```
internal/identity/
  domain/
    user.go               # User aggregate root; Deactivate() returns new User
    session.go            # Session entity; IsExpired(), IsInvalidated()
    group.go              # Group aggregate root
    password_reset.go     # Token generation and validation
    errors.go             # Sentinel AppErrors (ErrNotFound, ErrConflict, etc.)
  port/
    user_repository.go
    session_repository.go
    group_repository.go
    event_publisher.go    # PublishEvent(ctx, subject, payload) error
    password_hasher.go    # Hash(ctx, pw) string; Verify(ctx, pw, hash) bool
    outbox_repository.go  # OutboxRepository for reliable event publishing
  app/
    auth_service.go       # Login, validate session, password reset
    user_service.go       # User CRUD, role/group assignment
    group_service.go      # Group CRUD, role assignment
  adapter/
    postgres/             # All repo implementations; use TenantDBResolver
    nats/                 # NATSRequestHandler, OutboxPublisher
    argon2id/             # PasswordHasher implementation
  cmd/
    main.go               # Constructor injection; NATS subscriptions; outbox poller
```

---

## Pattern 2: Repository Pattern (with TenantDBResolver)

**YAGNI Gate Result:**
- Q1: YES — every query uses the tenant-scoped DB pool
- Q2: YES — database-per-tenant is live from day 1
- Q3: NO — inline SQL anywhere spreads routing logic and prevents testing

**Verdict:** RECOMMENDED

Every Postgres adapter method calls `TenantDBResolver.PoolFor(ctx)` first. No `tenant_id` columns in any SQL.

```go
type UserRepository interface {
    FindByID(ctx context.Context, id uuid.UUID) (domain.User, error)
    FindByEmail(ctx context.Context, email string) (domain.User, error)
    Create(ctx context.Context, u domain.User) (domain.User, error)
    Update(ctx context.Context, u domain.User) (domain.User, error)
    List(ctx context.Context, f UserFilter, p Pagination) ([]domain.User, int64, error)
}
```

---

## Pattern 3: Outbox Pattern (Reliable Event Publishing)

**YAGNI Gate Result:**
- Q1 (subscriber exists?): YES — critical subscribers exist:
  - `identity.user.created` → notification-service (welcome email)
  - `identity.user.password-reset.requested` → notification-service (reset email)
  - `identity.user.deactivated` → access-control-service (cache invalidation)
  - `identity.user.role.assigned/removed` → access-control-service (cache invalidation)
  - `identity.group.role.assigned/removed` → access-control-service (cache invalidation)
- Q2: YES — lost events cause missing emails (user experience) and stale permission caches (security)
- Q3: NO — inline publish after DB commit has a crash window; process restart loses the event

**Verdict:** RECOMMENDED

```sql
CREATE TABLE outbox (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subject      TEXT NOT NULL,
    payload      JSONB NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ
);
CREATE INDEX outbox_unpublished_idx ON outbox (created_at) WHERE published_at IS NULL;
```

Background goroutine in `cmd/main.go` polls every 10 seconds. Uses `SELECT ... FOR UPDATE SKIP LOCKED` so replicas do not double-process. Deletes rows older than 7 days with `published_at IS NOT NULL`.

---

## Pattern 4: Aggregate Root (User and Group)

**YAGNI Gate Result:**
- Q1: YES — user creation with role assignment must be atomic (single transaction)
- Q2: YES — transactional boundaries are needed from the first API call
- Q3: NO — ad-hoc transaction management leads to partial writes

**Verdict:** RECOMMENDED

User aggregate boundary: User + UserRoleAssignment + UserGroupMembership. Group aggregate: Group + GroupRoleAssignment. All mutations return new values (immutable):

```go
// domain/user.go
func (u User) Deactivate() (User, error) {
    if u.Status == StatusDeactivated {
        return User{}, ErrAlreadyDeactivated
    }
    n := u
    n.Status = StatusDeactivated
    n.UpdatedAt = time.Now()
    return n, nil
}
```

---

## Pattern 5: SessionResult Struct (Replaces Null Object)

**YAGNI Gate Result:**
- Q1: Not applicable (internal concern)
- Q2: YES — session validation must distinguish Valid/Expired/Invalidated/NotFound
- Q3: YES — a plain struct with a bool field plus an invalidation reason enum is sufficient. No interface needed.

**Verdict:** DEFERRED — use `SessionResult` struct with bool field instead of a Null Object pattern

```go
// Simpler alternative — no additional interface or pattern required
type InvalidReason string

const (
    ReasonExpired    InvalidReason = "expired"
    ReasonInvalidated InvalidReason = "invalidated"
    ReasonNotFound   InvalidReason = "not_found"
)

type SessionResult struct {
    Session domain.Session
    Valid   bool
    Reason  InvalidReason // non-empty when Valid == false
}
```

Callers check `result.Valid` before accessing `result.Session`. This is idiomatic Go. The Null Object interface hierarchy is unnecessary complexity.

---

## Pattern 6: Password Hashing via Port Interface

**YAGNI Gate Result:**
- Q1: YES — application service tests need a fast mock; argon2id takes ~200ms intentionally
- Q2: YES — needed from first test run
- Q3: NO — hardcoding argon2id in app/ prevents unit testing the auth service

**Verdict:** RECOMMENDED

```go
// port/password_hasher.go
type PasswordHasher interface {
    Hash(ctx context.Context, password string) (string, error)
    Verify(ctx context.Context, password, hash string) (bool, error)
}
```

Production: `adapter/argon2id/` implements with parameters `(time=1, memory=64MiB, threads=4)`. Tests: inject a fast bcrypt or no-op mock.

---

## Error Handling

```go
var (
    ErrUserNotFound        = apperr.New(apperr.ErrNotFound, "user not found")
    ErrEmailAlreadyTaken   = apperr.New(apperr.ErrConflict, "email already registered")
    ErrUserDeactivated     = apperr.New(apperr.ErrForbidden, "user is deactivated")
    ErrInvalidCredentials  = apperr.New(apperr.ErrUnauthorized, "invalid credentials")
    // NOTE: Do not distinguish "user not found" from "wrong password" in API responses (user enumeration prevention)
    ErrSessionExpired      = apperr.New(apperr.ErrUnauthorized, "session expired")
    ErrResetTokenExpired   = apperr.New(apperr.ErrValidation, "reset token expired")
    ErrResetTokenUsed      = apperr.New(apperr.ErrValidation, "reset token already used")
    ErrAlreadyDeactivated  = apperr.New(apperr.ErrConflict, "user already deactivated")
)
```

---

## Concurrency Notes

- Session expiry cleanup: background goroutine every 5 minutes, deletes `expires_at < now() AND invalidated_at IS NULL` across all tenant pools. Uses `TenantDBResolver` to iterate known pools.
- Outbox poller: single goroutine per service instance, uses `FOR UPDATE SKIP LOCKED` for replica safety.

---

## NATS Integration

**Events published (via outbox — all critical):**
- `tenant.{tid}.identity.user.created`
- `tenant.{tid}.identity.user.updated`
- `tenant.{tid}.identity.user.deactivated`
- `tenant.{tid}.identity.user.password-reset.requested`
- `tenant.{tid}.identity.user.role.assigned` / `.removed`
- `tenant.{tid}.identity.group.created` / `.updated` / `.deleted`
- `tenant.{tid}.identity.group.role.assigned` / `.removed`
- `tenant.{tid}.identity.session.force-logout`

**Request-reply subjects served:**
- `tenant.{tid}.identity.user.get`
- `tenant.{tid}.identity.user.roles`
- `tenant.{tid}.identity.user.groups`
- `tenant.{tid}.identity.group.roles`
- `tenant.{tid}.identity.user.validate-session`
- `tenant.{tid}.identity.user.authenticate`

**Events consumed (durable, queue group "identity-service"):**
- `tenant.{tid}.tenant.provisioned` — seed initial data

---

## Anti-Patterns to Avoid

- Do NOT store plaintext passwords or reset tokens (argon2id hash only)
- Do NOT expose `password_hash` in any NATS reply or HTTP response
- Do NOT reactivate deactivated users (INV-2: one-way deactivation)
- Do NOT add gRPC, HTTP, or any non-NATS inter-service communication
- Do NOT use `init()` for wiring — all in `cmd/main.go` constructors
