---
name: pg-crossjoin-worker
description: >
  App-layer cross-join resolution for the platform's schema-per-tenant
  PostgreSQL 18 data access layer. SQL-level JOINs across entities are
  forbidden. When a QueryStruct specifies cross_join entities (e.g. user,
  asset), the primary query runs first, then reference IDs are collected
  and resolved in parallel via a BOUNDED worker-pool goroutine pattern.
  Covers: EntityResolver interface, ResolveCrossJoins() with worker pool,
  ID collection per entity, result merging back into primary rows, and
  the appendCrossJoinColumns() helper.
  Unbounded goroutines (one per row or per ID) are strictly forbidden.
  Keywords: cross-join, app-layer join, worker pool, goroutine, bounded
  concurrency, EntityResolver, parallel fetch, no SQL JOIN, PostgreSQL 18.
---

> **SCOPE: DAL SERVICE ONLY** — These patterns run INSIDE the `data-access-layer` service.
> Entity services NEVER use pgxpool, AcquireForTenant, or execute SQL directly.
> Entity services use the `/dal-service-patterns` skill to communicate with DAL via NATS.
> If you are implementing an entity service (identity, incident-core, etc.), STOP and use `/dal-service-patterns` instead.

## When to Activate
- Implementing cross-entity data resolution after a primary SQL query
- Building or reviewing any worker-pool pattern for parallel data fetching
- Extending QueryStruct execution with new joinable entity types

Used by: database-architect, code-generator (DAL service only)

---

## Core Rule

**There are no SQL JOINs across entities.** When `QueryStruct.CrossJoin` contains
entity names (e.g. `["user", "asset"]`):

1. Run the primary SQL query (incidents only).
2. Collect all unique reference IDs per entity from the result rows.
3. Fetch each entity's records in parallel using a **bounded worker pool**.
4. Merge fetched records into primary rows by matching `{entity}_id`.
5. Encode the merged result as column-oriented MsgPack.

---

## EntityResolver Interface

```go
// internal/crossjoin/resolver.go (inside data-access-layer service)
package crossjoin

import "context"

// EntityResolver fetches a batch of records for a given entity by ID list.
// Each service registers its own resolver; the cross-join engine is generic.
type EntityResolver interface {
    // FetchByIDs returns a map of id → record fields for the given entity and IDs.
    // Returns only found records; missing IDs are silently absent from the map.
    FetchByIDs(ctx context.Context, entity string, ids []string) (map[string]map[string]any, error)
}
```

---

## ResolveCrossJoins — Bounded Worker Pool

```go
// internal/crossjoin/resolver.go (inside data-access-layer service)
package crossjoin

import (
    "context"
    "fmt"
    "sync"
)

// ResolveCrossJoins resolves cross-join entities using a bounded worker pool.
// primaryRows: result from primary SQL query as []map[string]any
// joinSpecs:   entity names from QueryStruct.CrossJoin (e.g. ["user","asset"])
// resolver:    implementation that fetches records by entity + ID list
// maxWorkers:  goroutine concurrency cap — NEVER pass 0 or unbounded value
//
// Returns primaryRows with cross-join fields merged in as "entity.field" keys.
func ResolveCrossJoins(
    ctx context.Context,
    primaryRows []map[string]any,
    joinSpecs []string,
    resolver EntityResolver,
    maxWorkers int,
) ([]map[string]any, error) {
    if len(joinSpecs) == 0 || len(primaryRows) == 0 {
        return primaryRows, nil
    }

    if maxWorkers <= 0 {
        maxWorkers = 4 // safe default — never unbounded
    }

    // Step 1: Collect unique IDs per entity from primary rows
    idSets := make(map[string]map[string]struct{}, len(joinSpecs))
    for _, spec := range joinSpecs {
        idSets[spec] = make(map[string]struct{})
    }
    for _, row := range primaryRows {
        for _, spec := range joinSpecs {
            if val, ok := row[spec+"_id"]; ok && val != nil {
                idSets[spec][fmt.Sprintf("%v", val)] = struct{}{}
            }
        }
    }

    // Step 2: Build jobs (one per entity with collected IDs)
    type job struct {
        entity string
        ids    []string
    }
    type result struct {
        entity string
        data   map[string]map[string]any // id → fields
        err    error
    }

    var jobs []job
    for _, spec := range joinSpecs {
        if len(idSets[spec]) == 0 {
            continue
        }
        ids := make([]string, 0, len(idSets[spec]))
        for id := range idSets[spec] {
            ids = append(ids, id)
        }
        jobs = append(jobs, job{spec, ids})
    }

    if len(jobs) == 0 {
        return primaryRows, nil
    }

    // Step 3: Bounded worker pool
    jobCh := make(chan job, len(jobs))
    resCh := make(chan result, len(jobs))

    var wg sync.WaitGroup
    actualWorkers := maxWorkers
    if actualWorkers > len(jobs) {
        actualWorkers = len(jobs) // no idle goroutines
    }

    for i := 0; i < actualWorkers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for j := range jobCh {
                data, err := resolver.FetchByIDs(ctx, j.entity, j.ids)
                resCh <- result{j.entity, data, err}
            }
        }()
    }

    for _, j := range jobs {
        jobCh <- j
    }
    close(jobCh)

    go func() {
        wg.Wait()
        close(resCh)
    }()

    // Step 4: Collect entity caches
    entityCache := make(map[string]map[string]map[string]any) // entity → id → fields
    for r := range resCh {
        if r.err != nil {
            return nil, fmt.Errorf("cross-join fetch for %s: %w", r.entity, r.err)
        }
        entityCache[r.entity] = r.data
    }

    // Step 5: Merge into primary rows as "entity.field" keys
    for i, row := range primaryRows {
        for _, spec := range joinSpecs {
            if val, ok := row[spec+"_id"]; ok && val != nil {
                id := fmt.Sprintf("%v", val)
                if record, found := entityCache[spec][id]; found {
                    for k, v := range record {
                        primaryRows[i][spec+"."+k] = v
                    }
                }
            }
        }
    }

    return primaryRows, nil
}
```

