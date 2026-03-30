---
name: dal-service-patterns
description: >
  Data Access Layer (DAL) communication patterns for the platform's centralized
  database service. Entity services NEVER touch PostgreSQL directly — they build
  QueryStruct MsgPack, send it via NATS request-reply to DAL, and receive MsgPack
  columnar responses. Covers: DAL NATS request-reply flow, QueryStruct building
  in entity services, MsgPack response pass-through, L1 freecache check before
  DAL call, batch transaction requests, DAL internal execution pipeline, and
  cache-invalidation event handling.
  Keywords: DAL, data-access-layer, QueryStruct, NATS request-reply, MsgPack,
  freecache, L1 cache, entity service, centralized database, tenant isolation.
---

## When to Activate
- When entity services need to read or write data (ALL CRUD operations go through DAL)
- When building QueryStruct MsgPack for list/analytics queries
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
1. Check L1 freecache  ──miss──▶ 2. Receive NATS request (raw MsgPack bytes)
                                  3. parser/ → parse MsgPack into internal QueryStruct
                                  4. Check L2 Dragonfly  ──miss──▶ 5. pool/tenant.go → AcquireForTenant
                                                                    6. compiler/ → QueryStruct → SQL
                                                                    7. executor/router.go → OLTP or DuckDB
                                                                    8. executor/ → Execute SQL
                                  9. encoding/ → pgx.Rows → MsgPack columnar
◀──────────────────────────────  10. Reply via NATS (MsgPack bytes)
11. Populate L1 cache
12. Return MsgPack to caller
```

---

## CRITICAL: MsgPack Input, Not Go Structs

DAL receives **raw MsgPack bytes** from NATS `msg.Data`. It parses them into its own
**internal types** (`internal/parser/querystruct.go`). DAL NEVER imports `pkg/dal` —
`pkg/dal` is the **client SDK** for entity services. The two sides of the NATS
boundary have separate type definitions:

| Side | Package | Types | Purpose |
|------|---------|-------|---------|
| Entity services | `pkg/dal` | `QueryStruct`, `BatchOp`, `Result` | Client SDK — builds MsgPack, decodes MsgPack |
| DAL service | `internal/parser` | `QueryStruct`, `BatchRequest` | Server-side — parses MsgPack, owns validation |

**Why separate types?** DAL is generic and entity-agnostic. Its internal types may
evolve independently (e.g., adding optimizer hints, query plan caching) without
changing the client SDK contract. The MsgPack wire format is the contract, not Go types.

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
    Operation string         `msgpack:"operation"` // "create", "update", "delete"
    Table     string         `msgpack:"table"`
    ID        string         `msgpack:"id,omitempty"`
    Data      map[string]any `msgpack:"data,omitempty"`
    Version   int            `msgpack:"version,omitempty"`
}
```

---

## Entity Service — Building QueryStruct (NOT Compiling)

Entity services build the QueryStruct MsgPack and send it to DAL.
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

    // Send to DAL via NATS — DAL parses MsgPack, compiles, executes, encodes, returns MsgPack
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

Inside the DAL service (NOT in entity services). DAL receives raw MsgPack bytes,
parses with its own internal types, and processes through the execution pipeline:

```go
// internal/handler/handler.go — NATS handler receives raw MsgPack bytes
func (h *Handler) HandleList(msg *nats.Msg) {
    // 1. Parse raw MsgPack → internal QueryStruct (parser/ package)
    req, err := h.parser.ParseListRequest(msg.Data)
    // req.TenantID, req.Table, req.Query are DAL-internal types

    // 2. Validate the parsed QueryStruct (parser/validator.go)
    if err := h.parser.Validate(req.Query); err != nil { ... }

    // 3. Enforce pagination defaults (compiler/ package)
    compiler.EnforcePagination(req.Query)

    // 4. Compile QueryStruct → parameterized SQL (compiler/ package)
    compiled, err := h.compiler.Compile(req.Query, req.TenantSchema)

    // 5. Route: OLTP vs DuckDB analytics (executor/router.go)
    var rows pgx.Rows
    if compiled.IsAnalytics {
        rows, err = h.executor.Analytics(ctx, req.TenantSchema, compiled)
    } else {
        rows, err = h.executor.OLTP(ctx, req.TenantSchema, compiled)
    }

    // 6. Resolve cross-joins if needed (crossjoin/ package)
    results, columns := scanToMaps(rows)
    if len(compiled.CrossJoins) > 0 {
        results, err = h.crossjoin.Resolve(ctx, results, compiled.CrossJoins, 4)
        columns = crossjoin.AppendCrossJoinColumns(columns, req.Query.Columns, compiled.CrossJoins)
    }

    // 7. Encode as MsgPack columnar (encoding/ package)
    msgpackBytes, err := encoding.EncodeColumnar(results, columns, pagination)

    // 8. Reply via NATS
    msg.Respond(msgpackBytes)
}
```

