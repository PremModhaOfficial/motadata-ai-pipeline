---
name: cross-service-migration-coordination
description: >
  Cross-service migration coordination patterns for database-per-tenant
  architecture where multiple services share a tenant database. Covers
  table name prefixing to avoid collisions, per-service migration tracking
  tables, outbox table namespacing, migration execution ordering, and
  conflict detection.
  Keywords: migration, outbox, table collision, schema_migrations,
  database-per-tenant, golang-migrate, cross-service, namespace, prefix.
---

# Cross-Service Migration Coordination

In the database-per-tenant model, ALL services run migrations against the
same tenant database. This creates collision risks that must be managed.

## When to Activate
- When generating SQL migration files
- When designing outbox/audit tables shared across services
- When configuring golang-migrate for multi-service execution
- When reviewing migrations for cross-service conflicts
- Used by: migration-generator, data-model-designer, simulated-dba, deployment-generator

## Problem: Shared Database, Independent Migrations

```
Tenant Database "tenant_abc"
  ├── identity-service migrations (schema_migrations version = 11)
  ├── access-control-service migrations (schema_migrations version = 8)
  ├── org-structure-service migrations (schema_migrations version = 5)
  ├── notification-service migrations (schema_migrations version = 7)
  ├── account-service migrations (schema_migrations version = 4)
  └── tenant-service migrations (schema_migrations version = 6)
```

**Two collision types:**

### 1. Migration Tracking Table Collision

golang-migrate uses a `schema_migrations` table by default. If Service A
sets version to 11 and Service B expects version 8, Service B fails with
a dirty state error.

**Fix**: Each service uses a dedicated tracking table:

```bash
# golang-migrate CLI
migrate -source file://migrations \
  -database "postgres://...?x-migrations-table=schema_migrations_identity" \
  up

# Go code
import "github.com/golang-migrate/migrate/v4/database/postgres"

config := &postgres.Config{
    MigrationsTable: "schema_migrations_identity",
}
```

### 2. Table Name Collision

Multiple services independently create tables with the same name.
The most common offender is `outbox_events` — every service needs an
outbox table for the transactional outbox pattern.

**Fix**: Prefix all tables with service name (or abbreviation):

```sql
-- identity-service: 000011_create_outbox_events.up.sql
CREATE TABLE identity_outbox_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_type VARCHAR(100) NOT NULL,
    aggregate_id UUID NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ
);
CREATE INDEX idx_identity_outbox_unpublished
    ON identity_outbox_events (created_at)
    WHERE published_at IS NULL;

-- access-control-service: 000006_create_outbox_events.up.sql
CREATE TABLE access_ctrl_outbox_events (
    -- same schema, different table name
);
```

## Table Naming Convention

| Service | Prefix | Example Tables |
|---------|--------|----------------|
| identity-service | `identity_` | `identity_outbox_events`, `identity_audit_log` |
| access-control-service | `access_ctrl_` | `access_ctrl_outbox_events` |
| org-structure-service | `org_` | `org_outbox_events` |
| notification-service | `notif_` | `notif_outbox_events` |
| account-service | `account_` | `account_outbox_events` |
| tenant-service | `tenant_` | `tenant_outbox_events` |

**Exception**: Domain-specific tables that are clearly unique to one service
(e.g., `users`, `roles`, `departments`) do NOT need prefixing if there's
no risk of collision. Use prefixing for generic table names:
- `outbox_events` → prefix required
- `audit_log` → prefix required
- `users` → no prefix needed (only identity-service has users)

## Migration Execution Order

Services should be migrated in dependency order:

```
1. tenant-service    (control-plane: tenant registry, no domain tables in tenant DB)
2. identity-service  (users, groups — no dependencies on other services)
3. access-control-service (roles, permissions — may reference user IDs)
4. org-structure-service (departments — may reference user IDs)
5. account-service   (branding — no cross-service FK)
6. notification-service (templates, channels — no cross-service FK)
```

## Pre-Generation Collision Check

Before generating migrations for a service, the migration-generator MUST:

1. **List all existing migration files** across all services:
   ```bash
   find src/services/*/migrations -name "*.up.sql" -type f
   ```

2. **Extract all CREATE TABLE statements**:
   ```bash
   grep -h "CREATE TABLE" src/services/*/migrations/*.up.sql | sort
   ```

3. **Check for duplicates**: If a table name you are about to create already
   exists in another service's migrations, you MUST prefix it.

4. **Document in context summary**: List any tables that are shared or could
   potentially collide, and the prefixing strategy used.

## Migration Runner Script

The deployment `scripts/docker/migrate.sh` must:

```bash
#!/usr/bin/env bash
set -euo pipefail

SERVICES="tenant-service identity-service access-control-service org-structure-service account-service notification-service"

for SERVICE in $SERVICES; do
    SHORT_NAME=$(echo "$SERVICE" | sed 's/-service//')
    echo "=== Migrating $SERVICE ==="
    migrate \
        -source "file:///app/services/${SERVICE}/migrations" \
        -database "${DATABASE_URL}?x-migrations-table=schema_migrations_${SHORT_NAME}" \
        up || {
            echo "WARN: Migration for $SERVICE had issues, attempting force"
            # Get current dirty version and force it
            migrate \
                -source "file:///app/services/${SERVICE}/migrations" \
                -database "${DATABASE_URL}?x-migrations-table=schema_migrations_${SHORT_NAME}" \
                force $(migrate ... version 2>&1 | grep -oP '\d+') 2>/dev/null || true
            # Retry
            migrate \
                -source "file:///app/services/${SERVICE}/migrations" \
                -database "${DATABASE_URL}?x-migrations-table=schema_migrations_${SHORT_NAME}" \
                up
        }
done
```

## Checklist

Before marking migrations complete:
1. [ ] Every service uses `schema_migrations_<service>` tracking table
2. [ ] No duplicate table names across services (grep check)
3. [ ] Outbox tables are prefixed with service name
4. [ ] Migration runner executes in dependency order
5. [ ] All UP migrations have matching DOWN migrations
6. [ ] DOWN migrations drop tables with correct prefixed names