---

## Appending Cross-Join Columns to Output Column List

After merging, extend the SQL columns list with the dotted cross-join fields
that were requested in `QueryStruct.Columns`.

```go
// internal/crossjoin/columns.go (inside data-access-layer service)
package crossjoin

import "strings"

// AppendCrossJoinColumns extracts dotted column names (e.g. "user.user_name")
// from the original QueryStruct columns string and appends them to sqlCols.
// Only columns whose entity prefix appears in joinSpecs are included.
func AppendCrossJoinColumns(sqlCols []string, qsColumns string, joinSpecs []string) []string {
    entitySet := make(map[string]struct{}, len(joinSpecs))
    for _, e := range joinSpecs {
        entitySet[e] = struct{}{}
    }
    for _, col := range strings.Split(qsColumns, ",") {
        col = strings.TrimSpace(col)
        if idx := strings.Index(col, "."); idx > 0 {
            entity := col[:idx]
            if _, ok := entitySet[entity]; ok {
                sqlCols = append(sqlCols, col)
            }
        }
    }
    return sqlCols
}
```

---

## Integration: DAL Handler with Cross-Join Resolution

```go
// internal/handler/handler.go — HandleList shows where cross-join fits in the DAL pipeline
func (h *Handler) HandleList(msg *nats.Msg) {
    req, _ := h.parser.ParseListRequest(msg.Data)
    h.parser.Validate(req.Query)

    compiler.EnforcePagination(req.Query)
    compiled, err := h.compiler.Compile(req.Query, req.TenantSchema)
    if err != nil { h.replyError(msg, err); return }

    // Execute via OLTP or DuckDB
    rows, err := h.executor.Execute(ctx, req.TenantSchema, compiled)
    if err != nil { h.replyError(msg, err); return }
    defer rows.Close()

    results, sqlColumns, err := scanToMaps(rows)
    if err != nil { h.replyError(msg, err); return }

    // App-layer cross-join: resolve after primary query, bounded workers
    if len(compiled.CrossJoins) > 0 {
        results, err = h.crossjoin.Resolve(ctx, results, compiled.CrossJoins, 4)
        if err != nil { h.replyError(msg, err); return }
        sqlColumns = crossjoin.AppendCrossJoinColumns(sqlColumns, req.Query.Columns, compiled.CrossJoins)
    }

    pagination, results := encoding.BuildCursorMeta(results, req.Query.Pagination.Limit)
    msgpackBytes, _ := encoding.EncodeColumnar(results, sqlColumns, pagination)
    msg.Respond(msgpackBytes)
}
```

