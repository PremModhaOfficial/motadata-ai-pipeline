---
name: pg-tenant-provisioning
description: >
  Tenant schema provisioning and lifecycle management for PostgreSQL 18
  schema-per-tenant SaaS platform. Covers: tenant schema naming convention
  (t_{8hex}), management schema (_mgmt) and tenant_registry table,
  ProvisionTenantSchema() (CREATE SCHEMA + run migrations + register),
  schemaForTenant() helper, DeprovisionTenantSchema() (DROP SCHEMA CASCADE
  + archive registry), and applyMigrationsToSchema() with :schema placeholder
  substitution. No FK constraints in registry. Shared pgxpool.
  Use this skill when onboarding or offboarding a tenant.
  Keywords: tenant provisioning, schema-per-tenant, CREATE SCHEMA,
  DROP SCHEMA, tenant_registry, _mgmt, onboarding, offboarding,
  PostgreSQL 18, shared pool, Go.
---

> **SCOPE: DAL SERVICE ONLY** — These patterns run INSIDE the `data-access-layer` service.
> Entity services NEVER use pgxpool, AcquireForTenant, or execute SQL directly.
> Entity services use the `/dal-service-patterns` skill to communicate with DAL via NATS.
> If you are implementing an entity service (identity, incident-core, etc.), STOP and use `/dal-service-patterns` instead.

## When to Activate
- Implementing tenant onboarding (new customer signup)
- Implementing tenant offboarding / deprovisioning
- Designing or migrating the `_mgmt.tenant_registry` table
- Writing the `ProvisionTenantSchema` or `DeprovisionTenantSchema` functions

Used by: database-architect, code-generator (DAL service only)

---

## Schema Layout

```
app_itsm_db   (PostgreSQL 18, one database per product/app)
├── _mgmt                  ← management schema
│   └── tenant_registry    ← one row per active tenant
├── t_f47ac10b             ← tenant schema (t_ + first 8 hex chars of UUID)
│   ├── incidents
│   ├── users
│   ├── assets
│   └── audit_log
└── t_a1b2c3d4
    └── ...
```

---

## Management Schema: tenant_registry

```sql
-- migrations/_mgmt/000001_create_tenant_registry.up.sql

CREATE SCHEMA IF NOT EXISTS _mgmt;

CREATE TABLE IF NOT EXISTS _mgmt.tenant_registry (
    id              UUID        NOT NULL DEFAULT gen_random_uuid(),
    tenant_name     TEXT        NOT NULL,
    schema_name     TEXT        NOT NULL,   -- e.g. t_f47ac10b
    app_db_name     TEXT        NOT NULL,   -- which app-database
    status          TEXT        NOT NULL DEFAULT 'provisioning'
                    CONSTRAINT chk_registry_status
                    CHECK (status IN ('provisioning','active','suspended','deprovisioning','archived')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT pk_tenant_registry PRIMARY KEY (id)
    -- NO FK constraints
);

CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS uq_tenant_registry_schema
    ON _mgmt.tenant_registry (schema_name);

CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS uq_tenant_registry_name
    ON _mgmt.tenant_registry (tenant_name);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tenant_registry_status
    ON _mgmt.tenant_registry (status);

COMMENT ON TABLE _mgmt.tenant_registry IS
    'Registry of all tenant schemas in this app-database. '
    'schema_name = t_{first_8_hex_of_tenant_uuid}. No FK constraints.';
```

```sql
-- migrations/_mgmt/000001_create_tenant_registry.down.sql
DROP TABLE IF EXISTS _mgmt.tenant_registry;
DROP SCHEMA IF EXISTS _mgmt;
```

---

## schemaForTenant Helper

```go
// internal/provisioning/naming.go
package provisioning

import (
    "strings"
    "github.com/google/uuid"
)

// schemaForTenant returns the deterministic schema name for a tenant UUID.
// e.g. f47ac10b-58cc-4372-a567-0e02b2c3d479 → t_f47ac10b
func schemaForTenant(id uuid.UUID) string {
    hex := strings.ReplaceAll(id.String(), "-", "")
    return "t_" + hex[:8]
}
```

---

## ProvisionTenantSchema

