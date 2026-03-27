---
name: postgresql-rls-migration
description: Provides tenant database provisioning and migration patterns for multi-tenant data isolation using a schema-per-tenant model. Covers tenant database creation, golang-migrate file naming conventions, running migrations across all tenant databases, tenant onboarding/offboarding database lifecycle, connection pool management per tenant, zero-downtime migration strategies, rollback procedures, and audit trigger functions. Use when writing SQL migrations, designing tenant database provisioning, or implementing tenant isolation at the database layer.
---

# Tenant Database Provisioning & Migration Patterns

> **DEPRECATED** — Superseded by `pg-migrations` and `pg-tenant-provisioning`.
> This skill incorrectly describes database-per-tenant. The platform uses schema-per-tenant
> (`t_{8hex}` schemas inside a shared app-database). See `pg-tenant-provisioning` for correct patterns.

Standardizes how all microservices implement tenant data isolation via schema-per-tenant and manage schema changes through versioned migrations applied across all tenant databases.

## When to Activate
- When writing SQL migration files for a new or existing table
- When designing tenant database provisioning for onboarding/offboarding
- When planning zero-downtime schema changes across tenant databases
- When implementing audit triggers for SOC2/GDPR compliance
- When defining rollback procedures for failed migrations
- When managing connection pools for multiple tenant databases
- Used by: data-model-designer, simulated-dba

## Schema-Per-Tenant Isolation Model

Every tenant gets its own PostgreSQL database. Tenant isolation is enforced at the database level -- there is no possibility of cross-tenant data leakage because each tenant's data lives in a physically separate database.

### Tenant Database Naming Convention

```
tenant_<short_uuid>_db
```

Example: `tenant_f47ac10b_db`

### Tenant Registry (Management Database)

A shared management database stores the tenant registry and connection metadata:

```sql
-- 000001_create_tenant_registry.up.sql (management database)
CREATE TABLE tenant_registry (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_name     TEXT NOT NULL,
    database_name   TEXT NOT NULL UNIQUE,
    database_host   TEXT NOT NULL DEFAULT 'localhost',
    database_port   INT NOT NULL DEFAULT 5432,
    status          VARCHAR(20) NOT NULL DEFAULT 'provisioning'
        CHECK (status IN ('provisioning', 'active', 'suspended', 'deprovisioning', 'archived')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tenant_registry_status ON tenant_registry (status);
CREATE UNIQUE INDEX idx_tenant_registry_name ON tenant_registry (tenant_name);
```

```sql
-- 000001_create_tenant_registry.down.sql
DROP TABLE IF EXISTS tenant_registry;
```

## Tenant Onboarding: Database Provisioning

### Step 1: Create the Tenant Database

```sql
-- Executed against the management database by the provisioning service.
-- Cannot be parameterized -- use safe string formatting with validated tenant ID.
CREATE DATABASE tenant_f47ac10b_db
    OWNER app_user
    ENCODING 'UTF8'
    LC_COLLATE 'en_US.utf8'
    LC_CTYPE 'en_US.utf8';
```

### Step 2: Run Migrations on the New Database

```go
// internal/provisioning/tenant_provisioner.go
package provisioning

import (
	"context"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
)

// ProvisionTenantDB creates a new tenant database and runs all migrations.
func ProvisionTenantDB(ctx context.Context, mgmtPool *pgxpool.Pool, tenantID uuid.UUID) error {
	dbName := fmt.Sprintf("tenant_%s_db", tenantID.String()[:8])

	// Create the database (must use management connection, not inside a transaction)
	if _, err := mgmtPool.Exec(ctx,
		fmt.Sprintf("CREATE DATABASE %s OWNER app_user ENCODING 'UTF8'", sanitizeDBName(dbName)),
	); err != nil {
		return fmt.Errorf("creating tenant database %s: %w", dbName, err)
	}

	// Run migrations against the new tenant database
	connStr := fmt.Sprintf("postgres://app_user:password@localhost:5432/%s?sslmode=disable", dbName)
	m, err := migrate.New("file://migrations", connStr)
	if err != nil {
		return fmt.Errorf("initializing migrations for %s: %w", dbName, err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("running migrations for %s: %w", dbName, err)
	}

	// Register in tenant registry
	if _, err := mgmtPool.Exec(ctx,
		`INSERT INTO tenant_registry (id, tenant_name, database_name, status)
		 VALUES ($1, $2, $3, 'active')`,
		tenantID, dbName, dbName,
	); err != nil {
		return fmt.Errorf("registering tenant %s: %w", tenantID, err)
	}

	return nil
}
```

