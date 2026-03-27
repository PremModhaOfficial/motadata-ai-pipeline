---
name: multi-tenancy-patterns
description: Provides multi-tenancy implementation patterns across Go structs, schema-per-tenant isolation, NATS JetStream subjects, and context propagation. Covers TenantID in Go types, schema-per-tenant with AcquireForTenant routing, tenant segment in NATS subjects, JWT-to-DB tenant propagation chain, per-tenant feature toggles, and per-tenant rate limiting. Use when designing any data structure, query, event, or API that touches tenant-scoped data.
---

# Multi-Tenancy Patterns

Provides the canonical multi-tenancy implementation patterns, ensuring hard tenant isolation across Go microservices, PostgreSQL 18 with schema-per-tenant, and NATS JetStream messaging. These patterns are generic and apply to any multi-tenant software platform (e.g., ITSM, e-commerce, fintech, healthcare, SaaS).

## When to Activate
- When designing Go structs that touch tenant-scoped data
- When writing PostgreSQL table definitions or queries
- When designing NATS subject hierarchies or message payloads
- When implementing tenant context propagation through the request lifecycle
- When designing per-tenant feature toggles or rate limiting
- When reviewing designs for tenant isolation compliance
- Used by: ALL design agents (system-decomposer, api-designer, infrastructure-architect, database-architect, pattern-advisor, component-designer, data-model-designer, sdk-designer, interface-designer, algorithm-designer, concurrency-designer, coding-guidelines-generator)

## TenantID in Go Structs

Every Go struct that represents tenant-scoped data MUST include a `TenantID` field. Even though the database is per-tenant, the Go layer uses TenantID for connection routing, NATS subject construction, logging, and tracing.

### Domain Model Pattern

```go
// Order represents a domain entity in the platform.
// [traces-to: order-service]
type Order struct {
    ID        uuid.UUID  `json:"id" db:"id"`
    TenantID  uuid.UUID  `json:"tenantId" db:"-"`
    Title     string     `json:"title" db:"title"`
    Status    Status     `json:"status" db:"status"`
    Priority  Priority   `json:"priority" db:"priority"`
    CreatedAt time.Time  `json:"createdAt" db:"created_at"`
    UpdatedAt time.Time  `json:"updatedAt" db:"updated_at"`
    CreatedBy uuid.UUID  `json:"createdBy" db:"created_by"`
    UpdatedBy uuid.UUID  `json:"updatedBy" db:"updated_by"`
    DeletedAt *time.Time `json:"deletedAt,omitempty" db:"deleted_at"`
}
```

### Rules
- `TenantID` is always `uuid.UUID`, never `string` or `int64`
- `TenantID` is the second field after `ID` (convention for visual consistency)
- JSON tag is `tenantId` (camelCase), DB tag is `"-"` (not stored in per-tenant database)
- `TenantID` is never omitted from JSON serialization (no `json:"-"` tag)
- `TenantID` is populated from context (JWT claim) at the application layer, not from the database

### Repository Interface Pattern

Every repository method that touches tenant data MUST accept tenant context. The tenant context is used for connection routing to the correct database:

```go
// EntityRepository defines data access for a tenant-scoped entity.
type EntityRepository interface {
    FindByID(ctx context.Context, tenantID, entityID uuid.UUID) (*Entity, error)
    FindAll(ctx context.Context, tenantID uuid.UUID, filter EntityFilter) ([]Entity, error)
    Create(ctx context.Context, entity Entity) (*Entity, error)
    Update(ctx context.Context, entity Entity) (*Entity, error)
    Delete(ctx context.Context, tenantID, entityID uuid.UUID) error
}
```

The `ctx` parameter carries the tenant context (set upstream by middleware). The explicit `tenantID` parameter is used to route to the correct tenant database via the TenantRouter.

## Schema-Per-Tenant Isolation

Every tenant gets its own PostgreSQL database. Tenant isolation is enforced at the database level -- there is no possibility of cross-tenant data leakage because each tenant's data lives in a physically separate database.

### Connection Routing Pattern

```go
// TenantRouter manages per-tenant database connection pools.
// Middleware extracts tenant from JWT and routes to the correct database.
type TenantRouter struct {
    mu       sync.RWMutex
    pools    map[uuid.UUID]*pgxpool.Pool
    registry TenantRegistry
}

// GetPool returns the connection pool for the given tenant's database.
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
```

