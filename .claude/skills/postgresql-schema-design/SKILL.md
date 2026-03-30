 ---
name: postgresql-schema-design
description: >
  PostgreSQL 18 schema design patterns for multi-tenant microservice
  platforms. Defines standard table template with id, timestamps,
  soft delete, and optimistic locking. Covers data type
  selection (UUID v7 for primary keys, TIMESTAMPTZ not TIMESTAMP, JSONB
  for flexible fields), indexing strategy (B-tree for equality/range
  lookups, GIN for JSONB and tsvector full-text search, partial indexes
  for soft-delete filtering), table partitioning criteria, COMMENT ON
  conventions for documentation, and snake_case naming conventions.
  Targets PostgreSQL 18 on AWS Aurora with schema-per-tenant isolation
  and tenant-aware connection routing. Keywords: PostgreSQL, schema
  design, migration, UUID, JSONB, GIN index, B-tree, partitioning,
  schema-per-tenant, multi-tenant, soft delete, optimistic lock.
---

> **DEPRECATED** — Superseded by `pg-schema-conventions` and `pg-table-template`.
> Those skills define the authoritative naming, type, and constraint rules for PostgreSQL 18.

> **PLATFORM OVERRIDE**: This platform does NOT use FOREIGN KEY constraints.
> All `_id` columns are plain UUID columns with no REFERENCES clause.
> Referential integrity is enforced at runtime by DAL.
> See `/pg-schema-conventions` and `/pg-crossjoin-worker` for platform-specific patterns.

## When to Activate

Activate when designing database schemas, writing migrations, choosing data
types, creating indexes, or establishing table conventions for any service.

Used by: database-architect, data-model-designer, simulated-dba.

## Naming Conventions

| Element | Convention | Example |
|---------|-----------|---------|
| Schema | snake_case, bounded context name | `ordering`, `inventory` |
| Table | snake_case, plural nouns | `orders`, `products`, `patients` |
| Column | snake_case, singular nouns | `created_at`, `assignee_id`, `status` |
| Primary key | `id` | `id UUID` |
| Foreign key column | `{referenced_table_singular}_id` | `order_id` |
| Index | `idx_{table}_{columns}` | `idx_orders_status_created` |
| Unique constraint | `uq_{table}_{columns}` | `uq_products_sku` |
| Check constraint | `chk_{table}_{description}` | `chk_orders_status_valid` |
| Foreign key constraint | NOT USED — platform has no FK constraints | `_id` columns are plain UUIDs, DAL enforces referential integrity at runtime |

Rules:
- No abbreviations unless universally understood (`id`, `url`, `ip`).
- Boolean columns use `is_` or `has_` prefix: `is_deleted`, `has_attachments`.
- Timestamp columns use `_at` suffix: `created_at`, `completed_at`.

## Standard Table Template

Every table in the platform follows this base structure.

```sql
-- GOOD: Standard table template
CREATE TABLE ordering.orders (
    -- Primary key: UUID v7 (time-sortable)
    id              UUID        NOT NULL DEFAULT gen_random_uuid(),

    -- Domain-specific columns (no tenant_id -- schema-per-tenant isolation)
    title           TEXT        NOT NULL,
    description     TEXT,
    status          TEXT        NOT NULL DEFAULT 'pending',
    priority        TEXT        NOT NULL DEFAULT 'medium',
    assignee_id     UUID,

    -- Flexible fields for tenant-specific customization
    custom_fields   JSONB       NOT NULL DEFAULT '{}',

    -- Audit timestamps: TIMESTAMPTZ, never TIMESTAMP
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- Audit actors: who created/modified the record
    created_by      UUID        NOT NULL,
    updated_by      UUID        NOT NULL,

    -- Soft delete
    is_deleted      BOOLEAN     NOT NULL DEFAULT false,
    deleted_at      TIMESTAMPTZ,

    -- Optimistic locking
    version         INTEGER     NOT NULL DEFAULT 1,

    -- Constraints
    CONSTRAINT pk_orders PRIMARY KEY (id),
    CONSTRAINT chk_orders_priority_valid
        CHECK (priority IN ('critical', 'high', 'medium', 'low')),
    CONSTRAINT chk_orders_status_valid
        CHECK (status IN ('pending', 'processing', 'shipped', 'delivered', 'cancelled'))
);

-- Table documentation
COMMENT ON TABLE ordering.orders IS
    'Core order entity. Adapt status and priority enums to your domain. '
    'Lives in a per-tenant database (no tenant_id column needed).';
COMMENT ON COLUMN ordering.orders.custom_fields IS
    'Tenant-specific custom fields stored as JSONB. '
    'Schema validated at application layer.';
COMMENT ON COLUMN ordering.orders.version IS
    'Optimistic locking version. Incremented on every update. '
    'Client must send current version; update rejected on mismatch.';
```