---

## Anti-Patterns (All Forbidden)

```go
// BAD: Unbounded goroutine per row
for _, row := range primaryRows {
    go func(r map[string]any) { /* fetch user */ }(row) // UNBOUNDED
}

// BAD: SQL JOIN across entities
rows, _ := conn.Query(ctx, `
    SELECT i.id, u.user_name
    FROM incidents i
    JOIN users u ON u.id = i.assignee_id  -- FORBIDDEN
`)

// BAD: Sequential fetch (no parallelism, defeats the purpose)
for _, id := range userIDs {
    user, _ := fetchUser(ctx, id)  // N+1 query problem
}
```

---

## Worker Count Guidelines

| Scenario | Recommended `maxWorkers` |
|----------|--------------------------|
| 1–2 cross-join entities (typical) | 2–4 |
| 3–5 entities | 4–6 |
| High-throughput service | 4–8 |
| Never exceed | 16 |

Pass `maxWorkers` from service config — do not hardcode beyond defaults.

---

## Common Mistakes

1. **Spawning one goroutine per row** — creates thousands of goroutines under load. Always use the worker pool pattern.
2. **Writing SQL JOINs for cross-entity data** — forbidden. Compile() strips dotted columns from SQL for this reason.
3. **Not appending cross-join columns to the output column list** — MsgPack encoder skips fields not in the column list.
4. **Ignoring missing IDs in entity cache** — `FetchByIDs` may return fewer records than requested (deleted/missing refs). Merge must handle absent entries gracefully.
5. **Passing `maxWorkers = 0`** — defaults to 4 in the implementation, but callers should always pass an explicit configured value.
6. **Using FOREIGN KEY constraints** — the platform has NO FK constraints anywhere. `assignee_id` is a plain UUID column. The batch query uses `WHERE id = ANY($1)`, not a JOIN. Missing references return nil, not an error.

---

## Implemented Cross-Join Pipeline (DAL Internal)

The cross-join is now fully wired in the DAL service. Here is the actual implementation flow:

### Client SDK (`pkg/dal`)
```go
// Entity service builds QueryStruct with cross-join
qs := dal.NewSelect("incidents", "id", "status", "assignee.user_name", "assignee.email").
    WithCrossJoin("assignee").
    Where("status", "eq", "open")
result, err := dalClient.Execute(ctx, tenantID, qs)
```

### DAL Compiler (`internal/compiler/compiler.go`)
`splitColumns()` separates dotted columns from SQL columns:
- Input columns: `["id", "status", "assignee.user_name", "assignee.email"]`
- CrossJoin entities: `["assignee"]`
- Output SQL columns: `["id", "status", "assignee_id"]` (FK field auto-added)
- Output CrossJoinSpecs: `[{Entity:"assignee", FKField:"assignee_id", Table:"users", Columns:["user_name","email"]}]`

Entity-to-table mapping:
```go
var entityTableMap = map[string]string{
    "user": "users", "assignee": "users", "requester": "users",
    "created_by": "users", "updated_by": "users",
    "category": "categories", "group": "groups",
    "location": "locations", "department": "departments",
}
```

### DAL Handler (`internal/handler/handler.go`)
After primary query returns rows, `resolveCrossJoins()`:
1. Finds FK column index in result (e.g., `assignee_id` at index 2)
2. Collects unique FK values from all rows
3. Acquires tenant-scoped connection
4. Calls `resolver.ResolveBatch()` — single `SELECT id, user_name, email FROM users WHERE id = ANY($1)`
5. Merges: `row["assignee.user_name"] = refData[assigneeID]["user_name"]`
6. Appends dotted columns to output column list

### DAL Resolver (`internal/crossjoin/resolver.go`)
`ResolveBatch()` executes ONE query per cross-join entity:
```sql
SELECT id, user_name, email FROM t_{8hex}.users WHERE id = ANY($1) AND is_deleted = false
```
Returns `map[id]map[column]value` — NO SQL JOIN, NO FOREIGN KEY.

### Key Invariants
- `assignee_id` is a plain UUID column — NO FK CONSTRAINT in the database
- The batch query uses `WHERE id = ANY($1)` — a simple IN-list, NOT a JOIN
- Missing references (dangling IDs) return nil in the merged result — no error
- One query per cross-join entity, NOT per row (avoids N+1)
