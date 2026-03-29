---
name: pg-repository-crud
description: >
  Go repository pattern for PostgreSQL 18 schema-per-tenant platform.
  Shared pgxpool.Pool per app-database (NOT per tenant). Tenant isolation
  via SET search_path on each acquired connection. Covers PoolManager
  (one shared pool per app-database), AcquireForTenant(), repository
  interface and struct, CRUD operations (Create, FindByID, Update,
  SoftDelete), transaction management with WithTransaction(), and
  scanToMaps() helper. No FK constraints. Optimistic locking on Update.
  Always soft-delete, never hard DELETE. Always check RowsAffected().
  Keywords: pgxpool, shared pool, schema-per-tenant, search_path,
  AcquireForTenant, repository, CRUD, transaction, optimistic lock,
  soft delete, PostgreSQL 18, Go.
---

> **SCOPE: DAL SERVICE ONLY** — These patterns run INSIDE the `data-access-layer` service.
> Entity services NEVER use pgxpool, AcquireForTenant, or execute SQL directly.
> Entity services use the `/dal-service-patterns` skill to communicate with DAL via NATS.
> If you are implementing an entity service (identity, incident-core, etc.), STOP and use `/dal-service-patterns` instead.

## When to Activate
- Implementing any repository struct or interface
- Configuring the shared connection pool for an app-database
- Writing Create, FindByID, Update, or SoftDelete operations
- Managing transactions within a tenant schema

Used by: database-architect, code-generator (DAL service only)

---

## Pool Model: One Shared Pool Per App-Database

**Not per-tenant.** Multiple tenant schemas live in the same database.
The shared pool is configured once; tenant routing is done via `search_path`.

```go
// internal/pool/manager.go (inside data-access-layer service)
package pool

import (
    "context"
    "fmt"
    "sync"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
)

type PoolManager struct {
    mu    sync.RWMutex
    pools map[string]*pgxpool.Pool // key: app-database name
}

func NewPoolManager() *PoolManager {
    return &PoolManager{pools: make(map[string]*pgxpool.Pool)}
}

// GetOrCreate returns (or lazily creates) the shared pool for an app-database.
func (m *PoolManager) GetOrCreate(ctx context.Context, appDBKey, dsn string) (*pgxpool.Pool, error) {
    m.mu.RLock()
    if p, ok := m.pools[appDBKey]; ok {
        m.mu.RUnlock()
        return p, nil
    }
    m.mu.RUnlock()

    m.mu.Lock()
    defer m.mu.Unlock()
    if p, ok := m.pools[appDBKey]; ok {
        return p, nil
    }

    cfg, err := pgxpool.ParseConfig(dsn)
    if err != nil {
        return nil, fmt.Errorf("parsing dsn %s: %w", appDBKey, err)
    }
    cfg.MaxConns          = 50
    cfg.MinConns          = 5
    cfg.MaxConnLifetime   = 30 * time.Minute
    cfg.MaxConnIdleTime   = 5 * time.Minute
    cfg.HealthCheckPeriod = 30 * time.Second

    pool, err := pgxpool.NewWithConfig(ctx, cfg)
    if err != nil {
        return nil, fmt.Errorf("creating pool for %s: %w", appDBKey, err)
    }
    m.pools[appDBKey] = pool
    return pool, nil
}
```

---

## AcquireForTenant

Every query must acquire a connection and set `search_path` to the tenant schema.

```go
// internal/pool/tenant.go (inside data-access-layer service)
package schema

import (
    "context"
    "fmt"
    "github.com/jackc/pgx/v5/pgxpool"
)

// AcquireForTenant acquires a connection from the shared pool and scopes it
// to the tenant schema via search_path. Caller MUST call conn.Release().
func AcquireForTenant(ctx context.Context, pool *pgxpool.Pool, tenantSchema string) (*pgxpool.Conn, error) {
    conn, err := pool.Acquire(ctx)
    if err != nil {
        return nil, fmt.Errorf("acquiring connection: %w", err)
    }
    if _, err := conn.Exec(ctx,
        fmt.Sprintf("SET search_path = %s", sanitizeSchema(tenantSchema)),
    ); err != nil {
        conn.Release()
        return nil, fmt.Errorf("setting search_path to %s: %w", tenantSchema, err)
    }
    return conn, nil
}

// sanitizeSchema validates t_{8hex} or _mgmt pattern to prevent injection.
func sanitizeSchema(s string) string {
    for _, c := range s {
        if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_') {
            panic(fmt.Sprintf("invalid tenant schema name: %q", s))
        }
    }
    return s
}
```

