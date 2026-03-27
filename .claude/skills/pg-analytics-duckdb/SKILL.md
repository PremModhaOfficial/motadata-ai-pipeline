---
name: pg-analytics-duckdb
description: >
  DuckDB analytics routing via the pg_duckdb extension in PostgreSQL 18.
  Covers mandatory session setup (force_duckdb_execution = true), the
  Analytics() repository method, separation of OLTP (List) vs analytics
  (Analytics) execution paths, acquired-connection pattern for analytics
  to avoid polluting shared pool sessions, DuckDB docker image setup
  (duckdb/duckdb:v1.8), pg_duckdb extension install, and routing decision
  based on QueryStruct.GroupBy presence.
  Analytics results are encoded as column-oriented MsgPack same as OLTP results.
  Keywords: DuckDB, pg_duckdb, analytics, force_duckdb_execution, aggregation,
  GROUP BY, session variable, acquired connection, docker, PostgreSQL 18.
---

> **SCOPE: DAL SERVICE ONLY** — These patterns run INSIDE the `data-access-layer` service.
> Entity services NEVER use pgxpool, AcquireForTenant, or execute SQL directly.
> Entity services use the `/dal-service-patterns` skill to communicate with DAL via NATS.
> If you are implementing an entity service (identity, incident-core, etc.), STOP and use `/dal-service-patterns` instead.

## When to Activate
- Implementing any aggregation, GROUP BY, or time-series analytics query
- Routing queries to DuckDB vs PostgreSQL planner
- Setting up or configuring pg_duckdb extension
- Building the Analytics() repository method

Used by: database-architect, code-generator (DAL service only)

---

## Core Rule

Any query with `GROUP BY` (i.e. `QueryStruct.GroupBy` non-empty) **must** run via
DuckDB. Forgetting `force_duckdb_execution = true` causes PostgreSQL to run the
aggregation instead, bypassing DuckDB's columnar engine.

---

## Analytics vs OLTP Routing

```go
// At repository call site — route based on compiled.IsAnalytics
querybuilder.EnforcePagination(&qs)
compiled, err := querybuilder.Compile(qs, tenantSchema)
if err != nil {
    return nil, err
}

if compiled.IsAnalytics {
    return repo.Analytics(ctx, tenantSchema, qs) // DuckDB path
}
return repo.List(ctx, tenantSchema, qs)          // OLTP path
```

`compiled.IsAnalytics = true` when `len(qs.GroupBy) > 0`.

---

## Analytics() Repository Method

```go
// internal/db/repository/incident_repo.go

// Analytics executes aggregation queries via DuckDB (pg_duckdb extension).
// Caller must ensure QueryStruct.GroupBy is non-empty before calling this.
func (r *IncidentRepo) Analytics(
    ctx context.Context,
    tenantSchema string,
    qs querybuilder.QueryStruct,
) ([]byte, error) {
    querybuilder.EnforcePagination(&qs)

    compiled, err := querybuilder.Compile(qs, tenantSchema)
    if err != nil {
        return nil, fmt.Errorf("compiling analytics query: %w", err)
    }
    if !compiled.IsAnalytics {
        return nil, fmt.Errorf("Analytics() called on non-aggregate QueryStruct; use List() instead")
    }

    // Acquire dedicated connection — must NOT reuse a pool connection that
    // may be used by OLTP queries; force_duckdb_execution is session-scoped.
    conn, err := schema.AcquireForTenant(ctx, r.pool, tenantSchema)
    if err != nil {
        return nil, err
    }
    defer conn.Release()

    // MANDATORY: enable DuckDB execution for this session
    if _, err := conn.Exec(ctx, "SET force_duckdb_execution = true"); err != nil {
        return nil, fmt.Errorf("enabling force_duckdb_execution: %w", err)
    }

    rows, err := conn.Query(ctx, compiled.SQL, compiled.Args...)
    if err != nil {
        return nil, fmt.Errorf("executing analytics query: %w", err)
    }
    defer rows.Close()

    results, columns, err := scanToMaps(rows)
    if err != nil {
        return nil, err
    }

    pagination := encoding.PaginationMeta{
        TotalReturned: len(results),
        HasMore:       false, // analytics always returns full aggregated result
    }

    return encoding.EncodeColumnar(results, columns, pagination)
}
```

