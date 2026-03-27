---
name: postgres-patterns
description: >
  PostgreSQL repository implementation patterns for Go microservices
  using pgxpool with schema-per-tenant isolation. Covers repository
  interface/struct pattern, CRUD with parameterized queries, transaction
  management (begin/commit/rollback), tenant-aware connection routing
  via TenantRouter, pagination (cursor and offset), migration file
  templates (UP/DOWN) for per-tenant databases, and connection pool
  configuration.
  Keywords: PostgreSQL, repository, pgxpool, transaction, schema-per-tenant,
  migration, CRUD, tenant, cursor, pagination, pool, query builder,
  TenantRouter, connection routing.
---

# PostgreSQL Patterns

> **DEPRECATED** — This skill is superseded by the `pg-*` skill family:
> `pg-repository-crud`, `pg-querybuilder-dsl`, `pg-result-encoding`, `pg-crossjoin-worker`.
> Do NOT use this skill for new work. It describes outdated patterns (TenantRouter, per-tenant pools).

Standardizes PostgreSQL data access: pgxpool repositories, schema-per-tenant
isolation with tenant-aware connection routing, transactions, pagination,
and migrations.

## When to Activate
- When implementing a repository adapter for PostgreSQL
- When designing transactions or tenant-aware connection routing
- When writing migrations or configuring connection pools
- Used by: database-architect, data-model-designer, component-designer

## Repository Interface and Struct

In the schema-per-tenant model, each repository receives its connection pool
from the TenantRouter based on the tenant context. The repository does NOT
include `tenant_id` in SQL queries because each schema is single-tenant (isolation via `SET search_path`).

```go
type OrderRepository interface {
    FindByID(ctx context.Context, tenantID, id uuid.UUID) (*model.Order, error)
    List(ctx context.Context, tenantID uuid.UUID, filter model.OrderFilter) ([]model.Order, string, error)
    Create(ctx context.Context, order *model.Order) error
    Update(ctx context.Context, order *model.Order) error
    Delete(ctx context.Context, tenantID, id uuid.UUID) error
}

var _ outbound.OrderRepository = (*OrderRepo)(nil)
type OrderRepo struct { router *db.TenantRouter }
func NewOrderRepo(router *db.TenantRouter) *OrderRepo { return &OrderRepo{router: router} }
```

## Tenant-Aware Connection Routing

Instead of setting a session variable, the repository obtains the correct
tenant-specific database pool from the TenantRouter:

```go
func (r *OrderRepo) getPool(ctx context.Context, tenantID uuid.UUID) (*pgxpool.Pool, error) {
    pool, err := r.router.GetPool(ctx, tenantID)
    if err != nil {
        return nil, fmt.Errorf("getting tenant pool for %s: %w", tenantID, err)
    }
    return pool, nil
}
```

## CRUD Operations

In per-tenant databases, tables do NOT have a `tenant_id` column. Queries
operate against the tenant's dedicated database, selected via connection routing.

```go
func (r *OrderRepo) Create(ctx context.Context, order *model.Order) error {
    pool, err := r.getPool(ctx, order.TenantID)
    if err != nil { return err }
    _, err = pool.Exec(ctx,
        `INSERT INTO orders (id, customer_id, status, created_at, updated_at)
         VALUES ($1, $2, $3, $4, $5)`,
        order.ID, order.CustomerID, order.Status, order.CreatedAt, order.UpdatedAt)
    if err != nil { return fmt.Errorf("inserting order: %w", err) }
    return nil
}

func (r *OrderRepo) FindByID(ctx context.Context, tenantID, id uuid.UUID) (*model.Order, error) {
    pool, err := r.getPool(ctx, tenantID)
    if err != nil { return nil, err }
    row := pool.QueryRow(ctx,
        `SELECT id, customer_id, status, created_at, updated_at
         FROM orders WHERE id = $1`, id)
    o := &model.Order{TenantID: tenantID}
    if err := row.Scan(&o.ID, &o.CustomerID, &o.Status, &o.CreatedAt, &o.UpdatedAt); err != nil {
        return nil, fmt.Errorf("finding order %s: %w", id, err)
    }
    return o, nil
}

func (r *OrderRepo) Update(ctx context.Context, order *model.Order) error {
    pool, err := r.getPool(ctx, order.TenantID)
    if err != nil { return err }
    tag, err := pool.Exec(ctx,
        `UPDATE orders SET status = $1, updated_at = $2 WHERE id = $3`,
        order.Status, order.UpdatedAt, order.ID)
    if err != nil { return fmt.Errorf("updating order: %w", err) }
    if tag.RowsAffected() == 0 { return fmt.Errorf("order %s not found", order.ID) }
    return nil
}

func (r *OrderRepo) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
    pool, err := r.getPool(ctx, tenantID)
    if err != nil { return err }
    tag, err := pool.Exec(ctx, `DELETE FROM orders WHERE id = $1`, id)
    if err != nil { return fmt.Errorf("deleting order: %w", err) }
    if tag.RowsAffected() == 0 { return fmt.Errorf("order %s not found", id) }
    return nil
}
```

