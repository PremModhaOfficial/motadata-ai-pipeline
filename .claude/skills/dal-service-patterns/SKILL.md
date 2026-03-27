---
name: dal-service-patterns
description: >
  Data Access Layer (DAL) communication patterns for the platform's centralized
  database service. Entity services NEVER touch PostgreSQL directly — they build
  QueryStruct JSON, send it via NATS request-reply to DAL, and receive MsgPack
  columnar responses. Covers: DAL NATS request-reply flow, QueryStruct building
  in entity services, MsgPack response pass-through, L1 freecache check before
  DAL call, batch transaction requests, DAL internal execution pipeline, and
  cache-invalidation event handling.
  Keywords: DAL, data-access-layer, QueryStruct, NATS request-reply, MsgPack,
  freecache, L1 cache, entity service, centralized database, tenant isolation.
---

## When to Activate
- When entity services need to read or write data (ALL CRUD operations go through DAL)
- When building QueryStruct JSON for list/analytics queries
- When implementing L1 cache lookup before DAL call
- When handling cache-invalidation events from DAL
- When designing batch transaction requests

Used by: code-generator, component-designer, sdk-designer, sdk-implementor, database-architect

---

## Core Rule

**Entity services NEVER import `pgx`, `pgxpool`, or execute SQL.**
All database operations go through the centralized `data-access-layer` service via NATS request-reply.
DAL is generic and entity-agnostic — it operates on tables/columns/QueryStruct, not domain entities.

---

## Architecture Overview

```
Entity Service                    DAL Service                     PostgreSQL
─────────────                    ───────────                     ──────────
1. Check L1 freecache  ──miss──▶ 2. Receive NATS request
                                  3. Check L2 Dragonfly  ──miss──▶ 4. AcquireForTenant
                                                                    5. Compile QueryStruct → SQL
                                                                    6. Execute SQL
                                  7. Populate L2 cache   ◀────────  8. Return rows
                                  9. Encode MsgPack
◀──────────────────────────────  10. Reply via NATS
11. Populate L1 cache
12. Return MsgPack to caller
```

---

## NATS Subject Convention for DAL

```
tenant.{tenant_id}.dal.{table}.request.{operation}
```

| Operation | Subject Example | Description |
|-----------|----------------|-------------|
| `get` | `tenant.abc123.dal.incidents.request.get` | Single row by ID |
| `list` | `tenant.abc123.dal.incidents.request.list` | QueryStruct list query |
| `analytics` | `tenant.abc123.dal.incidents.request.analytics` | QueryStruct with GROUP BY |
| `create` | `tenant.abc123.dal.incidents.request.create` | Insert row |
| `update` | `tenant.abc123.dal.incidents.request.update` | Update with optimistic lock |
| `delete` | `tenant.abc123.dal.incidents.request.delete` | Soft delete |
| `batch` | `tenant.abc123.dal.request.batch` | Transactional batch |

---

## Entity Service — DAL Client Interface

```go
// pkg/dal/client.go
package dal

import (
    "context"
    "time"
)

// Client abstracts all database operations via NATS request-reply to DAL.
// Entity services depend on this interface — never on pgx/pgxpool.
type Client interface {
    // Get retrieves a single row by ID. Returns MsgPack bytes.
    // Entity service should check L1 freecache BEFORE calling this.
    Get(ctx context.Context, table string, id string) ([]byte, error)

    // List sends a QueryStruct to DAL for execution. Returns MsgPack columnar bytes.
    List(ctx context.Context, table string, qs QueryStruct) ([]byte, error)

    // Analytics sends a QueryStruct with GROUP BY to DAL. Routed to DuckDB.
    Analytics(ctx context.Context, table string, qs QueryStruct) ([]byte, error)

    // Create inserts a new row. Returns the created row as MsgPack bytes.
    Create(ctx context.Context, table string, data map[string]any) ([]byte, error)

    // Update modifies a row with optimistic locking. Version check enforced by DAL.
    Update(ctx context.Context, table string, id string, data map[string]any, version int) error

    // Delete soft-deletes a row (is_deleted=true, deleted_at=now()).
    Delete(ctx context.Context, table string, id string) error

    // Batch executes multiple operations in a single PostgreSQL transaction.
    Batch(ctx context.Context, ops []BatchOp) ([][]byte, error)
}

// BatchOp represents one operation in a transactional batch.
type BatchOp struct {
    Operation string         `json:"operation"` // "create", "update", "delete"
    Table     string         `json:"table"`
    ID        string         `json:"id,omitempty"`
    Data      map[string]any `json:"data,omitempty"`
    Version   int            `json:"version,omitempty"`
}
```

