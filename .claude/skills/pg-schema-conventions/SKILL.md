---
name: pg-schema-conventions
description: >
  PostgreSQL 18 schema-per-tenant naming conventions, data type selection rules,
  and standard column requirements for every table on the platform.
  Covers: tenant schema naming (t_{8hex}), table/column/index/constraint
  naming in snake_case, mandatory standard columns (id UUID, TIMESTAMPTZ,
  soft-delete, optimistic lock version), forbidden types (SERIAL, TIMESTAMP,
  VARCHAR, FLOAT, ENUM, FOREIGN KEY), and COMMENT ON conventions.
  Use this skill first before designing any table or migration.
  Keywords: naming convention, snake_case, UUID, TIMESTAMPTZ, soft delete,
  optimistic lock, no FK, schema-per-tenant, PostgreSQL 18, standard columns.
---

## When to Activate
- Starting any new table design or migration
- Reviewing existing schema for standard compliance
- Choosing column names, data types, or constraint names

Used by: database-architect, data-model-designer, simulated-dba

---

## Platform Architecture Context

| Property | Value |
|----------|-------|
| PostgreSQL version | **18** |
| Isolation | **Schema-per-tenant** inside one shared app-database |
| FK constraints | **None** — app enforces referential integrity at runtime |
| Pool | One shared `pgxpool.Pool` per app-database |
| Analytics | DuckDB via `pg_duckdb`, `force_duckdb_execution = true` |
| Result encoding | Column-oriented MsgPack (never row JSON) |

---

## Tenant Schema Naming

```
t_{first_8_chars_of_tenant_uuid_no_dashes}
```

| Tenant UUID | Schema Name |
|-------------|-------------|
| `f47ac10b-58cc-4372-a567-0e02b2c3d479` | `t_f47ac10b` |
| `a1b2c3d4-0000-0000-0000-000000000000` | `t_a1b2c3d4` |

Management schema: `_mgmt` (tenant registry, migration state — same app-database).

---

## Object Naming Conventions

| Object | Convention | Example |
|--------|-----------|---------|
| Schema | `t_{8hex}` or `_mgmt` | `t_f47ac10b`, `_mgmt` |
| Table | snake_case, plural noun | `incidents`, `change_requests` |
| Column | snake_case, singular noun | `created_at`, `assignee_id` |
| Primary key | `id` | `id UUID` |
| Reference column (no FK) | `{entity}_id` | `user_id`, `asset_id` |
| Index | `idx_{table}_{columns}` | `idx_incidents_status_created` |
| Unique constraint | `uq_{table}_{columns}` | `uq_users_email` |
| Check constraint | `chk_{table}_{rule}` | `chk_incidents_status_valid` |
| Boolean column | `is_` or `has_` prefix | `is_deleted`, `has_attachments` |
| Timestamp column | `_at` suffix | `created_at`, `resolved_at` |

Rules:
- No abbreviations except universally understood ones: `id`, `url`, `ip`.
- No `tenant_id` column in any table — schema IS the tenant isolation.
- No `FOREIGN KEY` constraints in any migration — ever.

---

## Data Type Selection

| Use Case | Type | Notes |
|----------|------|-------|
| Primary key | `UUID NOT NULL DEFAULT gen_random_uuid()` | Time-sortable; no sequence contention |
| Short text | `TEXT` + `CHECK (char_length(...) <= N)` | Same speed as VARCHAR; CHECK is zero-lock to change |
| Long text | `TEXT` | No arbitrary limit |
| Enum-like | `TEXT` + `CHECK (col IN (...))` | Avoid PG ENUM type — needs ACCESS EXCLUSIVE to add value |
| Timestamps | `TIMESTAMPTZ` | **Never `TIMESTAMP`** — silent TZ bugs |
| Money | `NUMERIC(19,4)` | Never `FLOAT` — rounding errors |
| Flexible fields | `JSONB` | Never `JSON` — JSONB is binary and indexable |
| Boolean | `BOOLEAN NOT NULL DEFAULT false` | Explicit default prevents NULL ambiguity |
| Counters | `BIGINT` | Prefer over INTEGER for counters that may exceed 2B |
| Tags | `TEXT[]` | Use GIN index |
| Full-text | `TSVECTOR` (generated column) | Auto-maintained |
| App references | `UUID` (plain column, no FK) | App resolves at runtime |