### BAD: Missing Standard Columns

```sql
-- BAD: TIMESTAMP not TIMESTAMPTZ, no soft delete, no version, SERIAL instead of UUID
CREATE TABLE orders (
    id          SERIAL PRIMARY KEY,
    title       VARCHAR(255),
    created_at  TIMESTAMP DEFAULT now()
);
```

## Data Type Selection Guide

| Use Case | Type | Rationale |
|----------|------|-----------|
| Primary keys | `UUID` | Globally unique, no sequence bottleneck, safe for distributed systems |
| Tenant ID (Go struct only) | `uuid.UUID` | In Go structs for routing, NOT in per-tenant DB tables |
| Short text (names, titles) | `TEXT` with CHECK | TEXT is as fast as VARCHAR in PostgreSQL; CHECK enforces length |
| Long text (descriptions) | `TEXT` | No arbitrary length limit |
| Enum-like values | `TEXT` with CHECK | Avoids ALTER TYPE for enum changes; CHECK is easy to modify |
| Timestamps | `TIMESTAMPTZ` | NEVER use TIMESTAMP; it loses timezone context |
| Money/currency | `NUMERIC(19,4)` | Exact decimal arithmetic; never use FLOAT |
| Flexible fields | `JSONB` | Supports indexing, tenant-specific customization |
| Boolean flags | `BOOLEAN NOT NULL DEFAULT false` | Explicit default prevents NULL ambiguity |
| Counters | `INTEGER` or `BIGINT` | Use BIGINT for counters that may exceed 2B |
| IP addresses | `INET` | Native type with validation and operators |
| Tags/labels | `TEXT[]` | Array type with GIN index support |
| Full-text search | `TSVECTOR` (generated column) | Automatic from source columns |

### Types to NEVER Use

| Avoid | Use Instead | Reason |
|-------|-------------|--------|
| `SERIAL` / `BIGSERIAL` | `UUID` | Sequence is a bottleneck, leaks creation order |
| `TIMESTAMP` | `TIMESTAMPTZ` | Silent timezone bugs |
| `VARCHAR(n)` | `TEXT` + CHECK | No performance difference in PostgreSQL |
| `FLOAT` / `DOUBLE` | `NUMERIC` | Rounding errors for financial data |
| `ENUM` type | `TEXT` + CHECK | Adding enum values requires ALTER TYPE + migration |
| `JSON` | `JSONB` | JSONB is binary, indexable, and faster |

## Indexing Strategy

### B-tree Indexes (Default)

Use for equality lookups, range scans, and ORDER BY.

```sql
-- GOOD: Composite index for the most common query pattern
-- "List active orders sorted by creation date" (per-tenant DB, no tenant_id needed)
CREATE INDEX idx_orders_status_created
    ON ordering.orders (status, created_at DESC)
    WHERE is_deleted = false;

-- GOOD: Reference column index (needed for DAL cross-join batch queries)
-- No FOREIGN KEY constraint exists — but indexes on _id columns are essential
CREATE INDEX idx_line_items_order_id
    ON ordering.line_items (order_id);
```

### GIN Indexes

Use for JSONB containment, array overlap, and full-text search.

```sql
-- GOOD: GIN index for JSONB custom field queries
CREATE INDEX idx_orders_custom_fields
    ON ordering.orders
    USING GIN (custom_fields jsonb_path_ops)
    WHERE is_deleted = false;

-- GOOD: GIN index for full-text search
ALTER TABLE ordering.orders
    ADD COLUMN search_vector TSVECTOR
    GENERATED ALWAYS AS (
        setweight(to_tsvector('english', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(description, '')), 'B')
    ) STORED;

CREATE INDEX idx_orders_search
    ON ordering.orders
    USING GIN (search_vector)
    WHERE is_deleted = false;
```

