---
name: pg-table-template
description: >
  PostgreSQL 18 standard table DDL template and indexing strategy for
  schema-per-tenant SaaS platform. Covers complete CREATE TABLE pattern
  with all mandatory columns, B-tree composite indexes, GIN indexes for
  JSONB and full-text search, partial indexes with is_deleted filter,
  CONCURRENTLY index creation rules, table partitioning thresholds,
  and the optimistic locking UPDATE pattern.
  No FK constraints. Schema prefix mandatory on all DDL.
  Use after pg-schema-conventions when writing CREATE TABLE or indexes.
  Keywords: CREATE TABLE, index, B-tree, GIN, partial index, CONCURRENTLY,
  partitioning, optimistic locking, soft delete, PostgreSQL 18, schema-per-tenant.
---

> **SCOPE: DAL SERVICE ONLY** — These patterns run INSIDE the `data-access-layer` service.
> Entity services NEVER use pgxpool, AcquireForTenant, or execute SQL directly.
> Entity services use the `/dal-service-patterns` skill to communicate with DAL via NATS.
> If you are implementing an entity service (identity, incident-core, etc.), STOP and use `/dal-service-patterns` instead.

## When to Activate
- Writing a `CREATE TABLE` migration
- Adding or reviewing indexes on any table
- Deciding whether to partition a table
- Implementing optimistic locking UPDATE queries

Used by: database-architect, code-generator (DAL service only)

---

## Standard Table Template

Use this as the base for every new table. Replace `t_f47ac10b` with the
actual tenant schema placeholder `:schema` in migration files.

```sql
CREATE TABLE IF NOT EXISTS :schema.incidents (
    -- Primary key
    id              UUID        NOT NULL DEFAULT gen_random_uuid(),

    -- Domain columns (example: ITSM incident)
    title           TEXT        NOT NULL
                    CONSTRAINT chk_incidents_title_len CHECK (char_length(title) <= 1000),
    description     TEXT,
    status          TEXT        NOT NULL DEFAULT 'open'
                    CONSTRAINT chk_incidents_status_valid
                    CHECK (status IN ('open','in_progress','resolved','closed')),
    priority        TEXT        NOT NULL DEFAULT 'medium'
                    CONSTRAINT chk_incidents_priority_valid
                    CHECK (priority IN ('critical','high','medium','low')),

    -- App-managed references (NO FK constraints)
    assignee_id     UUID,           -- references users.id, enforced by app
    asset_id        UUID,           -- references assets.id, enforced by app

    -- Flexible fields
    custom_fields   JSONB       NOT NULL DEFAULT '{}',

    -- Mandatory audit timestamps
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      UUID        NOT NULL,
    updated_by      UUID        NOT NULL,

    -- Soft delete
    is_deleted      BOOLEAN     NOT NULL DEFAULT false,
    deleted_at      TIMESTAMPTZ,

    -- Optimistic locking
    version         INTEGER     NOT NULL DEFAULT 1,

    CONSTRAINT pk_incidents PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.incidents IS
    'ITSM incident entity. Schema-per-tenant. '
    'No FK constraints — app enforces referential integrity at runtime.';
COMMENT ON COLUMN :schema.incidents.assignee_id IS
    'UUID ref to users.id. No FK. App resolves via cross-join worker pool.';
COMMENT ON COLUMN :schema.incidents.version IS
    'Optimistic locking counter. Incremented on UPDATE. '
    'Client must submit current version; rejected on mismatch.';
```

---

## Indexing Strategy

### Rules (Apply to Every Table)

1. Every reference column (`*_id`) **must** have an index — no FK means no auto-index.
2. All indexes use `WHERE is_deleted = false` partial filter.
3. Always `CREATE INDEX CONCURRENTLY` — never inside a transaction block.
4. GIN index on every JSONB column used in WHERE clauses.
5. Maximum **6 indexes per table** without architecture review.
6. Schema prefix mandatory on every index DDL statement.

### B-tree Indexes

```sql
-- Composite: most common list query (status filter + recency sort)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_status_created
    ON :schema.incidents (status, created_at DESC)
    WHERE is_deleted = false;

-- Reference column (no auto-index since no FK)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_assignee
    ON :schema.incidents (assignee_id)
    WHERE is_deleted = false AND assignee_id IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_asset
    ON :schema.incidents (asset_id)
    WHERE is_deleted = false AND asset_id IS NOT NULL;
```

### GIN Indexes

```sql
-- JSONB custom fields (containment queries)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_custom_fields
    ON :schema.incidents
    USING GIN (custom_fields jsonb_path_ops)
    WHERE is_deleted = false;
```

### Full-Text Search (Generated Column + GIN)