### Step 3: Tenant-Aware Connection Routing in Go

```go
// internal/adapters/outbound/postgres/tenant_router.go
package postgres

import (
	"context"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/google/uuid"
)

// TenantRouter manages per-tenant database connection pools.
type TenantRouter struct {
	mu       sync.RWMutex
	pools    map[uuid.UUID]*pgxpool.Pool
	registry TenantRegistry
}

// NewTenantRouter creates a new tenant-aware connection router.
func NewTenantRouter(registry TenantRegistry) *TenantRouter {
	return &TenantRouter{
		pools:    make(map[uuid.UUID]*pgxpool.Pool),
		registry: registry,
	}
}

// GetPool returns the connection pool for the given tenant.
// Creates a new pool on first access (lazy initialization).
func (r *TenantRouter) GetPool(ctx context.Context, tenantID uuid.UUID) (*pgxpool.Pool, error) {
	r.mu.RLock()
	pool, ok := r.pools[tenantID]
	r.mu.RUnlock()
	if ok {
		return pool, nil
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Double-check after acquiring write lock
	if pool, ok := r.pools[tenantID]; ok {
		return pool, nil
	}

	connStr, err := r.registry.GetConnectionString(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("getting connection string for tenant %s: %w", tenantID, err)
	}

	pool, err = pgxpool.New(ctx, connStr)
	if err != nil {
		return nil, fmt.Errorf("creating pool for tenant %s: %w", tenantID, err)
	}

	r.pools[tenantID] = pool
	return pool, nil
}

// Close closes all tenant connection pools.
func (r *TenantRouter) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, pool := range r.pools {
		pool.Close()
	}
}
```

## Table Migration (No Tenant Column Needed)

Since each schema is single-tenant (`t_{8hex}`), tables do NOT need a `tenant_id` column.

```sql
-- 000001_create_orders.up.sql
CREATE TABLE orders (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id UUID NOT NULL,
    description TEXT,
    status      VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'confirmed', 'shipped', 'delivered', 'cancelled')),
    priority    VARCHAR(10) NOT NULL DEFAULT 'medium'
        CHECK (priority IN ('low', 'medium', 'high', 'critical')),
    assignee_id UUID,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes (no tenant_id prefix needed -- single-tenant database)
CREATE INDEX idx_orders_status ON orders (status);
CREATE INDEX idx_orders_created ON orders (created_at DESC);
```

```sql
-- 000001_create_orders.down.sql
DROP TABLE IF EXISTS orders;
```

## golang-migrate File Naming

