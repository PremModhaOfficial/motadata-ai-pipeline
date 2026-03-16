<!-- Generated: 2026-03-16T10:35:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->
<!-- NEW — tenant-service was not in previous run (4f5f5de0). First-time pattern recommendations. -->

# Pattern Recommendations — tenant-service

[traces-to: tenant-service]

## Service Profile

- **Bounded Context:** BC-6 (Tenant Management)
- **Entities:** Tenant, TenantDatabase (embedded in Tenant)
- **Scale:** 1 replica; provisioning is an infrequent operation (new tenant onboarding, migrations)
- **Communication:** NATS request-reply (server: `tenant.resolve`), NATS event publisher (tenant.provisioned)
- **Special:** Uses a SHARED control-plane PostgreSQL database (NOT per-tenant). This is the ONLY exception to database-per-tenant isolation.

---

## Pattern 1: Hexagonal Architecture (Ports & Adapters)

**YAGNI Gate Result:**
- Q1: YES — control-plane DB and NATS adapters must be mockable
- Q2: YES — provisioning logic must be unit-testable without creating real databases
- Q3: NO

**Verdict:** RECOMMENDED

**Package layout:**
```
internal/tenant/
  domain/
    tenant.go             # Tenant aggregate root; status state machine
    provisioning.go       # Provisioning steps as value objects
    errors.go
  port/
    tenant_repository.go  # Control-plane DB: CRUD for Tenant
    db_provisioner.go     # DatabaseProvisioner interface: Create, Migrate, Seed, Drop
    pool_registry.go      # ConnectionPoolRegistry: Register, Unregister, PoolFor
    event_publisher.go    # Outbox publisher
    outbox_repository.go
  app/
    provisioning_service.go # Orchestrate: register → provision DB → migrate → seed → register pool → publish
    migration_service.go    # Coordinated migration across ALL tenant databases
    lifecycle_service.go    # Suspend, reactivate, status query
  adapter/
    postgres/             # TenantRepository (control-plane DB)
    dbprovisioner/        # PostgreSQL CREATE DATABASE, run migrations (golang-migrate)
    poolregistry/         # In-memory map[tenantID]*pgxpool.Pool with sync.RWMutex
    nats/                 # OutboxPublisher, NATSRequestHandler
  cmd/
    main.go               # Load existing tenants from control-plane DB → populate pool registry on startup
```

---

## Pattern 2: Outbox Pattern (Reliable tenant.provisioned Publishing)

**YAGNI Gate Result:**
- Q1 (subscriber exists?): YES — `tenant.provisioned` is consumed by ALL services to seed initial data (identity, access-control, org-structure, notification, account). If this event is lost, ALL services skip their seed step and the tenant is unusable.
- Q2: YES — provisioning is not frequent, but when it fails to publish, the impact is total (broken tenant)
- Q3: NO — inline publish has a crash window between DB commit and NATS publish; for a one-time critical event this is unacceptable

**Verdict:** RECOMMENDED (most critical use of outbox in the system)

The outbox table lives in the SHARED control-plane database (not per-tenant).

```sql
-- In control-plane database
CREATE TABLE outbox (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subject      TEXT NOT NULL,
    payload      JSONB NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ
);
```

After all provisioning steps succeed (DB created, migrations applied, seed triggered), the tenant status is set to `active` and `tenant.{tid}.tenant.provisioned` is written to the outbox in the same transaction.

---

## Pattern 3: Saga (Choreography via NATS) — Tenant Provisioning Flow

**YAGNI Gate Result:**
- Q1: YES — provisioning has multiple sequential steps that must all succeed or roll back
- Q2: YES — DLF-FND-04 and INV-11 require atomic provisioning
- Q3: NO — a saga is needed because individual steps have compensating actions; a simple transaction cannot span database creation + migrations + NATS publishing

**Verdict:** RECOMMENDED — Choreography-based Saga (not orchestrator)

Provisioning steps and compensating actions:

```
Step 1: INSERT tenant (status=provisioning) INTO control-plane DB
    Compensate: UPDATE tenant SET status='failed'

Step 2: CREATE DATABASE <tenant_db_name> [PostgreSQL DDL — not in a transaction]
    Compensate: DROP DATABASE <tenant_db_name> IF EXISTS

Step 3: Run all migrations against new tenant database
    Compensate: DROP DATABASE <tenant_db_name> IF EXISTS

Step 4: Register connection pool in PoolRegistry
    Compensate: Unregister from PoolRegistry

Step 5: Publish seed events to each service (via outbox in same TX as step 6)
    [No compensate — seed events are idempotent; services re-seed safely]

Step 6: UPDATE tenant SET status='active', provisioned_at=now() + INSERT outbox record
    [Atomic transaction] Compensate: UPDATE tenant SET status='failed'
```

The tenant-service orchestrates all steps internally. It does NOT use a distributed saga coordinator — all steps are in-process with Go error handling. "Choreography" here means: step 6 publishes `tenant.provisioned` to NATS, and each subscribing service independently handles its own seeding.

```go
// app/provisioning_service.go
func (s *ProvisioningService) Provision(ctx context.Context, req ProvisionRequest) error {
    tenant, err := s.repo.Create(ctx, domain.NewTenant(req))
    if err != nil {
        return fmt.Errorf("register tenant: %w", err)
    }

    if err := s.dbProvisioner.CreateDatabase(ctx, tenant.DBName, tenant.DBCredentials); err != nil {
        _ = s.repo.MarkFailed(ctx, tenant.ID, "db_create")
        return fmt.Errorf("create database: %w", err)
    }

    if err := s.dbProvisioner.RunMigrations(ctx, tenant); err != nil {
        _ = s.dbProvisioner.DropDatabase(ctx, tenant.DBName)
        _ = s.repo.MarkFailed(ctx, tenant.ID, "migrations")
        return fmt.Errorf("run migrations: %w", err)
    }

    if err := s.poolRegistry.Register(ctx, tenant); err != nil {
        _ = s.dbProvisioner.DropDatabase(ctx, tenant.DBName)
        _ = s.repo.MarkFailed(ctx, tenant.ID, "pool_registration")
        return fmt.Errorf("register pool: %w", err)
    }

    // Atomic: activate tenant + write outbox entry
    if err := s.repo.ActivateWithOutbox(ctx, tenant.ID, buildProvisionedEvent(tenant)); err != nil {
        _ = s.poolRegistry.Unregister(ctx, tenant.ID)
        _ = s.dbProvisioner.DropDatabase(ctx, tenant.DBName)
        _ = s.repo.MarkFailed(ctx, tenant.ID, "activate")
        return fmt.Errorf("activate tenant: %w", err)
    }

    return nil
}
```

---

## Pattern 4: Connection Pool Registry

**YAGNI Gate Result:**
- Q1: YES — all services call `tenant.resolve` to get connection info; pool registry must be queryable at runtime
- Q2: YES — needed from the first API call on a provisioned tenant
- Q3: NO — creating a new pgxpool.Pool on every request is unacceptably expensive

**Verdict:** RECOMMENDED

```go
// port/pool_registry.go
type ConnectionPoolRegistry interface {
    Register(ctx context.Context, t domain.Tenant) error
    Unregister(ctx context.Context, tenantID uuid.UUID) error
    PoolFor(ctx context.Context, tenantID uuid.UUID) (*pgxpool.Pool, error)
}
```

Implementation: `sync.RWMutex`-protected `map[uuid.UUID]*pgxpool.Pool`. On service startup, load all `status=active` tenants from control-plane DB and populate the registry. New tenants are added to the registry when provisioning succeeds (Step 4 above).

Lazy pool initialization: if a tenant is in the DB but not in the in-memory registry, create the pool on first access and register it. This handles service restarts where the registry is rebuilt without re-provisioning.

---

## Pattern 5: Coordinated Migration Strategy