```sql
-- Add generated tsvector column
ALTER TABLE :schema.incidents
    ADD COLUMN IF NOT EXISTS search_vector TSVECTOR
    GENERATED ALWAYS AS (
        setweight(to_tsvector('english', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(description, '')), 'B')
    ) STORED;

-- GIN index on tsvector
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_search
    ON :schema.incidents USING GIN (search_vector)
    WHERE is_deleted = false;
```

### BAD Index Patterns

```sql
-- BAD: No partial filter — wastes space on soft-deleted rows
CREATE INDEX idx_incidents_priority ON :schema.incidents (priority);

-- BAD: Inside transaction — locks table for duration
BEGIN;
CREATE TABLE :schema.incidents (...);
CREATE INDEX idx_incidents_status ON :schema.incidents (status); -- TABLE LOCK
COMMIT;

-- BAD: Missing schema prefix
CREATE INDEX idx_incidents_status ON incidents (status);
```

---

## Table Partitioning

Partition a table when ANY of these thresholds are met:

| Criterion | Threshold |
|-----------|-----------|
| Row count | > 50 million rows |
| Table size | > 50 GB |
| VACUUM duration | > 30 minutes |
| Query pattern | Always filters by a single key |

### Partition by `created_at` (Recommended for Audit / Log Tables)

```sql
CREATE TABLE IF NOT EXISTS :schema.audit_log (
    id          UUID        NOT NULL DEFAULT gen_random_uuid(),
    table_name  TEXT        NOT NULL,
    record_id   UUID        NOT NULL,
    action      TEXT        NOT NULL
                CONSTRAINT chk_audit_action CHECK (action IN ('INSERT','UPDATE','DELETE')),
    old_data    JSONB,
    new_data    JSONB,
    changed_by  UUID,
    changed_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT pk_audit_log PRIMARY KEY (id, changed_at)
    -- NO FK constraints
) PARTITION BY RANGE (changed_at);

-- Default catch-all partition (created at provisioning)
CREATE TABLE IF NOT EXISTS :schema.audit_log_default
    PARTITION OF :schema.audit_log DEFAULT;

-- Monthly partitions (created by automated job)
CREATE TABLE IF NOT EXISTS :schema.audit_log_2026_03
    PARTITION OF :schema.audit_log
    FOR VALUES FROM ('2026-03-01') TO ('2026-04-01');
```

---

## Optimistic Locking Pattern

Every UPDATE on a domain entity must include a `version` check.

```sql
-- GOOD: Optimistic lock update
UPDATE :schema.incidents
SET
    status     = $1,
    updated_at = now(),
    updated_by = $2,
    version    = version + 1
WHERE
    id         = $3
    AND version    = $4
    AND is_deleted = false;
-- rows_affected = 0 → missing, soft-deleted, or version conflict
```

```go
// GOOD: Check rows affected after update
tag, err := conn.Exec(ctx, updateSQL, status, updatedBy, id, expectedVersion)
if err != nil {
    return fmt.Errorf("updating incident: %w", err)
}
if tag.RowsAffected() == 0 {
    return ErrOptimisticLockConflict // distinguish from not-found at caller
}
```

```go
// BAD: No version check — allows lost updates
conn.Exec(ctx, "UPDATE incidents SET status = $1 WHERE id = $2", status, id)
```

---

## Soft Delete Pattern

Never use hard `DELETE`. Always set `is_deleted = true`.

```sql
-- GOOD: Soft delete
UPDATE :schema.incidents
SET is_deleted = true, deleted_at = now(), updated_by = $1, updated_at = now()
WHERE id = $2 AND is_deleted = false;

-- GOOD: Every SELECT filters out deleted rows
SELECT id, title, status
FROM :schema.incidents
WHERE is_deleted = false
  AND status = 'open'
ORDER BY created_at DESC
LIMIT 100;

-- BAD: No soft-delete filter
SELECT * FROM :schema.incidents WHERE status = 'open';

-- BAD: Hard delete
DELETE FROM :schema.incidents WHERE id = $1;
```

---

## Common Mistakes

1. **Creating indexes inside a transaction** — locks the table. Always use `CONCURRENTLY` outside any `BEGIN/COMMIT` block.
2. **Skipping partial index `WHERE is_deleted = false`** — includes deleted rows, wastes index space and slows scans.
3. **Missing index on reference columns** — no FK means no auto-index. Every `*_id` column needs an explicit index.
4. **No `version` check in UPDATE** — allows lost updates under concurrent modification.
5. **Hard `DELETE` instead of soft delete** — data unrecoverable, audit log broken.
6. **Missing schema prefix on DDL** — applies migration to wrong schema.