All services use [golang-migrate](https://github.com/golang-migrate/migrate) with this naming convention:

```
migrations/
├── 000001_create_orders.up.sql
├── 000001_create_orders.down.sql
├── 000002_add_order_tags.up.sql
├── 000002_add_order_tags.down.sql
├── 000003_create_audit_log.up.sql
└── 000003_create_audit_log.down.sql
```

| Rule | Convention |
|------|------------|
| Prefix | 6-digit zero-padded sequence: `000001`, `000002` |
| Name | Snake-case description: `create_orders`, `add_order_tags` |
| Suffix | `.up.sql` for apply, `.down.sql` for rollback |
| Pairing | Every `.up.sql` MUST have a matching `.down.sql` |
| Idempotency | Use `IF NOT EXISTS` / `IF EXISTS` in DDL |
| Transactions | Each migration runs in a single transaction by default |

## Running Migrations Across All Tenant Databases

When deploying schema changes, migrations must be applied to every active tenant database.

```go
// internal/provisioning/migration_runner.go
package provisioning

import (
	"context"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"golang.org/x/sync/errgroup"
	"go.uber.org/zap"
)

// MigrateAllTenants runs pending migrations on all active tenant databases.
func MigrateAllTenants(ctx context.Context, registry TenantRegistry, migrationPath string, concurrency int, logger *zap.Logger) error {
	tenants, err := registry.ListActive(ctx)
	if err != nil {
		return fmt.Errorf("listing active tenants: %w", err)
	}

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(concurrency)

	for _, tenant := range tenants {
		t := tenant
		g.Go(func() error {
			m, err := migrate.New(
				fmt.Sprintf("file://%s", migrationPath),
				t.ConnectionString,
			)
			if err != nil {
				logger.Error("migration init failed", zap.String("tenant", t.ID.String()), zap.Error(err))
				return fmt.Errorf("init migration for tenant %s: %w", t.ID, err)
			}
			defer m.Close()

			if err := m.Up(); err != nil && err != migrate.ErrNoChange {
				logger.Error("migration failed", zap.String("tenant", t.ID.String()), zap.Error(err))
				return fmt.Errorf("migrating tenant %s: %w", t.ID, err)
			}

			logger.Info("migration completed", zap.String("tenant", t.ID.String()))
			return nil
		})
	}

	return g.Wait()
}
```

## Zero-Downtime Migration Strategies

### Adding a Column

```sql
-- 000004_add_order_due_date.up.sql
-- Step 1: Add nullable column (no lock, instant for small/large tables).
ALTER TABLE orders ADD COLUMN due_date TIMESTAMPTZ;

-- Step 2: Backfill in batches (separate migration or background job).
-- This avoids holding a long lock on the table.
```

```sql
-- 000005_backfill_order_due_date.up.sql
-- Backfill in batches of 1000. Run as a background job, not in migration.
UPDATE orders
SET due_date = created_at + INTERVAL '7 days'
WHERE due_date IS NULL
LIMIT 1000;
```

```sql
-- 000006_enforce_order_due_date.up.sql
-- Step 3: After backfill completes, add NOT NULL constraint.
ALTER TABLE orders ALTER COLUMN due_date SET NOT NULL;
ALTER TABLE orders ALTER COLUMN due_date SET DEFAULT NOW() + INTERVAL '7 days';
```

### Renaming a Column (Three-Phase)

| Phase | Migration | Application Change |
|-------|-----------|-------------------|
| 1 | Add new column, backfill, add trigger to sync | Write to both old and new columns |
| 2 | Switch reads to new column | Read from new column only |
| 3 | Drop old column and trigger | Remove old column references |

### Adding an Index Concurrently

```sql
-- 000007_add_order_assignee_index.up.sql
-- CREATE INDEX CONCURRENTLY does not block writes.
-- NOTE: Cannot run inside a transaction. Use golang-migrate's
-- `disable_transaction` directive or run separately.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_orders_assignee
    ON orders (assignee_id);
```

## Rollback Procedures

Every `.down.sql` must cleanly reverse the `.up.sql`.

```sql
-- 000004_add_order_due_date.down.sql
ALTER TABLE orders DROP COLUMN IF EXISTS due_date;
```

### Rollback Checklist

1. Verify the `.down.sql` reverses all DDL in the `.up.sql`
2. Test rollback in a staging environment before production
3. If data was backfilled, decide whether rollback drops the data or preserves it
4. Never roll back a migration that dropped a column in production without a backup
5. Run `SELECT * FROM schema_migrations` to verify the current version after rollback
6. Roll back across all tenant databases (use `MigrateAllTenants` with `m.Down()`)

## Tenant Offboarding: Database Deprovisioning

```go
// DeprovisionTenantDB archives and removes a tenant database.
func DeprovisionTenantDB(ctx context.Context, mgmtPool *pgxpool.Pool, tenantID uuid.UUID) error {
	// Step 1: Mark tenant as deprovisioning
	if _, err := mgmtPool.Exec(ctx,
		`UPDATE tenant_registry SET status = 'deprovisioning', updated_at = NOW() WHERE id = $1`,
		tenantID,
	); err != nil {
		return fmt.Errorf("marking tenant %s for deprovisioning: %w", tenantID, err)
	}

	dbName, err := getDBName(ctx, mgmtPool, tenantID)
	if err != nil {
		return fmt.Errorf("getting db name for tenant %s: %w", tenantID, err)
	}

	// Step 2: Create a backup (pg_dump) before dropping
	// (implementation depends on infrastructure -- could be RDS snapshot, pg_dump, etc.)

	// Step 3: Terminate active connections
	if _, err := mgmtPool.Exec(ctx,
		fmt.Sprintf("SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = '%s'",
			sanitizeDBName(dbName)),
	); err != nil {
		return fmt.Errorf("terminating connections for %s: %w", dbName, err)
	}

	// Step 4: Drop the database
	if _, err := mgmtPool.Exec(ctx,
		fmt.Sprintf("DROP DATABASE IF EXISTS %s", sanitizeDBName(dbName)),
	); err != nil {
		return fmt.Errorf("dropping database %s: %w", dbName, err)
	}

	// Step 5: Mark tenant as archived
	if _, err := mgmtPool.Exec(ctx,
		`UPDATE tenant_registry SET status = 'archived', updated_at = NOW() WHERE id = $1`,
		tenantID,
	); err != nil {
		return fmt.Errorf("archiving tenant %s: %w", tenantID, err)
	}

	return nil
}
```

## Audit Trigger Functions

SOC2 and GDPR compliance require an audit trail for all data mutations. Since each schema is single-tenant, the audit log is per-tenant.

```sql
-- 000003_create_audit_log.up.sql
CREATE TABLE audit_log (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    table_name  VARCHAR(100) NOT NULL,
    record_id   UUID NOT NULL,
    action      VARCHAR(10) NOT NULL CHECK (action IN ('INSERT', 'UPDATE', 'DELETE')),
    old_data    JSONB,
    new_data    JSONB,
    changed_by  UUID,
    changed_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_log_changed ON audit_log (changed_at DESC);
CREATE INDEX idx_audit_log_record ON audit_log (table_name, record_id);

-- Generic audit trigger function.
CREATE OR REPLACE FUNCTION audit_trigger_func()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        INSERT INTO audit_log (table_name, record_id, action, new_data, changed_by)
        VALUES (TG_TABLE_NAME, NEW.id, 'INSERT', to_jsonb(NEW),
                current_setting('app.current_user_id', true)::uuid);
        RETURN NEW;
    ELSIF TG_OP = 'UPDATE' THEN
        INSERT INTO audit_log (table_name, record_id, action, old_data, new_data, changed_by)
        VALUES (TG_TABLE_NAME, NEW.id, 'UPDATE', to_jsonb(OLD), to_jsonb(NEW),
                current_setting('app.current_user_id', true)::uuid);
        RETURN NEW;
    ELSIF TG_OP = 'DELETE' THEN
        INSERT INTO audit_log (table_name, record_id, action, old_data, changed_by)
        VALUES (TG_TABLE_NAME, OLD.id, 'DELETE', to_jsonb(OLD),
                current_setting('app.current_user_id', true)::uuid);
        RETURN OLD;
    END IF;
END;
$$ LANGUAGE plpgsql;
```

### Attaching the Trigger to a Table

```sql
-- 000004_add_orders_audit_trigger.up.sql
CREATE TRIGGER orders_audit
    AFTER INSERT OR UPDATE OR DELETE ON orders
    FOR EACH ROW EXECUTE FUNCTION audit_trigger_func();
```

```sql
-- 000004_add_orders_audit_trigger.down.sql
DROP TRIGGER IF EXISTS orders_audit ON orders;
```

## Examples

### GOOD
```sql
-- Single-tenant database: no tenant_id column needed.
-- Tables are clean domain entities.
-- Isolation is at the database level.
CREATE TABLE products (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL,
    sku         TEXT NOT NULL UNIQUE,
    price       NUMERIC(19,4) NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### BAD
```sql
-- WRONG: Adding tenant_id in schema-per-tenant model.
-- Each schema is single-tenant, so tenant_id is redundant.
CREATE TABLE products (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL,  -- WRONG: unnecessary in schema-per-tenant
    name        TEXT NOT NULL
);
```

## Common Mistakes

1. **Adding tenant_id columns in schema-per-tenant model** -- Each schema is single-tenant. Adding `tenant_id` is redundant and adds unnecessary overhead. Tenant isolation is enforced by `SET search_path` to the correct tenant schema.

2. **Forgetting to run migrations across ALL tenant schemas** -- When deploying a schema change, the migration must be applied to every active tenant schema. Use the `MigrateAllTenantSchemas` function to ensure no schema is missed.

3. **Missing `.down.sql` for a migration** -- Every `.up.sql` must have a corresponding `.down.sql`. Missing rollback files block the ability to revert a broken deployment across all tenant schemas.

4. **Running `CREATE INDEX` without `CONCURRENTLY`** -- A regular `CREATE INDEX` locks the table for writes. Use `CREATE INDEX CONCURRENTLY` for zero-downtime index creation on tables with active traffic.

5. **Not managing tenant connection pool lifecycle** -- Connection pools for inactive or offboarded tenants must be closed and removed from the router to avoid resource leaks. Implement pool eviction for suspended/archived tenants.
