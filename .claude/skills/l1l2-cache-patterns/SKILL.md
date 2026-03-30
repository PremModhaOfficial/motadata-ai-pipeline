---
name: l1l2-cache-patterns
description: >
  Two-tier caching patterns for the platform's multi-tenant microservices.
  L1: freecache (in-process, per service replica, tenant-keyed, 60s TTL)
  for GET-by-ID lookups in entity services.
  L2: Dragonfly (shared, Redis-compatible, tenant-keyed, 300s TTL)
  checked by DAL before hitting PostgreSQL.
  Cache invalidation via NATS events from DAL to entity services.
  NATS KV Store is NOT used for caching.
  Keywords: freecache, Dragonfly, L1 cache, L2 cache, cache invalidation,
  NATS events, tenant-keyed, GET-by-ID, TTL, two-tier cache, Redis-compatible.
---

## When to Activate
- When implementing GET-by-ID lookups in entity services (L1 freecache)
- When implementing DAL cache-check-before-DB (L2 Dragonfly)
- When designing cache invalidation flows
- When reviewing cache key patterns for tenant isolation
- When configuring freecache or Dragonfly in service startup

Used by: code-generator, sdk-designer, sdk-implementor, database-architect, infrastructure-architect

---

## Architecture Overview

```
                 Entity Service Replica A          Entity Service Replica B
                 ┌───────────────────────┐        ┌───────────────────────┐
  GET request ──▶│ L1 freecache (60s)    │        │ L1 freecache (60s)    │
                 │ Key: {tid}:{tbl}:{id} │        │ Key: {tid}:{tbl}:{id} │
                 └──────────┬────────────┘        └───────────────────────┘
                     L1 miss│                              ▲
                            ▼                              │ NATS invalidation
                 ┌──────────────────────┐                  │ event clears L1
   NATS req ────▶│       DAL Service    │──────────────────┘
                 │                      │
                 │ L2 Dragonfly (300s)  │
                 │ Key: {tid}:{tbl}:{id}│
                 └──────────┬───────────┘
                     L2 miss│
                            ▼
                 ┌──────────────────────┐
                 │   PostgreSQL 18      │
                 │   (schema-per-tenant)│
                 └──────────────────────┘
```

---

## Core Rules

1. **L1 (freecache)** — in-process per replica. Used ONLY for GET-by-ID in entity services.
2. **L2 (Dragonfly)** — shared across replicas. Checked by DAL before hitting DB.
3. **NATS KV Store is NOT used for caching** — replaced by L1 + L2.
4. **Entity services manage L1 only** — never read/write L2 directly.
5. **DAL manages L2 only** — never manages L1 in entity services.
6. **Cache invalidation flows via NATS events** — DAL publishes, entity services subscribe.

---

## Cache Key Format

All cache keys MUST include tenant ID to prevent cross-tenant data leakage:

```
{tenant_id}:{table}:{row_id}
```

Examples:
```
f47ac10b:incidents:550e8400-e29b-41d4-a716-446655440000
f47ac10b:users:660e8400-e29b-41d4-a716-446655440001
```

**NEVER** use keys without tenant_id prefix — this is a security requirement.

---

## L1: freecache in Entity Services

### Initialization

```go
// cmd/server/main.go
import "github.com/coocood/freecache"

const l1CacheSize = 100 * 1024 * 1024 // 100MB per replica

func main() {
    // ... other init ...

    // Initialize L1 cache (in-process, no network calls)
    l1Cache := freecache.NewCache(l1CacheSize)

    // Wire into application services
    svc := application.NewIncidentService(dalClient, l1Cache, publisher)
}
```

### GET-by-ID with L1 Check

```go
// internal/application/service.go
type IncidentService struct {
    dal     dal.Client
    l1Cache *freecache.Cache
    pub     EventPublisher
}

func (s *IncidentService) GetByID(ctx context.Context, id string) ([]byte, error) {
    tenantID := tenant.MustIDFrom(ctx)
    cacheKey := []byte(fmt.Sprintf("%s:incidents:%s", tenantID, id))

    // L1 check — zero network latency
    if val, err := s.l1Cache.Get(cacheKey); err == nil {
        return val, nil // L1 HIT
    }

    // L1 MISS — call DAL (which checks L2 before DB)
    result, err := s.dal.Get(ctx, "incidents", id)
    if err != nil {
        return nil, err
    }

    // Populate L1 (60s TTL)
    _ = s.l1Cache.Set(cacheKey, result, 60)
    return result, nil
}
```

### L1 Configuration

| Parameter | Value | Rationale |
|-----------|-------|-----------|
| Cache size | 100MB per replica | Covers ~50k cached rows at ~2KB avg |
| TTL | 60 seconds | Short to limit staleness window |
| Key format | `{tenant_id}:{table}:{id}` | Tenant isolation |
| Scope | GET-by-ID only | List/analytics queries bypass L1 |
| Eviction | LRU (freecache built-in) | Automatic, no manual eviction needed |

### What L1 Does NOT Cache

- List query results (too large, change frequently)
- Analytics/aggregate results (always fresh from DuckDB)
- Write operations (writes go directly to DAL)
- Cross-join resolved data (too complex to key)

---

## L2: Dragonfly in DAL Service

### DAL Initialization