### Table Definition Pattern (Per-Tenant Schema)

Since each schema is single-tenant (`t_{8hex}`), tables do NOT need a `tenant_id` column:

```sql
CREATE TABLE orders (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    title       TEXT        NOT NULL,
    status      TEXT        NOT NULL DEFAULT 'open',
    priority    TEXT        NOT NULL DEFAULT 'medium',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by  UUID        NOT NULL,
    deleted_at  TIMESTAMPTZ
);

-- Indexes: no tenant_id prefix needed (single-tenant database)
CREATE INDEX idx_orders_status ON orders (status);
CREATE INDEX idx_orders_created ON orders (created_at DESC);
```

### Rules
- No `tenant_id` column in per-tenant database tables (isolation is at DB level)
- Each tenant database has its own connection pool
- Connection routing middleware extracts tenant from JWT and selects the correct pool
- Cross-tenant queries are impossible by design (separate databases)

## NATS Subject Tenant Segment

Every NATS JetStream subject that carries tenant-scoped data MUST include a tenant segment.

### Subject Naming Convention

```
tenant.{tenant_id}.{service}.{entity}.{action}
```

Each service owns a per-service JetStream stream with subjects:
`["tenant.*.{service}.>", ""]`

Cross-service consumers subscribe from another service's stream subjects.

### Examples

| Subject | Purpose |
|---------|---------|
| `tenant.f47ac10b.order-service.order.created` | Entity creation event |
| `tenant.f47ac10b.order-service.order.updated` | Entity update event |
| `tenant.f47ac10b.order-service.order.completed` | Entity lifecycle transition |
| `tenant.f47ac10b.inventory-service.stock.adjusted` | Domain event from another service |
| `tenant.f47ac10b.notification-service.notification.sent` | Cross-cutting event |
| `tenant.*.order-service.order.created` | Wildcard: all tenants' creation events (admin/system only) |

> **Domain-specific examples**: In an ITSM system, services might be `ticket-service`, `asset-service`, `sla-service`. In an e-commerce system: `order-service`, `payment-service`, `shipment-service`. The pattern `tenant.{id}.{service}.{entity}.{action}` works for any domain.

### Rules
- Tenant segment is always the second token (after `tenant.`)
- Service name is always the third token, identifying which per-service stream owns this subject
- Use the short form of the UUID (first 8 chars) for subject readability, full UUID in message headers
- Wildcard subscriptions (`tenant.*`) are restricted to system-level consumers (admin, analytics)
- Per-tenant consumers subscribe to `tenant.{specific_id}.{service}.>` for all events for one tenant on one service
- All subscriptions MUST use JetStream `QueueSubscribe` with queue groups -- bare nc.Subscribe() is FORBIDDEN — use nc.QueueSubscribe() for requests or js.QueueSubscribe() for events
- All publishing MUST use JetStream `js.PublishMsg` -- core NATS `nc.Publish` is FORBIDDEN
- Cross-service consumers (e.g., notification-service consuming order events) subscribe to the publishing service's stream subjects
- NATS account-level isolation can be used for hard tenant separation where compliance requires it (e.g., dedicated NATS accounts per enterprise tenant)

### Go Publisher Pattern

```go
// PublishEntityCreated publishes an entity creation event via JetStream.
// Uses js.PublishMsg -- nc.Publish() is FORBIDDEN — use nc.Request() for RPC or js.PublishMsg() for events.
func (p *Publisher) PublishEntityCreated(ctx context.Context, entity Entity) error {
    subject := fmt.Sprintf("tenant.%s.%s.%s.created", entity.TenantID.String(), entity.ServiceName, entity.Domain)

    data, err := json.Marshal(entity)
    if err != nil {
        return fmt.Errorf("marshaling entity event: %w", err)
    }

    msg := &nats.Msg{
        Subject: subject,
        Data:    data,
        Header:  nats.Header{},
    }
    msg.Header.Set("Tenant-ID", entity.TenantID.String())
    msg.Header.Set("Trace-ID", tracing.TraceIDFromContext(ctx))

    _, err = p.js.PublishMsg(msg)
    return err
}
```

## Tenant Context Propagation Chain

Tenant identity flows through the entire request lifecycle. Every layer must propagate it.