---

## DAL Internal — GET with L2 Cache Check

```go
// internal/handler/handler.go
func (h *Handler) HandleGet(msg *nats.Msg) {
    req, _ := h.parser.ParseGetRequest(msg.Data)
    cacheKey := fmt.Sprintf("%s:%s:%s", req.TenantID, req.Table, req.ID)

    // Check L2 Dragonfly (cache/ package)
    if cached, err := h.cache.Get(ctx, cacheKey); err == nil {
        msg.Respond(cached) // L2 hit
        return
    }

    // L2 miss — acquire tenant connection (pool/ package)
    conn, _ := h.pool.AcquireForTenant(ctx, req.TenantSchema)
    defer conn.Release()

    // Execute parameterized query
    row := conn.QueryRow(ctx, fmt.Sprintf(
        "SELECT * FROM %s WHERE id = $1 AND is_deleted = false", req.Table), req.ID)

    result, columns := scanSingleRow(row)
    msgpackBytes := encoding.EncodeSingleRow(result, columns)

    // Populate L2 cache (300s TTL)
    h.cache.Set(ctx, cacheKey, msgpackBytes, 300*time.Second)

    msg.Respond(msgpackBytes)
}
```

---

## Cache Invalidation Flow

```go
// internal/cache/invalidator.go — DAL publishes after any write
func (inv *Invalidator) AfterWrite(ctx context.Context, tenantID, table, id string) {
    cacheKey := fmt.Sprintf("%s:%s:%s", tenantID, table, id)

    // 1. Invalidate L2 Dragonfly
    inv.dragonfly.Del(ctx, cacheKey)

    // 2. Publish cache-invalidation event via NATS
    event := CacheInvalidationEvent{TenantID: tenantID, Table: table, ID: id}
    inv.publisher.PublishEvent(ctx,
        fmt.Sprintf("tenant.%s.dal.cache.event.invalidated", tenantID), event)
}

// Entity service: Subscribe to cache-invalidation events, clear L1
func (s *IncidentService) HandleCacheInvalidation(ctx context.Context, msg *nats.Msg) error {
    var event CacheInvalidationEvent
    msgpack.Unmarshal(msg.Data, &event)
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
// services/data-access-layer/cmd/data-access-layer/main.go
package main

import (
    "context"
    "log/slog"
    "os/signal"
    "syscall"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/nats-io/nats.go"
    "github.com/redis/go-redis/v9"

    "github.com/motadata/platform/services/data-access-layer/internal/cache"
    "github.com/motadata/platform/services/data-access-layer/internal/compiler"
    "github.com/motadata/platform/services/data-access-layer/internal/crossjoin"
    "github.com/motadata/platform/services/data-access-layer/internal/executor"
    "github.com/motadata/platform/services/data-access-layer/internal/handler"
    "github.com/motadata/platform/services/data-access-layer/internal/parser"
    "github.com/motadata/platform/services/data-access-layer/internal/pool"
    "github.com/motadata/platform/services/data-access-layer/internal/config"
)

func main() {
    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()

    cfg := config.Load()
    logger := slog.Default()

    // 1. Pool manager — one pgxpool.Pool per app-database (NOT per tenant)
    poolMgr, err := pool.NewManager(ctx, cfg.Databases)
    if err != nil { logger.Error("pool init", "error", err); return }
    defer poolMgr.Close()

    // 2. Dragonfly L2 cache
    dragonfly := redis.NewClient(&redis.Options{Addr: cfg.DragonflyURL, PoolSize: 50})
    defer dragonfly.Close()

    // 3. NATS connection
    nc, err := nats.Connect(cfg.NATSURL)
    if err != nil { logger.Error("nats", "error", err); return }
    defer nc.Close()
    js, _ := nc.JetStream()

    // 4. Ensure DAL event stream
    js.AddStream(&nats.StreamConfig{
        Name:      "DATA_ACCESS_LAYER",
        Subjects:  []string{"tenant.*.dal.*.event.>"},
        Retention: nats.WorkQueuePolicy,
        Storage:   nats.FileStorage,
    })

    // 5. Wire internal components
    p := parser.New()
    c := compiler.New()
    exec := executor.New(poolMgr)
    cj := crossjoin.NewResolver(poolMgr)
    l2 := cache.NewDragonfly(dragonfly)
    inv := cache.NewInvalidator(l2, js)

    h := handler.New(p, c, exec, cj, l2, inv, logger)

    // 6. Register NATS request handlers (core NATS QueueSubscribe)
    nc.QueueSubscribe("tenant.*.dal.*.request.get",       "dal-get",       h.HandleGet)
    nc.QueueSubscribe("tenant.*.dal.*.request.list",      "dal-list",      h.HandleList)
    nc.QueueSubscribe("tenant.*.dal.*.request.analytics", "dal-analytics", h.HandleAnalytics)
    nc.QueueSubscribe("tenant.*.dal.*.request.create",    "dal-create",    h.HandleCreate)
    nc.QueueSubscribe("tenant.*.dal.*.request.update",    "dal-update",    h.HandleUpdate)
    nc.QueueSubscribe("tenant.*.dal.*.request.delete",    "dal-delete",    h.HandleDelete)
    nc.QueueSubscribe("tenant.*.dal.request.batch",       "dal-batch",     h.HandleBatch)

    logger.Info("DAL service started", "nats", cfg.NATSURL)
    <-ctx.Done()
    nc.Drain()
}
```