---

## Entity Service — Building QueryStruct (NOT Compiling)

Entity services build the QueryStruct JSON and send it to DAL.
**Entity services do NOT compile QueryStruct to SQL** — DAL does that.

```go
// In entity service application layer
func (s *IncidentService) ListIncidents(ctx context.Context, filter IncidentFilter) ([]byte, error) {
    tenantID := tenant.MustIDFrom(ctx)

    qs := dal.QueryStruct{
        Operation: "select",
        From:      "incidents",
        Columns:   "id,title,status,priority,created_at,assignee_id,user.user_name",
        CrossJoin: []string{"user"},
        Where:     buildWhereFromFilter(filter),
        OrderBy:   map[string]string{"created_at": "desc"},
        Pagination: dal.Pagination{
            Type:  "cursor",
            Limit: filter.PageSize,
        },
    }

    // Send to DAL via NATS — DAL compiles, executes, encodes, returns MsgPack
    return s.dal.List(ctx, "incidents", qs)
}
```

---

## Entity Service — GET with L1 Cache

```go
func (s *IncidentService) GetIncident(ctx context.Context, id string) ([]byte, error) {
    tenantID := tenant.MustIDFrom(ctx)
    cacheKey := fmt.Sprintf("%s:incidents:%s", tenantID, id)

    // Step 1: Check L1 freecache
    if cached, err := s.l1Cache.Get([]byte(cacheKey)); err == nil {
        return cached, nil // L1 hit — return immediately
    }

    // Step 2: L1 miss — ask DAL (which checks L2 Dragonfly before DB)
    result, err := s.dal.Get(ctx, "incidents", id)
    if err != nil {
        return nil, fmt.Errorf("getting incident %s: %w", id, err)
    }

    // Step 3: Populate L1 cache (60s TTL)
    _ = s.l1Cache.Set([]byte(cacheKey), result, 60)

    return result, nil
}
```

---

## Entity Service — Write Operations

Writes go directly to DAL (no L1 cache involvement). DAL handles L2 invalidation
and publishes a NATS cache-invalidation event so entity services clear L1.

```go
func (s *IncidentService) CreateIncident(ctx context.Context, cmd CreateIncidentCmd) ([]byte, error) {
    data := map[string]any{
        "id":          uuid.New().String(),
        "title":       cmd.Title,
        "description": cmd.Description,
        "status":      "open",
        "priority":    cmd.Priority,
        "created_by":  cmd.UserID,
        "updated_by":  cmd.UserID,
    }

    result, err := s.dal.Create(ctx, "incidents", data)
    if err != nil {
        return nil, fmt.Errorf("creating incident: %w", err)
    }

    // Publish domain event (NOT cache event — DAL handles cache invalidation)
    s.publisher.PublishEvent(ctx, "incident.created", result)

    return result, nil
}
```

---

## Entity Service — Batch Transaction

For atomic multi-entity writes within a service's domain (e.g., create incident + audit entry):

```go
func (s *IncidentService) CreateIncidentWithAudit(ctx context.Context, cmd CreateIncidentCmd) error {
    ops := []dal.BatchOp{
        {
            Operation: "create",
            Table:     "incidents",
            Data: map[string]any{
                "id": uuid.New().String(), "title": cmd.Title,
                "status": "open", "created_by": cmd.UserID,
            },
        },
        {
            Operation: "create",
            Table:     "audit_entries",
            Data: map[string]any{
                "id": uuid.New().String(), "entity_type": "incident",
                "action": "created", "actor_id": cmd.UserID,
            },
        },
    }

    _, err := s.dal.Batch(ctx, ops)
    return err
}
```

---

## DAL Internal Pipeline (DAL service only)

Inside the DAL service (NOT in entity services):