### Types to NEVER Use

| Forbidden | Use Instead | Reason |
|-----------|-------------|--------|
| `SERIAL` / `BIGSERIAL` | `UUID` | Sequence bottleneck, leaks creation order |
| `TIMESTAMP` | `TIMESTAMPTZ` | Loses timezone context |
| `VARCHAR(n)` | `TEXT` + CHECK | No performance difference in PG |
| `FLOAT` / `DOUBLE` | `NUMERIC` | Rounding errors |
| `ENUM` | `TEXT` + CHECK | ALTER TYPE needs ACCESS EXCLUSIVE lock |
| `JSON` | `JSONB` | Slower, not indexable |
| `FOREIGN KEY` | Plain `UUID` column | App enforces referential integrity |

---

## Mandatory Standard Columns

Every table on the platform MUST include ALL of these:

```sql
-- Primary key
id              UUID        NOT NULL DEFAULT gen_random_uuid(),

-- Audit timestamps (TIMESTAMPTZ — never TIMESTAMP)
created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

-- Audit actors
created_by      UUID        NOT NULL,
updated_by      UUID        NOT NULL,

-- Soft delete (never hard DELETE)
is_deleted      BOOLEAN     NOT NULL DEFAULT false,
deleted_at      TIMESTAMPTZ,

-- Optimistic locking
version         INTEGER     NOT NULL DEFAULT 1,

-- Primary key constraint (named)
CONSTRAINT pk_{table} PRIMARY KEY (id)
-- NO FOREIGN KEY constraints
```

---

## COMMENT ON Conventions

Every table and every non-obvious column must have a COMMENT.

```sql
-- GOOD
COMMENT ON TABLE t_f47ac10b.incidents IS
    'ITSM incident entity. Schema-per-tenant: prefix = t_{8hex}. '
    'No FK constraints — app enforces referential integrity at runtime.';

COMMENT ON COLUMN t_f47ac10b.incidents.assignee_id IS
    'UUID reference to users.id. No FK. Resolved by app at query time.';

COMMENT ON COLUMN t_f47ac10b.incidents.version IS
    'Optimistic locking counter. Incremented on every UPDATE. '
    'Client submits current version; rejected on mismatch.';

-- BAD: No comments
```

---

## Quick Compliance Checklist

Before finalising any table design, verify:

- [ ] Schema prefix `t_{8hex}` or `_mgmt` present on all DDL
- [ ] Primary key is `UUID` (not SERIAL)
- [ ] All timestamps are `TIMESTAMPTZ` (not TIMESTAMP)
- [ ] `created_at`, `updated_at`, `created_by`, `updated_by` present
- [ ] `is_deleted BOOLEAN NOT NULL DEFAULT false` and `deleted_at TIMESTAMPTZ` present
- [ ] `version INTEGER NOT NULL DEFAULT 1` present
- [ ] No `FOREIGN KEY` constraints anywhere
- [ ] No `tenant_id` column (schema IS the tenant)
- [ ] Every reference column (`*_id`) has a COMMENT explaining the app-level reference
- [ ] Every table has a COMMENT

---

## Common Mistakes

1. **Using `TIMESTAMP` instead of `TIMESTAMPTZ`** — silent TZ bugs when server TZ changes.
2. **Using `SERIAL`** — sequence contention and leaks creation order. Use `UUID`.
3. **Adding a `FOREIGN KEY` constraint** — forbidden platform-wide. App handles it.
4. **Adding a `tenant_id` column** — the schema IS the tenant. Column is redundant.
5. **Using `ENUM` type** — adding a value requires `ALTER TYPE` with ACCESS EXCLUSIVE lock.
6. **Skipping `COMMENT ON`** — undocumented schemas become tribal knowledge.
7. **Missing `is_deleted` or `version`** — every table uses soft-delete and optimistic locking.
