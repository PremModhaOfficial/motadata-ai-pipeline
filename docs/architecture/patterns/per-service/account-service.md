<!-- Generated: 2026-03-16T10:35:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->
<!-- RERUN — Outbox deferred (branding.updated subscriber can tolerate cache miss). Portal config removed (C8 descoped). gRPC refs removed. Read-Through Cache replaced with atomic.Value. -->

# Pattern Recommendations — account-service

[traces-to: account-service]

## Service Profile

- **Bounded Context:** BC-5 (Account & Branding)
- **Entities:** AccountSettings (singleton per tenant database)
- **Scale:** 1 replica; very low traffic — singleton config per tenant
- **Communication:** NATS request-reply (server), NATS event publisher, NATS KV (logo object store)
- **Note:** C8 (Support Portal) is descoped. PortalConfiguration and Announcement entities are removed.

---

## Pattern 1: Hexagonal Architecture (Ports & Adapters)

**YAGNI Gate Result:**
- Q1: YES — PostgreSQL adapter must be swappable for tests
- Q2: YES — testability from day 1
- Q3: NO

**Verdict:** RECOMMENDED

**Package layout:**
```
internal/account/
  domain/
    settings.go           # AccountSettings aggregate; DefaultSettings(); validation
    branding.go           # Branding value object (read projection)
    errors.go
  port/
    settings_repository.go # Upsert(ctx, s) and Get(ctx) only
    event_publisher.go
    object_store.go       # NATS Object Store for logo upload
  app/
    settings_service.go   # Settings CRUD; branding exposure
  adapter/
    postgres/
    nats/                 # Inline event publisher, NATSObjectStore
  cmd/
    main.go
```

This is the simplest hexagonal layout in the system. Resist adding application service submodules that do not exist in the domain.

---

## Pattern 2: Repository Pattern (with TenantDBResolver)

**YAGNI Gate Result:**
- Q1: YES — database-per-tenant routing is required
- Q2: YES
- Q3: NO

**Verdict:** RECOMMENDED

Upsert semantics because `AccountSettings` is a singleton:

```go
// port/settings_repository.go
type SettingsRepository interface {
    Get(ctx context.Context) (domain.AccountSettings, error)         // returns default if not set
    Upsert(ctx context.Context, s domain.AccountSettings) (domain.AccountSettings, error)
}
```

`Get` MUST return sensible defaults if no record exists (see Pattern 3).

---

## Pattern 3: Singleton-per-Tenant with Default Initialization

**YAGNI Gate Result:**
- Q1: YES — notification-service calls `branding.get` before any settings are configured
- Q2: YES — defaults must be present from tenant provisioning
- Q3: NO — returning an error on "not configured yet" breaks the notification pipeline on new tenants

**Verdict:** RECOMMENDED

```go
// domain/settings.go
func DefaultSettings() domain.AccountSettings {
    return domain.AccountSettings{
        AccountName:  "Platform",
        PrimaryColor: "#6B7280", // neutral gray
        Timezone:     "UTC",
        DateFormat:   "YYYY-MM-DD",
    }
}
```

`tenant.provisioned` event handler inserts default settings in a transaction. `Get` always returns a valid `AccountSettings` — never an error on "not found" (falls back to defaults).

---

## Pattern 4: In-Process Branding Cache — Simpler Alternative to Read-Through Cache Pattern

**YAGNI Gate Result:**
- Q1: YES — notification-service calls `account.branding.get` on every email render; caching prevents repeated NATS round-trips
- Q2: YES — but account-service serves its own cache (notification-service has its own in-process cache, see notification-service.md). Account-service does NOT need a cache — it is the source of truth.
- Q3: YES — the branding is a simple struct with 5 fields. `atomic.Value` is sufficient if account-service needs to serve fast. But account-service already serves a NATS request-reply which is fast enough.

**Verdict:** DEFERRED — no cache needed in account-service itself. notification-service caches branding on its side and invalidates on `account.branding.updated` event.

If account-service latency becomes a concern (unlikely at 1 replica, low traffic), consider adding an `atomic.Value` cache with direct invalidation on write:
```go
// Only add if p99 latency of account.branding.get > 20ms
type settingsCache struct {
    mu    sync.RWMutex
    value *domain.AccountSettings
}
```

---

## Pattern 5: Outbox Pattern — DEFERRED