---

## Repository Interface and Struct

```go
// domain/outbound/incident_repository.go
type IncidentRepository interface {
    FindByID(ctx context.Context, tenantSchema string, id uuid.UUID) (*model.Incident, error)
    List(ctx context.Context, tenantSchema string, qs querybuilder.QueryStruct) ([]byte, error)
    Create(ctx context.Context, tenantSchema string, inc *model.Incident) error
    Update(ctx context.Context, tenantSchema string, inc *model.Incident) error
    SoftDelete(ctx context.Context, tenantSchema string, id, updatedBy uuid.UUID) error
    Analytics(ctx context.Context, tenantSchema string, qs querybuilder.QueryStruct) ([]byte, error)
}

// internal/handler/handler.go (inside data-access-layer service — DAL handles all CRUD)
var _ outbound.IncidentRepository = (*IncidentRepo)(nil)

type IncidentRepo struct {
    pool     *pgxpool.Pool     // shared pool for the app-database
    resolver crossjoin.EntityResolver
}

func NewIncidentRepo(pool *pgxpool.Pool, resolver crossjoin.EntityResolver) *IncidentRepo {
    return &IncidentRepo{pool: pool, resolver: resolver}
}
```

---

## CRUD Operations

```go
// Create — no FK columns, standard audit fields
func (r *IncidentRepo) Create(ctx context.Context, tenantSchema string, inc *model.Incident) error {
    conn, err := schema.AcquireForTenant(ctx, r.pool, tenantSchema)
    if err != nil { return err }
    defer conn.Release()

    _, err = conn.Exec(ctx, `
        INSERT INTO incidents
            (id, title, description, status, priority,
             assignee_id, asset_id, custom_fields,
             created_at, updated_at, created_by, updated_by)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
        inc.ID, inc.Title, inc.Description, inc.Status, inc.Priority,
        inc.AssigneeID, inc.AssetID, inc.CustomFields,
        inc.CreatedAt, inc.UpdatedAt, inc.CreatedBy, inc.UpdatedBy,
    )
    if err != nil {
        return fmt.Errorf("inserting incident: %w", err)
    }
    return nil
}

// FindByID — single-row OLTP lookup
func (r *IncidentRepo) FindByID(ctx context.Context, tenantSchema string, id uuid.UUID) (*model.Incident, error) {
    conn, err := schema.AcquireForTenant(ctx, r.pool, tenantSchema)
    if err != nil { return nil, err }
    defer conn.Release()

    inc := &model.Incident{}
    err = conn.QueryRow(ctx, `
        SELECT id, title, description, status, priority,
               assignee_id, asset_id, custom_fields,
               created_at, updated_at, created_by, updated_by, version
        FROM incidents
        WHERE id = $1 AND is_deleted = false`, id,
    ).Scan(
        &inc.ID, &inc.Title, &inc.Description, &inc.Status, &inc.Priority,
        &inc.AssigneeID, &inc.AssetID, &inc.CustomFields,
        &inc.CreatedAt, &inc.UpdatedAt, &inc.CreatedBy, &inc.UpdatedBy, &inc.Version,
    )
    if err != nil {
        return nil, fmt.Errorf("finding incident %s: %w", id, err)
    }
    return inc, nil
}

