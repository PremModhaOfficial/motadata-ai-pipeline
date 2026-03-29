---
name: pg-querybuilder-dsl
description: >
  MsgPack DSL (QueryStruct) specification and Go SQL compiler for the platform's
  dynamic query layer. Defines the QueryStruct MsgPack input shape (operation, from,
  columns, cross_join, where, order_by, group_by, pagination), all where
  operators (eq, neq, gt, gte, lt, lte, in, not_in, like, is_null, between),
  the Go Compile() function that generates parameterized SQL, mandatory
  pagination enforcement (default 100 rows, created_at DESC), and routing
  logic (OLTP vs DuckDB analytics based on group_by presence).
  Cross-join fields in columns are stripped from SQL and returned separately
  for app-layer resolution. No raw SQL from callers — always go through DSL.
  Keywords: QueryStruct, MsgPack DSL, query builder, parameterized SQL, pagination,
  cursor, offset, cross-join, analytics routing, DuckDB, Go, PostgreSQL 18,
  parser, compiler, internal types.
---

> **SCOPE: DAL SERVICE ONLY — internal/parser/ and internal/compiler/ packages.**
> Entity services BUILD QueryStruct MsgPack using `pkg/dal.QueryStruct` (client SDK types)
> and send it via NATS to DAL. DAL PARSES the raw MsgPack into its own internal types
> (`internal/parser/`) and COMPILES them to SQL (`internal/compiler/`).
> DAL NEVER imports `pkg/dal` — it has its own types.
> See `/dal-service-patterns` for entity service usage patterns.

## When to Activate
- Implementing or extending the QueryStruct JSON parser or SQL compiler
- Building any dynamic list/aggregate query endpoint
- Adding new where operators or pagination modes
- Routing queries between OLTP (pgx) and analytics (DuckDB)

Used by: database-architect, code-generator (all services build QueryStruct; only DAL compiles)

---

## QueryStruct MsgPack Wire Format

All dynamic queries use this MsgPack structure. **No raw SQL from callers.**
This is what entity services send over NATS as `msg.Data` (shown as equivalent JSON for readability -- transmitted as MsgPack binary):

```json
{
  "operation":  "select",
  "from":       "incidents",
  "columns":    "id,status,priority,comment,created_at,user.user_name,asset.asset_status",
  "cross_join": ["user", "asset"],
  "where": {
    "status":   {"eq": "open"},
    "priority": {"in": ["critical", "high"]},
    "created_at": {"gte": "2026-01-01T00:00:00Z"}
  },
  "order_by":   {"created_at": "desc"},
  "group_by":   [],
  "pagination": {
    "type":   "cursor",
    "cursor": "2026-03-01T10:00:00Z",
    "limit":  50
  }
}
```

### Fields Reference

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `operation` | string | yes | `select`, `insert`, `update`, `delete`, `aggregate` |
| `from` | string | yes | Primary table name — schema prefix added by compiler |
| `columns` | string | yes | Comma-separated; dotted = cross-join field (`user.user_name`) |
| `cross_join` | []string | no | Entity names resolved at **app layer** — never SQL JOIN |
| `where` | object | no | Column → operator object (see below) |
| `order_by` | object | no | Column → `"asc"` or `"desc"`; default `created_at desc` |
| `group_by` | []string | no | Triggers analytics (DuckDB) routing when non-empty |
| `pagination.type` | string | no | `"cursor"` or `"offset"`; default `"cursor"` |
| `pagination.cursor` | string | no | ISO8601 timestamp for cursor-based paging |
| `pagination.offset` | int | no | Row offset for offset-based paging |
| `pagination.limit` | int | no | Default **100**; max 1000 |

### Where Operators

```json
{"eq":      "value"}           // col = $n
{"neq":     "value"}           // col != $n
{"gt":      "value"}           // col > $n
{"gte":     "value"}           // col >= $n
{"lt":      "value"}           // col < $n
{"lte":     "value"}           // col <= $n
{"in":      ["a","b","c"]}     // col IN ($n, $n+1, ...)
{"not_in":  ["a","b"]}         // col NOT IN (...)
{"like":    "val%"}            // col LIKE $n
{"is_null": true}              // col IS NULL
{"is_null": false}             // col IS NOT NULL
{"between": ["2026-01-01","2026-03-31"]}  // col BETWEEN $n AND $n+1
```

---

## Two-Phase Processing: Parser → Compiler

### Phase 1: Parser (`internal/parser/`)