**YAGNI Gate Result:**
- Q1 (subscriber exists?): BORDERLINE — `account.branding.updated` subscriber is notification-service, which uses it to invalidate its branding cache. Cache invalidation failure is tolerable: the cache has a 5-minute TTL as safety net in notification-service. Missing the invalidation means stale branding for 5 minutes maximum — not a correctness failure.
- Q2: NO — branding updates are infrequent admin operations
- Q3: YES — inline NATS publish is sufficient given the TTL safety net in notification-service

**Verdict:** DEFERRED — use inline NATS publish

```go
// app/settings_service.go — inline publish after DB commit
func (s *SettingsService) UpdateBranding(ctx context.Context, update domain.BrandingUpdate) (domain.AccountSettings, error) {
    updated, err := s.repo.Upsert(ctx, update.Apply(current))
    if err != nil {
        return domain.AccountSettings{}, fmt.Errorf("UpdateBranding: %w", err)
    }
    // Best-effort: if lost, notification-service cache expires in 5 minutes
    _ = s.publisher.Publish(ctx, brandingUpdatedSubject, payload)
    return updated, nil
}
```

---

## Pattern 6: NATS Object Store (Logo Upload)

**YAGNI Gate Result:**
- Q1: YES — logos are binary files; storing binary in PostgreSQL is an anti-pattern
- Q2: YES — logo upload is a product feature (EP-FND-07)
- Q3: NO — a simpler alternative (external URL reference) is in scope but requires an external CDN. NATS Object Store is already in the stack.

**Verdict:** RECOMMENDED — use NATS Object Store for logo binary

```go
// port/object_store.go
type ObjectStore interface {
    Put(ctx context.Context, name string, data io.Reader) (string, error) // returns URL/key
    Get(ctx context.Context, name string) (io.ReadCloser, error)
    Delete(ctx context.Context, name string) error
}
```

Logo is stored as `logo-{tenant_id}` in a dedicated NATS Object Store bucket. `AccountSettings.logo_url` stores the retrieval key. API gateway exposes a logo endpoint that proxies from the Object Store.

---

## Branding Value Object

Branding is a read projection of AccountSettings, returned by NATS request-reply to consumers:

```go
// domain/branding.go
type Branding struct {
    AccountName  string
    LogoURL      string
    PrimaryColor string
    Timezone     string
    DateFormat   string
}

func (s AccountSettings) ToBranding() Branding {
    return Branding{
        AccountName:  s.AccountName,
        LogoURL:      s.LogoURL,
        PrimaryColor: s.PrimaryColor,
        Timezone:     s.Timezone,
        DateFormat:   s.DateFormat,
    }
}
```

---

## Error Handling

```go
var (
    ErrInvalidHexColor = apperr.New(apperr.ErrValidation, "primary_color must be a valid 6-digit hex color (#RRGGBB)")
    ErrInvalidTimezone = apperr.New(apperr.ErrValidation, "timezone must be a valid IANA timezone identifier")
    ErrLogoTooLarge    = apperr.New(apperr.ErrValidation, "logo file exceeds maximum size (2MB)")
)
```

---

## NATS Integration

**Request-reply subjects served:**
- `tenant.{tid}.account.branding.get` — returns Branding struct
- `tenant.{tid}.account.settings.get` — returns full AccountSettings

**Events published (inline, best-effort):**
- `tenant.{tid}.account.branding.updated`
- `tenant.{tid}.account.locale.updated`

**Events consumed (durable, queue group "account-service"):**
- `tenant.{tid}.tenant.provisioned` — insert default AccountSettings

---

## Low-Complexity Service Note

account-service is the simplest service in the system. Its domain has one entity (AccountSettings), one app service (SettingsService), and no complex business rules. The patterns above — Hexagonal, Repository, Singleton-per-Tenant, Default Initialization, NATS Object Store — are sufficient.

Do not add patterns preemptively. If branding query volume increases, add caching then.

---

## Anti-Patterns to Avoid

- Do NOT store multiple AccountSettings per tenant — enforce `UNIQUE` on the PK (single row per DB)
- Do NOT add PortalConfiguration or Announcement entities — C8 is descoped
- Do NOT store logo binary in PostgreSQL — use NATS Object Store
- Do NOT expose logo binary in the branding.get response — return a URL/key reference only
- Do NOT implement a complex cache in account-service — notification-service handles its own caching
- Do NOT use gRPC or HTTP — NATS request-reply serves all consumers