```go
// DAL handler for list requests
func (h *DALHandler) HandleList(ctx context.Context, req *nats.Msg) {
    tenantID := nats.TenantIDFromHeader(req)
    tenantSchema := fmt.Sprintf("t_%s", tenantID[:8])

    var qs querybuilder.QueryStruct
    json.Unmarshal(req.Data, &qs)

    // 1. Enforce pagination defaults
    querybuilder.EnforcePagination(&qs)

    // 2. Compile QueryStruct → parameterized SQL
    compiled, err := querybuilder.Compile(qs, tenantSchema)

    // 3. Route: OLTP vs DuckDB analytics
    if compiled.IsAnalytics {
        result := h.executeAnalytics(ctx, tenantSchema, compiled)
    } else {
        result := h.executeOLTP(ctx, tenantSchema, compiled)
    }

    // 4. Resolve cross-joins if needed (bounded worker pool)
    if len(compiled.CrossJoins) > 0 {
        result = crossjoin.ResolveCrossJoins(ctx, result, compiled.CrossJoins, h.resolver, 4)
    }

    // 5. Encode as MsgPack columnar
    msgpackBytes := encoding.EncodeColumnar(result, columns, pagination)

    // 6. Reply via NATS
    req.Respond(msgpackBytes)
}
```

---

## DAL Internal — GET with L2 Cache Check

```go
func (h *DALHandler) HandleGet(ctx context.Context, req *nats.Msg) {
    tenantID := nats.TenantIDFromHeader(req)
    var getReq GetRequest
    json.Unmarshal(req.Data, &getReq)

    cacheKey := fmt.Sprintf("%s:%s:%s", tenantID, getReq.Table, getReq.ID)

    // Check L2 Dragonfly
    if cached, err := h.dragonfly.Get(ctx, cacheKey); err == nil {
        req.Respond(cached) // L2 hit
        return
    }

    // L2 miss — execute SQL
    tenantSchema := fmt.Sprintf("t_%s", tenantID[:8])
    conn, _ := schema.AcquireForTenant(ctx, h.pool, tenantSchema)
    defer conn.Release()

    // Execute parameterized query
    row := conn.QueryRow(ctx, fmt.Sprintf(
        "SELECT * FROM %s.%s WHERE id = $1 AND is_deleted = false",
        tenantSchema, getReq.Table), getReq.ID)

    result := scanSingleRow(row)
    msgpackBytes := encoding.EncodeSingleRow(result)

    // Populate L2 cache (300s TTL)
    h.dragonfly.Set(ctx, cacheKey, msgpackBytes, 300*time.Second)

    req.Respond(msgpackBytes)
}
```

---

## Cache Invalidation Flow

```go
// DAL: After any write operation, invalidate L2 and notify entity services
func (h *DALHandler) afterWrite(ctx context.Context, tenantID, table, id string) {
    cacheKey := fmt.Sprintf("%s:%s:%s", tenantID, table, id)

    // 1. Invalidate L2 Dragonfly
    h.dragonfly.Del(ctx, cacheKey)

    // 2. Publish cache-invalidation event via NATS
    event := CacheInvalidationEvent{
        TenantID: tenantID,
        Table:    table,
        ID:       id,
    }
    h.publisher.PublishEvent(ctx,
        fmt.Sprintf("tenant.%s.dal.cache.event.invalidated", tenantID),
        event)
}

// Entity service: Subscribe to cache-invalidation events, clear L1
func (s *IncidentService) HandleCacheInvalidation(ctx context.Context, msg *nats.Msg) error {
    var event CacheInvalidationEvent
    json.Unmarshal(msg.Data, &event)

    cacheKey := fmt.Sprintf("%s:%s:%s", event.TenantID, event.Table, event.ID)
    s.l1Cache.Del([]byte(cacheKey))
    return nil
}
```

---

## DAL Service — cmd/main.go Template

The DAL runs as a **standalone service** (`services/data-access-layer/`).
It is the ONLY service that connects to PostgreSQL and Dragonfly.