---

## DAL Service Package Structure (CANONICAL)

```
services/data-access-layer/
├── cmd/data-access-layer/
│   └── main.go                     # Wires: pools, dragonfly, NATS, OTel, graceful shutdown
│
├── internal/
│   ├── config/
│   │   └── config.go               # DAL-specific config: DB URLs per app-db, Dragonfly addr, pool sizes, TTLs
│   │
│   ├── parser/
│   │   ├── querystruct.go          # MsgPack bytes → internal QueryStruct (DAL's OWN types, NOT pkg/dal)
│   │   ├── validator.go            # Validates parsed QueryStruct: allowed ops, required fields, injection guard
│   │   └── parser_test.go
│   │
│   ├── compiler/
│   │   ├── compiler.go             # Internal QueryStruct → parameterized SQL (SELECT/INSERT/UPDATE/DELETE)
│   │   ├── where.go                # WHERE clause compilation (AND/OR/all operators)
│   │   ├── pagination.go           # EnforcePagination(), cursor vs offset compilation
│   │   ├── groupby.go              # GROUP BY + HAVING compilation
│   │   └── compiler_test.go
│   │
│   ├── pool/
│   │   ├── manager.go              # PoolManager: one pgxpool.Pool per app-database (NOT per tenant)
│   │   ├── tenant.go               # AcquireForTenant: acquire conn → SET search_path = t_{8hex} → return
│   │   └── manager_test.go
│   │
│   ├── executor/
│   │   ├── executor.go             # Executor interface: Execute(ctx, compiled) → pgx.Rows
│   │   ├── oltp.go                 # Standard PG execution for SELECT/INSERT/UPDATE/DELETE
│   │   ├── analytics.go            # DuckDB execution: SET force_duckdb_execution = true → run query
│   │   ├── router.go               # Routes: if IsAnalytics → analytics.go, else → oltp.go
│   │   ├── batch.go                # BEGIN → execute N compiled queries → COMMIT/ROLLBACK
│   │   └── executor_test.go
│   │
│   ├── crossjoin/
│   │   ├── resolver.go             # Bounded worker pool for cross-entity resolution (no SQL JOINs)
│   │   ├── columns.go              # AppendCrossJoinColumns helper
│   │   └── resolver_test.go
│   │
│   ├── cache/
│   │   ├── dragonfly.go            # L2 Dragonfly client: Get before DB, Set after DB
│   │   ├── invalidator.go          # On write: delete L2 key → publish NATS cache-invalidation event
│   │   └── cache_test.go
│   │
│   ├── encoding/
│   │   ├── columnar.go             # pgx.Rows → ColumnarResult{columns, types, data} → MsgPack bytes
│   │   ├── single.go               # Single-row encoding for GET-by-ID responses
│   │   ├── decoder.go              # MsgPack → ColumnarResult (for internal use)
│   │   └── encoding_test.go
│   │
│   ├── handler/
│   │   ├── handler.go              # NATS QueueSubscribe handlers: get, list, analytics, create, update, delete, batch
│   │   ├── middleware.go            # NATS handler middleware: logging, tracing, tenant extraction, metrics
│   │   └── handler_test.go
│   │
│   ├── tenant/
│   │   ├── provisioner.go          # CREATE SCHEMA t_{8hex}, run migrations, register in _mgmt.tenant_registry
│   │   ├── registry.go             # Lookup tenant schema name from tenant_id
│   │   └── provisioner_test.go
│   │
│   └── migration/
│       ├── runner.go               # golang-migrate runner: applies migrations across all tenant schemas
│       └── runner_test.go
│
├── migrations/
│   └── *.sql                       # Migration files (UP/DOWN pairs)
│
└── go.mod                          # Only service that imports pgx/pgxpool and dragonfly client
```