### Partial Indexes for Soft Delete

Every query-supporting index must include `WHERE is_deleted = false` to
exclude soft-deleted rows from the index, keeping it compact.

```sql
-- GOOD: Partial index excludes soft-deleted rows
CREATE INDEX idx_orders_priority
    ON ordering.orders (priority)
    WHERE is_deleted = false;

-- BAD: Full index includes soft-deleted rows, wastes space
CREATE INDEX idx_orders_priority
    ON ordering.orders (priority);
```

### Index Rules

1. Per-tenant databases do NOT need `tenant_id` indexes (isolation is at DB level).
2. Every reference `_id` column has an index (no FK constraints exist, but indexes are needed for cross-join batch queries).
3. Use partial indexes with `WHERE is_deleted = false` everywhere.
4. GIN indexes for any JSONB column that participates in WHERE clauses.
5. No more than 6 indexes per table without DBA review.
6. Use `CONCURRENTLY` for all index creation in migrations.

## Table Partitioning Criteria

Partition a table when ANY of these apply:

| Criterion | Threshold |
|-----------|-----------|
| Row count | > 50 million rows |
| Table size | > 50 GB |
| Maintenance burden | VACUUM takes > 30 minutes |
| Query pattern | Always filters by partition key |

### Partitioning Strategy

```sql
-- GOOD: Range partitioning by created_at for audit logs
CREATE TABLE audit_logs (
    id          UUID        NOT NULL DEFAULT gen_random_uuid(),
    action      TEXT        NOT NULL,
    actor_id    UUID        NOT NULL,
    payload     JSONB       NOT NULL DEFAULT '{}',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT pk_audit_logs PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

-- Monthly partitions
CREATE TABLE audit_logs_2026_01
    PARTITION OF audit_logs
    FOR VALUES FROM ('2026-01-01') TO ('2026-02-01');

CREATE TABLE audit_logs_2026_02
    PARTITION OF audit_logs
    FOR VALUES FROM ('2026-02-01') TO ('2026-03-01');
```

In the schema-per-tenant model, partition by `created_at` (time range)
for high-volume tables like audit logs within each tenant's database.

## COMMENT ON Conventions

Every table, every non-obvious column, and every constraint must have a
COMMENT.

```sql
-- GOOD: Comprehensive comments
COMMENT ON TABLE ordering.shipping_policies IS
    'Defines shipping rules and delivery time targets per region. '
    'Each tenant can have multiple policies; one is marked as default.';

COMMENT ON COLUMN ordering.shipping_policies.delivery_days IS
    'Maximum allowed business days from order placement to delivery. '
    'Null means no delivery time target for this policy.';

COMMENT ON INDEX ordering.idx_shipping_policies_tenant_default IS
    'Supports lookup of the default shipping policy for a tenant. '
    'Partial index ensures only active (non-deleted) policies are matched.';
```

## Optimistic Locking Pattern

```sql
-- GOOD: Update with optimistic locking
UPDATE ordering.orders
SET
    status     = $1,
    updated_at = now(),
    version    = version + 1
WHERE
    id         = $2
    AND version   = $3
    AND is_deleted = false;
-- If rows_affected = 0, entity does not exist, is deleted, or version changed (conflict).
-- Tenant isolation is handled at the database connection level (per-tenant DB).
```

```go
// GOOD: Go code checking optimistic lock result
result, err := db.ExecContext(ctx, updateSQL, status, entityID, expectedVersion)
if err != nil {
    return fmt.Errorf("update entity: %w", err)
}
rowsAffected, err := result.RowsAffected()
if err != nil {
    return fmt.Errorf("rows affected: %w", err)
}
if rowsAffected == 0 {
    return ErrOptimisticLockConflict
}
```

```go
// BAD: Update without version check -- lost updates possible
result, err := db.ExecContext(ctx, "UPDATE orders SET status = $1 WHERE id = $2", status, id)
```

## Examples

### GOOD: Migration File with Safe Index Creation