The parser receives raw MsgPack bytes from NATS `msg.Data` and produces DAL-internal types.
**DAL NEVER imports `pkg/dal`** — it has its own type definitions.

```go
// internal/parser/querystruct.go — DAL's OWN types (NOT pkg/dal)
package parser

import "github.com/vmihailenco/msgpack/v5"

// QueryStruct is DAL's internal representation of the query DSL.
// Parsed from raw MsgPack — NOT shared with entity services.
type QueryStruct struct {
    Operation  string            `msgpack:"operation"`
    From       string            `msgpack:"from"`
    Columns    string            `msgpack:"columns"`
    CrossJoin  []string          `msgpack:"cross_join"`
    Where      map[string]any    `msgpack:"where"`
    OrderBy    map[string]string `msgpack:"order_by"`
    GroupBy    []string          `msgpack:"group_by"`
    Pagination Pagination        `msgpack:"pagination"`
    Values     map[string]any    `msgpack:"values,omitempty"`   // for insert/update
    ID         string            `msgpack:"id,omitempty"`       // for get/update/delete
    Version    int               `msgpack:"version,omitempty"`  // for optimistic lock
    Analytics  bool              `msgpack:"analytics,omitempty"`
}

type Pagination struct {
    Type   string `msgpack:"type"`    // "cursor" | "offset"
    Cursor string `msgpack:"cursor"`
    Offset int    `msgpack:"offset"`
    Limit  int    `msgpack:"limit"`   // 0 → enforced to 100
}

// ListRequest is the envelope parsed from NATS msg.Data for list operations.
type ListRequest struct {
    TenantID     string       `msgpack:"tenant_id"`
    TenantSchema string       // derived: t_{tenant_id[:8]}
    Table        string       // extracted from Query.From
    Query        *QueryStruct // parsed from raw MsgPack
}

// ParseListRequest parses raw MsgPack bytes into a ListRequest.
func (p *Parser) ParseListRequest(data []byte) (*ListRequest, error) {
    var raw struct {
        TenantID string `msgpack:"tenant_id"`
        Query    []byte `msgpack:"query"`
    }
    if err := msgpack.Unmarshal(data, &raw); err != nil {
        return nil, fmt.Errorf("parser: invalid MsgPack: %w", err)
    }

    var qs QueryStruct
    if err := msgpack.Unmarshal(raw.Query, &qs); err != nil {
        return nil, fmt.Errorf("parser: invalid QueryStruct: %w", err)
    }

    return &ListRequest{
        TenantID:     raw.TenantID,
        TenantSchema: fmt.Sprintf("t_%s", raw.TenantID[:8]),
        Table:        qs.From,
        Query:        &qs,
    }, nil
}
```

```go
// internal/parser/validator.go
package parser

// Validate checks the parsed QueryStruct for correctness.
func (p *Parser) Validate(qs *QueryStruct) error {
    if qs.From == "" {
        return fmt.Errorf("parser: 'from' is required")
    }
    if qs.Operation == "" {
        return fmt.Errorf("parser: 'operation' is required")
    }
    // Validate column names against injection patterns
    // Validate where operator names are in allowed set
    // Validate pagination limits
    return nil
}
```

### Phase 2: Compiler (`internal/compiler/`)

The compiler takes the parsed internal `QueryStruct` and produces parameterized SQL.

```go
// internal/compiler/compiler.go
package compiler

import (
    "fmt"
    "strings"

    "github.com/motadata/platform/services/data-access-layer/internal/parser"
)

type CompiledQuery struct {
    SQL         string
    Args        []any
    IsAnalytics bool     // true when group_by non-empty → use DuckDB
    CrossJoins  []string // entity names for app-layer resolution
    SQLColumns  []string // columns for SQL SELECT (dotted fields stripped)
}

// EnforcePagination applies platform defaults. Call before Compile().
func EnforcePagination(qs *parser.QueryStruct) {
    if qs.Pagination.Limit <= 0 {
        qs.Pagination.Limit = 100
    }
    if qs.Pagination.Limit > 1000 {
        qs.Pagination.Limit = 1000
    }
    if qs.Pagination.Type == "" {
        qs.Pagination.Type = "cursor"
    }
    if len(qs.OrderBy) == 0 {
        qs.OrderBy = map[string]string{"created_at": "desc"}
    }
}

// Compile converts a parsed QueryStruct to parameterized SQL for tenantSchema.
func (c *Compiler) Compile(qs *parser.QueryStruct, tenantSchema string) (CompiledQuery, error) {
    if qs.From == "" {
        return CompiledQuery{}, fmt.Errorf("compiler: 'from' is required")
    }

    sqlCols, crossJoinCols := splitColumns(qs.Columns, qs.CrossJoin)
    if len(sqlCols) == 0 {
        sqlCols = []string{"*"}
    }

    var sb strings.Builder
    var args []any
    argIdx := 1

    // SELECT ... FROM schema.table
    sb.WriteString(fmt.Sprintf("SELECT %s\nFROM %s.%s\n",
        strings.Join(sqlCols, ", "),
        sanitizeIdent(tenantSchema),
        sanitizeIdent(qs.From),
    ))

    // WHERE clauses + cursor pagination
    // ... (see full implementation below)

    return CompiledQuery{
        SQL:         sb.String(),
        Args:        args,
        IsAnalytics: len(qs.GroupBy) > 0,
        CrossJoins:  crossJoinCols,
        SQLColumns:  sqlCols,
    }, nil
}
```