```go
// DAL cmd/server/main.go
import "github.com/redis/go-redis/v9"

func main() {
    // Dragonfly is Redis-compatible — use go-redis client
    dragonfly := redis.NewClient(&redis.Options{
        Addr:     cfg.DragonflyURL, // e.g., "dragonfly:6379"
        PoolSize: 50,
    })

    dalHandler := NewDALHandler(poolManager, dragonfly, publisher)
}
```

### L2 Check in DAL GET Handler

```go
func (h *DALHandler) HandleGet(ctx context.Context, table, id, tenantID string) ([]byte, error) {
    cacheKey := fmt.Sprintf("%s:%s:%s", tenantID, table, id)

    // L2 check — shared across all replicas
    if val, err := h.dragonfly.Get(ctx, cacheKey).Bytes(); err == nil {
        return val, nil // L2 HIT
    }

    // L2 MISS — execute SQL
    tenantSchema := fmt.Sprintf("t_%s", tenantID[:8])
    conn, err := schema.AcquireForTenant(ctx, h.pool, tenantSchema)
    if err != nil {
        return nil, err
    }
    defer conn.Release()

    row := conn.QueryRow(ctx,
        fmt.Sprintf("SELECT * FROM %s WHERE id = $1 AND is_deleted = false", table),
        id)
    result, columns, err := scanSingleRow(row)
    if err != nil {
        return nil, err
    }

    msgpackBytes, err := encoding.EncodeSingleRow(result, columns)
    if err != nil {
        return nil, err
    }

    // Populate L2 (300s TTL)
    h.dragonfly.Set(ctx, cacheKey, msgpackBytes, 300*time.Second)

    return msgpackBytes, nil
}
```

### L2 Configuration

| Parameter | Value | Rationale |
|-----------|-------|-----------|
| Engine | Dragonfly (Redis-compatible) | Higher throughput than Redis, same API |
| TTL | 300 seconds (5 min) | Longer than L1, reduces DB load |
| Key format | `{tenant_id}:{table}:{id}` | Same as L1 for consistency |
| Scope | GET-by-ID only | List/analytics always go to DB |
| Pool size | 50 connections | Shared across all DAL replicas |
| Max memory | Configured via Dragonfly `--maxmemory` | LRU eviction when full |

---

## Cache Invalidation Flow

### On Write (Create/Update/Delete)

```go
// DAL: After any successful write
func (h *DALHandler) invalidateCache(ctx context.Context, tenantID, table, id string) {
    cacheKey := fmt.Sprintf("%s:%s:%s", tenantID, table, id)

    // 1. Delete from L2 Dragonfly (synchronous)
    h.dragonfly.Del(ctx, cacheKey)

    // 2. Publish NATS event for L1 invalidation (async)
    event, _ := msgpack.Marshal(CacheInvalidationEvent{
        TenantID: tenantID,
        Table:    table,
        ID:       id,
    })
    h.publisher.PublishEvent(ctx,
        fmt.Sprintf("tenant.%s.dal.cache.event.invalidated", tenantID),
        event)
}
```

### Entity Service — Cache Invalidation Subscriber

```go
// Registered on startup in entity service
func (s *IncidentService) HandleCacheInvalidation(ctx context.Context, msg *nats.Msg) error {
    var event CacheInvalidationEvent
    if err := msgpack.Unmarshal(msg.Data, &event); err != nil {
        return fmt.Errorf("unmarshaling cache event: %w", err)
    }

    // Clear L1 for this specific key
    cacheKey := []byte(fmt.Sprintf("%s:%s:%s", event.TenantID, event.Table, event.ID))
    s.l1Cache.Del(cacheKey)

    return nil
}
```

### Cache Invalidation NATS Subject

```
tenant.{tenant_id}.dal.cache.event.invalidated
```

Entity services subscribe to `tenant.*.dal.cache.event.invalidated` with a queue group
to receive invalidation events for all tenants they serve.

---

## Security & Multi-Tenancy Guarantees

1. **Cache keys include tenant_id** — no cross-tenant cache reads possible.
2. **L1 is per-process** — even if a bug leaks a key, it's isolated to one replica.
3. **L2 keys are tenant-prefixed** — Dragonfly never stores tenant-less keys.
4. **DAL enforces schema isolation** — even if cache is bypassed, DB access uses `AcquireForTenant`.
5. **Invalidation is tenant-scoped** — NATS subject includes tenant_id, no wildcard leaks.

---

## Docker Compose for Dragonfly

```yaml
services:
  dragonfly:
    image: docker.dragonflydb.io/dragonflydb/dragonfly:latest
    ports:
      - "6379:6379"
    ulimits:
      memlock: -1
    command: >
      --maxmemory 512mb
      --proactor_threads 2
```

---

## Common Mistakes

1. **Using NATS KV Store for caching** — FORBIDDEN. Use freecache (L1) + Dragonfly (L2).
2. **Entity services writing to L2 Dragonfly** — only DAL manages L2.
3. **Cache keys without tenant_id prefix** — security violation, enables cross-tenant reads.
4. **Caching list/analytics results** — only GET-by-ID is cached. Lists change too frequently.
5. **Not subscribing to cache-invalidation events** — L1 serves stale data indefinitely.
6. **Setting L1 TTL too high** — 60s max. Higher values increase staleness window.
7. **Using Redis instead of Dragonfly** — Dragonfly is the approved L2 cache engine (Redis-compatible API).
8. **Sharing freecache across goroutines without understanding** — freecache is thread-safe by design (internal sharding), safe to share.