---

## Why Acquired Connection (Not pool.Query)

```go
// BAD: pool.Exec sets session variable on an arbitrary pool connection.
// That connection is returned to the pool and may be reused by OLTP queries,
// causing them to unexpectedly run through DuckDB.
pool.Exec(ctx, "SET force_duckdb_execution = true")
rows, _ := pool.Query(ctx, analyticsSQL)

// GOOD: Acquire one connection, set session variable, run query, release.
// The session variable is connection-scoped and cleared on release.
conn, _ := schema.AcquireForTenant(ctx, pool, tenantSchema)
defer conn.Release()
conn.Exec(ctx, "SET force_duckdb_execution = true")
rows, _ := conn.Query(ctx, analyticsSQL, args...)
```

---

## pg_duckdb Extension Setup

### PostgreSQL 18 (Install Once Per Database)

```sql
-- Run as superuser on the app database
CREATE EXTENSION IF NOT EXISTS pg_duckdb;

-- Verify installation
SELECT duckdb_version();
-- Expected output: a DuckDB version string e.g. "v1.2.0"
```

### Initialization Script (Docker Entrypoint)

```sql
-- docker/init/01_pg_duckdb.sql
-- Runs automatically on first container start via /docker-entrypoint-initdb.d/

CREATE EXTENSION IF NOT EXISTS pg_duckdb;
```

---

## Docker Compose Setup

```yaml
# docker-compose.yml
version: "3.9"
services:
  postgres:
    image: duckdb/duckdb:latest
    # duckdb/duckdb:latest includes PostgreSQL 18 with pg_duckdb extension pre-installed.
    # NEVER use postgres:18 — pg_duckdb is NOT available on the standard image.
    environment:
      POSTGRES_DB:       app_itsm_db
      POSTGRES_USER:     app_user
      POSTGRES_PASSWORD: secret
    volumes:
      - pg_data:/var/lib/postgresql/data
      - ./docker/init:/docker-entrypoint-initdb.d
    ports:
      - "5432:5432"

volumes:
  pg_data:
```

---

## QueryStruct Analytics Examples

```json
// Incident status breakdown by priority — routed to DuckDB
{
  "operation": "aggregate",
  "from": "incidents",
  "columns": "status,priority",
  "where": {
    "created_at": {"gte": "2026-01-01T00:00:00Z"},
    "is_deleted": {"eq": false}
  },
  "group_by": ["status", "priority"],
  "order_by": {"status": "asc"},
  "pagination": {"type": "offset", "limit": 100}
}

// Daily incident volume over 30 days
{
  "operation": "aggregate",
  "from": "incidents",
  "columns": "date_trunc_day,count",
  "where": {
    "created_at": {"gte": "2026-02-24T00:00:00Z"}
  },
  "group_by": ["date_trunc_day"],
  "order_by": {"date_trunc_day": "asc"},
  "pagination": {"type": "offset", "limit": 31}
}
```

---

## Session Variable Behaviour Reference

| Variable | Scope | Effect |
|----------|-------|--------|
| `SET force_duckdb_execution = true` | Connection session | All subsequent queries on this connection use DuckDB |
| `SET force_duckdb_execution = false` | Connection session | Reverts to PostgreSQL planner |
| Connection released to pool | — | Session variables reset; safe for OLTP reuse |

Always acquire → set → query → release. Never set and forget on a pool connection.

---

## Common Mistakes

1. **Calling `pool.Query()` directly after `pool.Exec("SET force_duckdb_execution = true")`** — different connections; session variable has no effect.
2. **Calling `Analytics()` without `group_by`** — returns error. Route to `List()` instead.
3. **Calling `List()` when `group_by` is present** — skips DuckDB, runs through PG planner.
4. **Not calling `AcquireForTenant()` before setting session variable** — schema `search_path` and `force_duckdb_execution` must both be set on the same acquired connection.
5. **Forgetting `pg_duckdb` extension in DB init scripts** — `force_duckdb_execution` will fail silently or error at query time.