**YAGNI Gate Result:**
- Q1: YES — all tenant databases must be migrated when a new migration is deployed (DLF-FND-04)
- Q2: YES — migrations are part of the deployment lifecycle
- Q3: NO — running migrations manually per-tenant is unscalable

**Verdict:** RECOMMENDED — sequential migration with per-tenant rollback

```go
// app/migration_service.go
func (s *MigrationService) RunMigrations(ctx context.Context, targetVersion string) error {
    tenants, err := s.repo.ListActive(ctx)
    if err != nil {
        return fmt.Errorf("list active tenants: %w", err)
    }
    var failed []uuid.UUID
    for _, tenant := range tenants {
        if err := s.dbProvisioner.MigrateToVersion(ctx, tenant, targetVersion); err != nil {
            // Log and continue — do NOT stop all migrations on one failure
            s.logger.Error("migration failed", "tenant_id", tenant.ID, "error", err)
            failed = append(failed, tenant.ID)
            continue
        }
        s.repo.UpdateMigrationVersion(ctx, tenant.ID, targetVersion)
    }
    if len(failed) > 0 {
        return fmt.Errorf("migration failed for %d tenants: %v", len(failed), failed)
    }
    return nil
}
```

Migration tool: `golang-migrate`. Migration version tracked in `Tenant.migration_version`. Publish `tenant.{tid}.tenant.migration.completed` per tenant after success.

---

## Tenant State Machine

```
Tenant status transitions:
  provisioning → active       (on successful provisioning)
  provisioning → failed       (on any provisioning step failure)
  active       → suspended    (on admin suspension)
  suspended    → active       (on admin reactivation — not in current scope)
  failed       → provisioning (on retry — not in current scope)
```

INV-11: No partial tenants — if provisioning fails at any step, status is set to `failed` and all created resources are cleaned up.

---

## Error Handling

```go
var (
    ErrTenantNotFound        = apperr.New(apperr.ErrNotFound, "tenant not found")
    ErrTenantAlreadyExists   = apperr.New(apperr.ErrConflict, "tenant with this name already exists")
    ErrTenantNotActive       = apperr.New(apperr.ErrForbidden, "tenant is not active")
    ErrProvisioningFailed    = apperr.New(apperr.ErrInternal, "tenant provisioning failed")
    ErrMigrationFailed       = apperr.New(apperr.ErrInternal, "database migration failed")
    ErrPoolRegistrationFailed = apperr.New(apperr.ErrInternal, "failed to register connection pool")
    ErrPoolNotFound          = apperr.New(apperr.ErrNotFound, "no connection pool for tenant — not provisioned?")
)
```

---

## NATS Integration

**Request-reply subjects served:**
- `tenant.resolve` — given a tenant identifier, returns DB connection info (host, port, db_name, credentials). Called by API Gateway before any backend request. NOTE: no `tenant.{tid}` prefix — this is the pre-tenant-context bootstrap call.
- `tenant.{tid}.tenant.status` — returns current tenant status

**Events published (via outbox — CRITICAL):**
- `tenant.{tid}.tenant.registered`
- `tenant.{tid}.tenant.provisioned` — consumed by ALL services for seeding
- `tenant.{tid}.tenant.suspended`
- `tenant.{tid}.tenant.migration.completed`

**Events consumed:** NONE — tenant-service is an event producer, not a consumer.

---

## Anti-Patterns to Avoid

- Do NOT use database-per-tenant for the control-plane — tenant-service is the ONLY exception to that rule
- Do NOT inline publish `tenant.provisioned` — the outbox is mandatory here; losing this event breaks all other services for a new tenant
- Do NOT provision databases inside a PostgreSQL transaction — DDL (`CREATE DATABASE`) is not transactional in PostgreSQL; use compensating actions instead
- Do NOT share the control-plane database pool with other services — tenant-service owns this connection
- Do NOT create a new pgxpool.Pool on every `tenant.resolve` request — use the pool registry
- Do NOT forget to reload the pool registry on startup — a restarted service must rebuild from control-plane DB