```go
// services/data-access-layer/cmd/server/main.go
package main

import (
    "context"
    "log/slog"
    "os/signal"
    "syscall"
    "time"

    "github.com/coocood/freecache"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/nats-io/nats.go"
    "github.com/redis/go-redis/v9"
)

const serviceName = "data-access-layer"

func main() {
    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()

    cfg := loadConfig()
    logger := slog.Default()

    // 1. Connect to PostgreSQL (DAL is the SOLE pgxpool client)
    pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
    if err != nil {
        logger.Error("connecting to PostgreSQL", "error", err)
        return
    }
    defer pool.Close()

    // 2. Connect to Dragonfly (L2 cache)
    dragonfly := redis.NewClient(&redis.Options{
        Addr:     cfg.DragonflyURL,
        PoolSize: 50,
    })
    defer dragonfly.Close()

    // 3. Connect to NATS
    nc, err := nats.Connect(cfg.NATSURL)
    if err != nil {
        logger.Error("connecting to NATS", "error", err)
        return
    }
    defer nc.Close()

    js, _ := nc.JetStream()

    // 4. Ensure DAL event stream (for cache-invalidation events)
    js.AddStream(&nats.StreamConfig{
        Name:      "DATA_ACCESS_LAYER",
        Subjects:  []string{"tenant.*.dal.*.event.>"},
        Retention: nats.WorkQueuePolicy,
        Storage:   nats.FileStorage,
    })

    // 5. Wire DAL handlers
    handler := NewDALHandler(pool, dragonfly, js, logger)

    // 6. Register NATS request handlers (core NATS QueueSubscribe)
    nc.QueueSubscribe("tenant.*.dal.*.request.get",       "dal-get",       handler.HandleGet)
    nc.QueueSubscribe("tenant.*.dal.*.request.list",      "dal-list",      handler.HandleList)
    nc.QueueSubscribe("tenant.*.dal.*.request.analytics", "dal-analytics", handler.HandleAnalytics)
    nc.QueueSubscribe("tenant.*.dal.*.request.create",    "dal-create",    handler.HandleCreate)
    nc.QueueSubscribe("tenant.*.dal.*.request.update",    "dal-update",    handler.HandleUpdate)
    nc.QueueSubscribe("tenant.*.dal.*.request.delete",    "dal-delete",    handler.HandleDelete)
    nc.QueueSubscribe("tenant.*.dal.request.batch",       "dal-batch",     handler.HandleBatch)

    logger.Info("DAL service started", "nats", cfg.NATSURL, "db", cfg.DatabaseURL)
    <-ctx.Done()
    nc.Drain()
}
```

---

## DAL Service Package Structure

```
services/data-access-layer/
├── cmd/server/main.go              # pgxpool + Dragonfly + NATS wiring
├── internal/
│   ├── querybuilder/               # QueryStruct types, Compile(), EnforcePagination()
│   ├── encoding/                   # EncodeColumnar(), DecodeColumnar(), MsgPack
│   ├── crossjoin/                  # EntityResolver, ResolveCrossJoins() worker pool
│   ├── schema/                     # AcquireForTenant(), sanitizeSchema()
│   ├── handler/                    # NATS request handlers (get, list, analytics, create, update, delete, batch)
│   └── cache/                      # Dragonfly L2 adapter
├── migrations/                     # ALL entity table migrations (DAL owns all DDL)
└── config/config.go                # PostgreSQL DSN, Dragonfly URL, NATS URL
```

**DAL is the ONLY service with pgxpool, Dragonfly client, and SQL execution logic.**

---

## Entity Service Package Structure (NO postgres adapter)

```
services/<entity-service>/
├── cmd/server/main.go              # NATS + freecache init (NO pgxpool)
├── internal/
│   ├── domain/model/               # Domain entities
│   ├── domain/service/             # Pure domain logic
│   ├── application/                # Use cases — calls dal.Client
│   ├── ports/
│   │   ├── inbound/                # NATS request handlers
│   │   └── outbound/
│   │       ├── dal_client.go       # DAL client interface (replaces repository)
│   │       └── event_pub.go        # NATS event publisher
│   └── adapters/
│       ├── inbound/nats/           # NATS subscriber/responder
│       └── outbound/
│           ├── nats/               # NATS publisher, DAL client impl
│           └── cache/              # freecache L1 adapter
└── config/config.go
```

**NO `adapters/outbound/postgres/` directory in entity services.**

---

## Common Mistakes

1. **Importing pgx/pgxpool in entity services** — FORBIDDEN. Only DAL imports pgx.
2. **Compiling QueryStruct to SQL in entity services** — entity services BUILD QueryStruct JSON, DAL compiles it.
3. **Bypassing L1 cache for GET-by-ID** — always check freecache first, then call DAL.
4. **Writing directly to L2 Dragonfly from entity services** — only DAL manages L2. Entity services only manage L1.
5. **Not subscribing to cache-invalidation events** — L1 becomes stale without invalidation.
6. **Using batch for cross-service operations** — batch is for multi-entity writes within ONE service's domain tables. Cross-service coordination uses NATS events (saga pattern).
7. **Returning domain structs from application layer** — return MsgPack `[]byte` from DAL pass-through. Only decode when business logic needs individual fields.