## Transaction Management

Transactions run within a single tenant's database pool:

```go
func WithTransaction(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
    tx, err := pool.Begin(ctx)
    if err != nil { return fmt.Errorf("beginning transaction: %w", err) }
    defer func() { if p := recover(); p != nil { _ = tx.Rollback(ctx); panic(p) } }()
    if err := fn(tx); err != nil {
        _ = tx.Rollback(ctx)
        return err
    }
    return tx.Commit(ctx)
}
```

## Cursor-Based Pagination

No `tenant_id` in queries -- the connection pool is already tenant-specific:

```go
func (r *OrderRepo) List(ctx context.Context, tenantID uuid.UUID, filter model.OrderFilter) ([]model.Order, string, error) {
    pool, err := r.getPool(ctx, tenantID)
    if err != nil { return nil, "", err }
    rows, err := pool.Query(ctx,
        `SELECT id, customer_id, status, created_at, updated_at
         FROM orders WHERE created_at > $1
         ORDER BY created_at ASC LIMIT $2`,
        filter.Cursor, filter.Limit+1)
    if err != nil { return nil, "", fmt.Errorf("listing orders: %w", err) }
    defer rows.Close()

    var orders []model.Order
    for rows.Next() {
        o := model.Order{TenantID: tenantID}
        if err := rows.Scan(&o.ID, &o.CustomerID, &o.Status, &o.CreatedAt, &o.UpdatedAt); err != nil {
            return nil, "", fmt.Errorf("scanning: %w", err)
        }
        orders = append(orders, o)
    }
    var nextCursor string
    if len(orders) > filter.Limit {
        nextCursor = orders[filter.Limit].CreatedAt.Format(time.RFC3339Nano)
        orders = orders[:filter.Limit]
    }
    return orders, nextCursor, nil
}
```

## Migration File Template

Per-tenant database migrations do NOT include `tenant_id` columns or
isolation policies. Each tenant database is single-tenant by design.

```sql
-- migrations/000001_create_orders.up.sql
CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id UUID NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_orders_status ON orders (status);
CREATE INDEX idx_orders_created ON orders (created_at DESC);

-- migrations/000001_create_orders.down.sql
DROP TABLE IF EXISTS orders;
```

## Connection Pool Configuration

One shared `pgxpool.Pool` per app-database (NOT per tenant). Tenant isolation is via `SET search_path` on each acquired connection, not separate pools:

```go
func NewPool(ctx context.Context, connString string) (*pgxpool.Pool, error) {
    cfg, err := pgxpool.ParseConfig(connString)
    if err != nil { return nil, fmt.Errorf("parsing config: %w", err) }
    cfg.MaxConns = 20; cfg.MinConns = 5
    cfg.MaxConnLifetime = 30 * time.Minute; cfg.MaxConnIdleTime = 5 * time.Minute
    cfg.HealthCheckPeriod = 30 * time.Second
    return pgxpool.NewWithConfig(ctx, cfg)
}
```

## Common Mistakes

1. **Creating per-tenant connection pools** -- Use one shared `pgxpool.Pool` per app-database. Tenant isolation is via `SET search_path` on each acquired connection (`AcquireForTenant()`), not separate pools. Per-tenant pools do not scale.
2. **Not checking RowsAffected** -- UPDATE/DELETE may silently affect zero rows.
3. **Sharing transactions across goroutines** -- `pgx.Tx` is not goroutine-safe.
4. **Offset pagination on large tables** -- Prefer cursor-based for scalability.
5. **Adding tenant_id columns** -- In the schema-per-tenant model, isolation is enforced by `SET search_path` to the tenant schema. No `tenant_id` columns needed.
6. **Cross-database JOINs** -- Separate app-databases provide physical isolation. Cross-database data resolution MUST be handled at the app layer, never via SQL JOINs.