```sql
-- migrations/20260309_001_create_orders.up.sql

BEGIN;

CREATE SCHEMA IF NOT EXISTS ordering;

CREATE TABLE ordering.orders (
    id              UUID        NOT NULL DEFAULT gen_random_uuid(),
    title           TEXT        NOT NULL
                    CONSTRAINT chk_orders_title_length CHECK (char_length(title) <= 500),
    description     TEXT,
    status          TEXT        NOT NULL DEFAULT 'pending'
                    CONSTRAINT chk_orders_status_valid
                    CHECK (status IN ('pending','processing','shipped','delivered','cancelled')),
    priority        TEXT        NOT NULL DEFAULT 'medium'
                    CONSTRAINT chk_orders_priority_valid
                    CHECK (priority IN ('critical','high','medium','low')),
    assignee_id     UUID,
    custom_fields   JSONB       NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      UUID        NOT NULL,
    updated_by      UUID        NOT NULL,
    is_deleted      BOOLEAN     NOT NULL DEFAULT false,
    deleted_at      TIMESTAMPTZ,
    version         INTEGER     NOT NULL DEFAULT 1,
    CONSTRAINT pk_orders PRIMARY KEY (id)
);

COMMENT ON TABLE ordering.orders IS 'Core order entity. Per-tenant DB -- no tenant_id column needed.';

COMMIT;

-- Indexes created CONCURRENTLY (outside transaction)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_orders_status_created
    ON ordering.orders (status, created_at DESC)
    WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_orders_assignee
    ON ordering.orders (assignee_id)
    WHERE is_deleted = false AND assignee_id IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_orders_custom_fields
    ON ordering.orders USING GIN (custom_fields jsonb_path_ops)
    WHERE is_deleted = false;
```

### BAD: Non-Concurrent Index in Transaction

```sql
-- BAD: CREATE INDEX inside transaction locks the table
BEGIN;
CREATE TABLE ordering.orders (...);
CREATE INDEX idx_orders_status ON ordering.orders (status);
COMMIT;
```

### GOOD: Soft Delete Query Pattern

```sql
-- GOOD: Always filter out soft-deleted rows
-- Per-tenant database: no tenant_id filter needed (connection is tenant-specific)
SELECT id, title, status, priority, created_at
FROM ordering.orders
WHERE is_deleted = false
  AND status = 'pending'
ORDER BY created_at DESC
LIMIT 25;
```

### BAD: Missing Soft Delete Filter

```sql
-- BAD: No soft delete filter, SELECT * instead of named columns
SELECT * FROM ordering.orders WHERE status = 'pending';
```

## Common Mistakes

1. **Using TIMESTAMP instead of TIMESTAMPTZ.** PostgreSQL TIMESTAMP stores
   no timezone information. When the application server timezone changes,
   all timestamps silently shift. Always use TIMESTAMPTZ.

2. **Forgetting indexes on reference (`_id`) columns.** PostgreSQL does NOT
   automatically create indexes on `_id` columns. Without them, DAL cross-join
   batch queries (`WHERE id = ANY($1)`) cause sequential scans, leading to
   slow resolution and timeouts. Note: this platform has NO FOREIGN KEY
   constraints — but indexes on `_id` columns are still essential for performance.

3. **Creating indexes inside transactions.** `CREATE INDEX` acquires a
   SHARE lock on the table, blocking all writes for the duration. Use
   `CREATE INDEX CONCURRENTLY` outside the transaction block.

4. **Creating per-tenant connection pools.** Use one shared `pgxpool.Pool` per
   app-database. Tenant isolation is via `SET search_path` on each acquired
   connection (`AcquireForTenant()`), not separate pools per tenant.

5. **Using SERIAL for primary keys.** SERIAL creates a sequence that is
   a single point of contention in high-write scenarios and exposes
   creation order. Use UUID (v7 for time-sortability).

6. **Storing enums as PostgreSQL ENUM type.** Adding a value to an ENUM
   requires `ALTER TYPE`, which takes an ACCESS EXCLUSIVE lock. Use
   `TEXT` with a `CHECK` constraint instead -- the CHECK can be dropped
   and re-added without locking.

7. **Skipping COMMENT ON.** Schemas without comments become tribal
   knowledge. Every table and non-obvious column must have a COMMENT
   explaining its purpose and constraints.