**DAL is the ONLY service with pgxpool, Dragonfly client, and SQL execution logic.**

---

## Entity Service Package Structure (NO postgres adapter)

```
services/<entity-service>/
├── cmd/<service-name>/main.go      # NATS + freecache init (NO pgxpool)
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
2. **DAL importing pkg/dal** — FORBIDDEN. DAL has its own internal types. `pkg/dal` is the client SDK for entity services.
3. **Compiling QueryStruct to SQL in entity services** — entity services BUILD QueryStruct MsgPack, DAL compiles it.
4. **Bypassing L1 cache for GET-by-ID** — always check freecache first, then call DAL.
5. **Writing directly to L2 Dragonfly from entity services** — only DAL manages L2. Entity services only manage L1.
6. **Not subscribing to cache-invalidation events** — L1 becomes stale without invalidation.
7. **Using batch for cross-service operations** — batch is for multi-entity writes within ONE service's domain tables. Cross-service coordination uses NATS events (saga pattern).
8. **Returning domain structs from application layer** — return MsgPack `[]byte` from DAL pass-through. Only decode when business logic needs individual fields.
9. **DAL handler parsing into pkg/dal types** — DAL must use its own internal parser types, keeping the NATS boundary clean.

---

## Cross-Join Usage in Entity Services

Entity services request cross-entity data via `CrossJoin` in QueryStruct. DAL resolves it
using batch queries (NOT SQL JOINs — see `/pg-crossjoin-worker` for DAL internals).

```go
// Entity service: list incidents with assignee name resolved
func (s *IncidentService) ListWithAssignee(ctx context.Context, filter IncidentFilter) ([]byte, error) {
    qs := dal.QueryStruct{
        Operation: "select",
        From:      "incidents",
        Columns:   "id,title,status,assignee.user_name,assignee.email",
        CrossJoin: []string{"assignee"},
        Where:     buildWhereFromFilter(filter),
        OrderBy:   map[string]string{"created_at": "desc"},
        Pagination: dal.Pagination{Type: "cursor", Limit: filter.PageSize},
    }
    return s.dal.List(ctx, "incidents", qs)
}
```

**How it works end-to-end:**
1. Entity service builds QueryStruct with dotted columns (`assignee.user_name`) and `CrossJoin: ["assignee"]`
2. DAL compiler splits columns: SQL gets `[id, title, status, assignee_id]`, cross-join gets `[assignee.user_name, assignee.email]`
3. DAL runs primary query: `SELECT id, title, status, assignee_id FROM incidents WHERE ...`
4. DAL runs batch resolution: `SELECT id, user_name, email FROM users WHERE id = ANY($1)` (NOT a JOIN)
5. DAL merges in Go memory and returns MsgPack columnar with all columns including dotted ones
6. Entity service passes MsgPack through to caller — no decoding needed

**Key rules:**
- `assignee_id` is a plain UUID column — NO FOREIGN KEY constraint in the database
- Missing references (e.g., deleted user) return nil for the dotted columns — no error
- Entity services never see the resolution logic — they just add `CrossJoin` to QueryStruct