```go
// internal/provisioning/tenant_provisioner.go
package provisioning

import (
    "context"
    "fmt"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5/pgxpool"
)

type Migration struct {
    Name    string
    UpSQL   string
    DownSQL string
}

// ProvisionTenantSchema creates a new tenant schema and runs all migrations.
// pool: shared pool for the app-database.
// migrations: ordered list of Migration structs with :schema placeholder in SQL.
func ProvisionTenantSchema(
    ctx context.Context,
    pool *pgxpool.Pool,
    tenantID uuid.UUID,
    tenantName string,
    appDBName string,
    migrations []Migration,
) error {
    schemaName := schemaForTenant(tenantID)

    // Step 1: Create schema
    if _, err := pool.Exec(ctx,
        fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", schemaName),
    ); err != nil {
        return fmt.Errorf("creating schema %s: %w", schemaName, err)
    }

    // Step 2: Apply all migrations to this schema
    if err := applyMigrationsToSchema(ctx, pool, schemaName, migrations); err != nil {
        return fmt.Errorf("migrating schema %s: %w", schemaName, err)
    }

    // Step 3: Register in _mgmt.tenant_registry
    if _, err := pool.Exec(ctx, `
        INSERT INTO _mgmt.tenant_registry
            (id, tenant_name, schema_name, app_db_name, status)
        VALUES ($1, $2, $3, $4, 'active')`,
        tenantID, tenantName, schemaName, appDBName,
    ); err != nil {
        return fmt.Errorf("registering tenant %s in registry: %w", tenantID, err)
    }

    return nil
}
```

---

## applyMigrationsToSchema

```go
// applyMigrationsToSchema substitutes :schema placeholder and runs each migration.
func applyMigrationsToSchema(
    ctx context.Context,
    pool *pgxpool.Pool,
    schemaName string,
    migrations []Migration,
) error {
    conn, err := pool.Acquire(ctx)
    if err != nil {
        return fmt.Errorf("acquiring connection for migration: %w", err)
    }
    defer conn.Release()

    // Set search_path before running migrations
    if _, err := conn.Exec(ctx,
        fmt.Sprintf("SET search_path = %s", schemaName),
    ); err != nil {
        return fmt.Errorf("setting search_path: %w", err)
    }

    for _, m := range migrations {
        sql := strings.ReplaceAll(m.UpSQL, ":schema", schemaName)
        if _, err := conn.Exec(ctx, sql); err != nil {
            return fmt.Errorf("applying migration %q to schema %s: %w", m.Name, schemaName, err)
        }
    }
    return nil
}
```

---

## DeprovisionTenantSchema

```go
// DeprovisionTenantSchema marks a tenant as deprovisioning, drops the schema,
// and archives the registry entry.
func DeprovisionTenantSchema(
    ctx context.Context,
    pool *pgxpool.Pool,
    tenantID uuid.UUID,
) error {
    schemaName := schemaForTenant(tenantID)

    // Step 1: Mark as deprovisioning (prevents new connections / migrations)
    if _, err := pool.Exec(ctx, `
        UPDATE _mgmt.tenant_registry
        SET status = 'deprovisioning', updated_at = now()
        WHERE id = $1`, tenantID,
    ); err != nil {
        return fmt.Errorf("marking tenant deprovisioning: %w", err)
    }

    // Step 2: Take backup before dropping (pg_dump or RDS snapshot)
    // Backup implementation depends on infrastructure — not shown here.

    // Step 3: Drop schema and all contained tables
    if _, err := pool.Exec(ctx,
        fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", schemaName),
    ); err != nil {
        return fmt.Errorf("dropping schema %s: %w", schemaName, err)
    }

    // Step 4: Archive registry entry
    if _, err := pool.Exec(ctx, `
        UPDATE _mgmt.tenant_registry
        SET status = 'archived', updated_at = now()
        WHERE id = $1`, tenantID,
    ); err != nil {
        return fmt.Errorf("archiving tenant registry for %s: %w", tenantID, err)
    }

    return nil
}
```

---

## Status Lifecycle

```
provisioning → active → suspended → deprovisioning → archived
                   ↑___________|
              (reactivation)
```

Only `active` tenants are included in migration runs and query routing.

---

## Common Mistakes

1. **Not setting `search_path` before running migrations** — migrations land in the wrong schema.
2. **Using `DROP SCHEMA` without `CASCADE`** — fails if tables exist inside the schema.
3. **Skipping the `deprovisioning` status step** — allows in-flight requests to write to a schema being dropped.
4. **Not archiving the registry entry after drop** — registry becomes inconsistent; migration runner may attempt to run against the dropped schema.
5. **Hard-coding schema name instead of `schemaForTenant()`** — schema names must be deterministic from tenant UUID.
6. **Adding FK constraints to `tenant_registry`** — forbidden platform-wide; no FK constraints anywhere.