### Propagation Chain

```
JWT (Cognito)
  -> HTTP Header (X-Tenant-ID, extracted by API Gateway)
    -> Go context.Context (set by API Gateway auth middleware)
      -> NATS message header (Tenant-ID, for ALL inter-service calls)
        -> Go context.Context (extracted by NATS subscriber middleware)
          -> Database connection routing (select tenant-specific database pool)
            -> Log fields (tenant_id in structured log)
              -> Trace attributes (tenant.id in OpenTelemetry span)
```

Note: HTTP headers are only used at the API Gateway boundary. Between
services, tenant context flows exclusively through NATS message headers.

### Go Middleware for HTTP

```go
// TenantMiddleware extracts tenant ID from the JWT and sets it in context.
func TenantMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        claims, ok := auth.ClaimsFromContext(r.Context())
        if !ok {
            http.Error(w, "unauthorized", http.StatusUnauthorized)
            return
        }

        tenantID, err := uuid.Parse(claims.TenantID)
        if err != nil {
            http.Error(w, "invalid tenant", http.StatusBadRequest)
            return
        }

        ctx := context.WithValue(r.Context(), tenantIDKey, tenantID)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// TenantIDFromContext retrieves the tenant ID from context.
func TenantIDFromContext(ctx context.Context) (uuid.UUID, error) {
    tid, ok := ctx.Value(tenantIDKey).(uuid.UUID)
    if !ok {
        return uuid.Nil, fmt.Errorf("tenant ID not found in context")
    }
    return tid, nil
}
```

### Structured Logging with Tenant Context

```go
// Every log line MUST include tenant_id.
logger.Info("entity created",
    zap.String("tenant_id", tenantID.String()),
    zap.String("entity_id", entity.ID.String()),
    zap.String("trace_id", tracing.TraceIDFromContext(ctx)),
)
```

### OpenTelemetry Span Attributes

```go
span := trace.SpanFromContext(ctx)
span.SetAttributes(
    attribute.String("tenant.id", tenantID.String()),
    attribute.String("service.name", serviceName),
)
```

## Per-Tenant Feature Toggles

Feature toggles allow enabling/disabling features per tenant without redeployment.

### Go Interface

```go
// FeatureToggle checks whether a feature is enabled for a tenant.
type FeatureToggle interface {
    IsEnabled(ctx context.Context, tenantID uuid.UUID, feature string) (bool, error)
}
```

### PostgreSQL Storage (Per-Tenant Database)