---

## Routing: OLTP vs Analytics

```go
// internal/executor/router.go
compiler.EnforcePagination(req.Query)
compiled, err := h.compiler.Compile(req.Query, req.TenantSchema)

if compiled.IsAnalytics {
    // group_by non-empty → route to DuckDB analytics executor
    rows, err = h.executor.Analytics(ctx, req.TenantSchema, compiled)
} else {
    // no group_by → route to standard OLTP executor
    rows, err = h.executor.OLTP(ctx, req.TenantSchema, compiled)
}
```

---

## Full Request Flow Inside DAL

```
msg.Data (raw MsgPack bytes from NATS)
    ↓
parser.ParseListRequest(msg.Data)     → ListRequest{TenantID, TenantSchema, Query}
    ↓
parser.Validate(req.Query)            → error if invalid
    ↓
compiler.EnforcePagination(req.Query) → defaults applied in-place
    ↓
compiler.Compile(req.Query, schema)   → CompiledQuery{SQL, Args, IsAnalytics, CrossJoins}
    ↓
executor.Router(compiled)             → pgx.Rows (OLTP or DuckDB)
    ↓
scanToMaps(rows)                      → []map[string]any, []string
    ↓
crossjoin.Resolve(results, ...)       → merged results with dotted keys
    ↓
encoding.EncodeColumnar(...)          → MsgPack bytes
    ↓
msg.Respond(msgpackBytes)
```

---

## QueryStruct Examples

> Conceptual representation (transmitted as MsgPack binary, shown as equivalent JSON for readability)

```json
// Cursor pagination, cross-join user + asset
{
  "operation": "select",
  "from": "incidents",
  "columns": "id,status,priority,created_at,user.user_name,asset.asset_status",
  "cross_join": ["user", "asset"],
  "where": {"status": {"eq": "open"}, "priority": {"in": ["critical","high"]}},
  "order_by": {"created_at": "desc"},
  "pagination": {"type": "cursor", "cursor": "2026-03-01T00:00:00Z", "limit": 50}
}

// Offset pagination
{
  "operation": "select",
  "from": "incidents",
  "columns": "id,title,status",
  "where": {"is_deleted": {"eq": false}},
  "pagination": {"type": "offset", "offset": 200, "limit": 100}
}

// Analytics (routes to DuckDB via group_by)
{
  "operation": "aggregate",
  "from": "incidents",
  "columns": "status,priority",
  "where": {"created_at": {"gte": "2026-01-01T00:00:00Z"}},
  "group_by": ["status", "priority"],
  "order_by": {"created_at": "desc"},
  "pagination": {"type": "offset", "limit": 100}
}

// No limit provided → enforced to 100 by EnforcePagination()
{
  "operation": "select",
  "from": "incidents",
  "columns": "id,title,status"
}
```

---

## Common Mistakes

1. **DAL importing `pkg/dal` types** — FORBIDDEN. DAL has its own internal types in `internal/parser/`. The MsgPack wire format is the contract, not shared Go types.
2. **Calling `Compile()` without `EnforcePagination()`** — missing limit, missing default order.
3. **Passing dotted cross-join fields without listing entity in `cross_join`** — they end up in the SQL SELECT as invalid column names.
4. **Calling `Analytics()` when `group_by` is empty** — use OLTP executor for plain selects.
5. **Writing raw SQL instead of QueryStruct** — bypasses pagination enforcement, schema routing, and encoding contract.
6. **Returning plain `group_by` queries through OLTP executor** — skips `force_duckdb_execution`, runs on PG planner instead of DuckDB.
7. **Skipping validation** — always call `parser.Validate()` before compiling to catch injection or malformed input.