// Update — optimistic locking, check RowsAffected
func (r *IncidentRepo) Update(ctx context.Context, tenantSchema string, inc *model.Incident) error {
    conn, err := schema.AcquireForTenant(ctx, r.pool, tenantSchema)
    if err != nil { return err }
    defer conn.Release()

    tag, err := conn.Exec(ctx, `
        UPDATE incidents
        SET status=$1, priority=$2, assignee_id=$3, asset_id=$4,
            custom_fields=$5, updated_at=now(), updated_by=$6,
            version=version+1
        WHERE id=$7 AND version=$8 AND is_deleted=false`,
        inc.Status, inc.Priority, inc.AssigneeID, inc.AssetID,
        inc.CustomFields, inc.UpdatedBy, inc.ID, inc.Version,
    )
    if err != nil {
        return fmt.Errorf("updating incident: %w", err)
    }
    if tag.RowsAffected() == 0 {
        return ErrOptimisticLockConflict
    }
    return nil
}

// SoftDelete — never hard DELETE
func (r *IncidentRepo) SoftDelete(ctx context.Context, tenantSchema string, id, updatedBy uuid.UUID) error {
    conn, err := schema.AcquireForTenant(ctx, r.pool, tenantSchema)
    if err != nil { return err }
    defer conn.Release()

    tag, err := conn.Exec(ctx, `
        UPDATE incidents
        SET is_deleted=true, deleted_at=now(), updated_by=$1, updated_at=now()
        WHERE id=$2 AND is_deleted=false`,
        updatedBy, id,
    )
    if err != nil {
        return fmt.Errorf("soft-deleting incident %s: %w", id, err)
    }
    if tag.RowsAffected() == 0 {
        return ErrNotFound
    }
    return nil
}
```

---

## Transaction Management

```go
// WithTransaction runs fn inside a transaction scoped to tenantSchema.
// The acquired connection already has search_path set.
func WithTransaction(
    ctx context.Context,
    pool *pgxpool.Pool,
    tenantSchema string,
    fn func(tx pgx.Tx) error,
) error {
    conn, err := schema.AcquireForTenant(ctx, pool, tenantSchema)
    if err != nil { return err }
    defer conn.Release()

    tx, err := conn.Begin(ctx)
    if err != nil {
        return fmt.Errorf("beginning transaction: %w", err)
    }

    defer func() {
        if p := recover(); p != nil {
            _ = tx.Rollback(ctx)
            panic(p)
        }
    }()

    if err := fn(tx); err != nil {
        _ = tx.Rollback(ctx)
        return err
    }
    return tx.Commit(ctx)
}
// pgx.Tx is NOT goroutine-safe — never share across goroutines.
```

---

## scanToMaps Helper

Used in both `List()` and `Analytics()` before MsgPack encoding.

```go
// scanToMaps reads pgx.Rows into []map[string]any and ordered column list.
func scanToMaps(rows pgx.Rows) ([]map[string]any, []string, error) {
    fds := rows.FieldDescriptions()
    columns := make([]string, len(fds))
    for i, fd := range fds {
        columns[i] = string(fd.Name)
    }
    var results []map[string]any
    for rows.Next() {
        vals, err := rows.Values()
        if err != nil {
            return nil, nil, fmt.Errorf("scanning row: %w", err)
        }
        row := make(map[string]any, len(columns))
        for i, col := range columns {
            row[col] = vals[i]
        }
        results = append(results, row)
    }
    if err := rows.Err(); err != nil {
        return nil, nil, fmt.Errorf("iterating rows: %w", err)
    }
    return results, columns, nil
}
```

---

## Common Mistakes

1. **Creating per-tenant pools** — one shared pool per app-database. Tenant = `search_path`.
2. **Using `pool.Exec()` / `pool.Query()` directly** — always `AcquireForTenant` first so `search_path` is set.
3. **Not calling `conn.Release()`** — connection leak; use `defer conn.Release()` immediately after acquire.
4. **Not checking `RowsAffected()` on UPDATE/SoftDelete** — optimistic lock conflict returns 0 rows silently.
5. **Sharing `pgx.Tx` across goroutines** — not goroutine-safe; one transaction per goroutine.
6. **Hard `DELETE`** — always soft-delete; `is_deleted = true` + `deleted_at = now()`.