```sql
-- In each tenant's database (no tenant_id column needed)
CREATE TABLE feature_toggles (
    feature_key  TEXT    NOT NULL PRIMARY KEY,
    enabled      BOOLEAN NOT NULL DEFAULT FALSE,
    config_json  JSONB,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### Usage in Service Logic

```go
func (s *OrderService) Create(ctx context.Context, req CreateOrderRequest) (*Order, error) {
    tenantID, err := TenantIDFromContext(ctx)
    if err != nil {
        return nil, err
    }

    enabled, err := s.features.IsEnabled(ctx, tenantID, "advanced-workflow")
    if err != nil {
        return nil, fmt.Errorf("checking feature toggle: %w", err)
    }

    order := newOrder(tenantID, req)
    if enabled {
        order.WorkflowPolicy = s.workflowEngine.DefaultPolicy(tenantID)
    }

    return s.repo.Create(ctx, order)
}
```

## Per-Tenant Rate Limiting

Rate limits are enforced per tenant to prevent noisy-neighbor effects.

### Go Interface

```go
// RateLimiter enforces per-tenant request rate limits.
type RateLimiter interface {
    Allow(ctx context.Context, tenantID uuid.UUID, action string) (bool, error)
    Remaining(ctx context.Context, tenantID uuid.UUID, action string) (int, error)
}
```

### Rate Limit Configuration in PostgreSQL (Per-Tenant Database)

```sql
-- In each tenant's database (no tenant_id column needed)
CREATE TABLE rate_limits (
    action          TEXT    NOT NULL PRIMARY KEY,
    max_requests    INT     NOT NULL DEFAULT 1000,
    window_seconds  INT     NOT NULL DEFAULT 3600,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### Middleware Integration

```go
// RateLimitMiddleware enforces per-tenant rate limits on HTTP endpoints.
func RateLimitMiddleware(limiter RateLimiter, action string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            tenantID, err := TenantIDFromContext(r.Context())
            if err != nil {
                http.Error(w, "unauthorized", http.StatusUnauthorized)
                return
            }

            allowed, err := limiter.Allow(r.Context(), tenantID, action)
            if err != nil {
                http.Error(w, "rate limit check failed", http.StatusInternalServerError)
                return
            }
            if !allowed {
                w.Header().Set("Retry-After", "60")
                http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}
```

## Examples

### GOOD -- Complete Tenant-Aware Service Method

```go
func (s *ProductService) FindByID(ctx context.Context, productID uuid.UUID) (*Product, error) {
    tenantID, err := TenantIDFromContext(ctx)
    if err != nil {
        return nil, fmt.Errorf("extracting tenant: %w", err)
    }

    // Route to tenant-specific database
    pool, err := s.router.GetPool(ctx, tenantID)
    if err != nil {
        return nil, fmt.Errorf("getting tenant pool: %w", err)
    }

    product, err := s.repo.FindByID(ctx, pool, productID)
    if err != nil {
        return nil, fmt.Errorf("finding product %s for tenant %s: %w",
            productID, tenantID, err)
    }

    s.logger.Info("product retrieved",
        zap.String("tenant_id", tenantID.String()),
        zap.String("product_id", productID.String()),
    )

    return product, nil
}
```

### BAD -- Missing Tenant Context

```go
func (s *ProductService) FindByID(ctx context.Context, productID uuid.UUID) (*Product, error) {
    product, err := s.repo.FindByID(ctx, productID)
    if err != nil {
        return nil, err
    }
    return product, nil
}
```

Why it is wrong: No `tenantID` extraction, no tenant-routed database connection, no tenant_id in logs. Without tenant-aware connection routing, the query runs against the wrong database. Defense-in-depth requires explicit tenant parameters for connection routing.

### BAD -- Tenant ID as String

```go
type Order struct {
    ID       string `json:"id"`
    TenantID string `json:"tenant_id"` // Wrong: should be uuid.UUID
    Title    string `json:"title"`
}
```

Why it is wrong: `TenantID` must be `uuid.UUID` for type safety and consistency. String tenant IDs risk format inconsistencies (with/without hyphens, case differences) that break connection routing lookups.

## Common Mistakes

1. **Omitting TenantID from Go structs** -- Even though the database is per-tenant and tables do not have tenant_id columns, Go structs MUST still include TenantID. It is needed for connection routing, NATS subject construction, logging, and tracing. The TenantID is populated from context, not from the database.

2. **Adding tenant_id columns to per-tenant schema tables** -- In the schema-per-tenant model, each tenant has its own schema (`t_{8hex}`) within the shared app database. Adding tenant_id columns is redundant and adds unnecessary overhead. Tenant isolation is enforced by `SET search_path` to the tenant schema.

3. **Forgetting tenant segment in NATS subjects** -- Every tenant-scoped NATS subject must follow `tenant.{tenant_id}.{service}.{entity}.{action}`. Omitting the tenant segment means all tenants' events flow on the same subject, breaking isolation and making per-tenant filtering impossible.

4. **Not including tenant_id in log fields** -- Per CLAUDE.md rule #5 (multi-tenancy in every design), every log line for tenant-scoped operations must include `tenant_id`. Without it, debugging cross-tenant issues is impossible and SOC2 audit trails are incomplete.

5. **Not managing connection pool lifecycle** -- Each tenant's connection pool must be lazily created and properly closed when a tenant is suspended or offboarded. Leaking connection pools exhausts database connections.

6. **Wildcard NATS subscriptions without authorization** -- Subscribing to `tenant.*.>` receives events from ALL tenants. Only system-level consumers (admin dashboards, analytics pipelines) should use wildcard tenant subscriptions, and they must be authorized via OPA policies.

7. **Using core NATS instead of JetStream** -- All NATS communication MUST use JetStream. Core NATS `nc.Publish`, `nc.Subscribe() without queue group is FORBIDDEN — use nc.QueueSubscribe() for request handlers or js.QueueSubscribe() for event subscribers (use `nc.Request()` for RPC instead). Use `js.PublishMsg` for publishing and `js.QueueSubscribe` for subscribing.
