---
name: pg-querybuilder-dsl
description: >
  JSON DSL (QueryStruct) specification and Go SQL compiler for the platform's
  dynamic query layer. Defines the QueryStruct input shape (operation, from,
  columns, cross_join, where, order_by, group_by, pagination), all where
  operators (eq, neq, gt, gte, lt, lte, in, not_in, like, is_null, between),
  the Go Compile() function that generates parameterized SQL, mandatory
  pagination enforcement (default 100 rows, created_at DESC), and routing
  logic (OLTP vs DuckDB analytics based on group_by presence).
  Cross-join fields in columns are stripped from SQL and returned separately
  for app-layer resolution. No raw SQL from callers — always go through DSL.
  Keywords: QueryStruct, JSON DSL, query builder, parameterized SQL, pagination,
  cursor, offset, cross-join, analytics routing, DuckDB, Go, PostgreSQL 18.
---

> **SCOPE: QueryStruct types are shared; compilation is DAL-only.**
> Entity services BUILD QueryStruct JSON and send it via NATS to DAL.
> DAL COMPILES QueryStruct to parameterized SQL using `Compile()`.
> Entity services import `QueryStruct` and `Pagination` types but NEVER call `Compile()`.
> See `/dal-service-patterns` for entity service usage patterns.

## When to Activate
- Implementing or extending the QueryStruct DSL compiler
- Building any dynamic list/aggregate query endpoint
- Adding new where operators or pagination modes
- Routing queries between OLTP (pgx) and analytics (DuckDB)

Used by: database-architect, code-generator (all services build QueryStruct; only DAL compiles)

---

## QueryStruct Input Shape

All dynamic queries use this JSON structure. **No raw SQL from callers.**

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

## Go Compiler

```go
// internal/db/querybuilder/types.go
package querybuilder

type Pagination struct {
    Type   string `json:"type"`    // "cursor" | "offset"
    Cursor string `json:"cursor"`
    Offset int    `json:"offset"`
    Limit  int    `json:"limit"`   // 0 → enforced to 100
}

type QueryStruct struct {
    Operation  string            `json:"operation"`
    From       string            `json:"from"`
    Columns    string            `json:"columns"`
    CrossJoin  []string          `json:"cross_join"`
    Where      map[string]any    `json:"where"`
    OrderBy    map[string]string `json:"order_by"`
    GroupBy    []string          `json:"group_by"`
    Pagination Pagination        `json:"pagination"`
}

type CompiledQuery struct {
    SQL         string
    Args        []any
    IsAnalytics bool     // true when group_by non-empty → use DuckDB
    CrossJoins  []string // entity names for app-layer resolution
    SQLColumns  []string // columns for SQL SELECT (dotted fields stripped)
}
```

```go
// internal/db/querybuilder/compiler.go
package querybuilder

import (
    "fmt"
    "strings"
    "time"
)

// EnforcePagination applies platform defaults. Call before Compile().
func EnforcePagination(qs *QueryStruct) {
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

// Compile converts a QueryStruct to parameterized SQL for tenantSchema.
// Dotted cross-join columns (e.g. "user.user_name") are stripped from SQL
// SELECT and returned in CompiledQuery.CrossJoins for app-layer resolution.
func Compile(qs QueryStruct, tenantSchema string) (CompiledQuery, error) {
    if qs.From == "" {
        return CompiledQuery{}, fmt.Errorf("querybuilder: 'from' is required")
    }

    sqlCols, crossJoinCols := splitColumns(qs.Columns, qs.CrossJoin)
    if len(sqlCols) == 0 {
        sqlCols = []string{"*"}
    }

    var sb strings.Builder
    var args []any
    argIdx := 1

    // SELECT
    sb.WriteString(fmt.Sprintf("SELECT %s\nFROM %s.%s\n",
        strings.Join(sqlCols, ", "),
        sanitizeIdent(tenantSchema),
        sanitizeIdent(qs.From),
    ))

    // WHERE clauses
    whereClauses, whereArgs, nextIdx := buildWhereClauses(qs.Where, argIdx)
    args = append(args, whereArgs...)
    argIdx = nextIdx

    allClauses := whereClauses

    // Cursor pagination predicate
    if qs.Pagination.Type == "cursor" && qs.Pagination.Cursor != "" {
        t, err := time.Parse(time.RFC3339Nano, qs.Pagination.Cursor)
        if err != nil {
            return CompiledQuery{}, fmt.Errorf("invalid cursor timestamp: %w", err)
        }
        allClauses = append(allClauses, fmt.Sprintf("created_at > $%d", argIdx))
        args = append(args, t)
        argIdx++
    }

    if len(allClauses) > 0 {
        sb.WriteString("WHERE " + strings.Join(allClauses, "\n  AND ") + "\n")
    }

    // GROUP BY
    if len(qs.GroupBy) > 0 {
        sb.WriteString("GROUP BY " + strings.Join(sanitizeList(qs.GroupBy), ", ") + "\n")
    }

    // ORDER BY
    orderParts := buildOrderBy(qs.OrderBy)
    sb.WriteString("ORDER BY " + strings.Join(orderParts, ", ") + "\n")

    // OFFSET (offset pagination only)
    if qs.Pagination.Type == "offset" && qs.Pagination.Offset > 0 {
        sb.WriteString(fmt.Sprintf("OFFSET $%d\n", argIdx))
        args = append(args, qs.Pagination.Offset)
        argIdx++
    }

    // LIMIT (always present)
    sb.WriteString(fmt.Sprintf("LIMIT $%d", argIdx))
    args = append(args, qs.Pagination.Limit)

    return CompiledQuery{
        SQL:         sb.String(),
        Args:        args,
        IsAnalytics: len(qs.GroupBy) > 0,
        CrossJoins:  crossJoinCols,
        SQLColumns:  sqlCols,
    }, nil
}

// splitColumns separates plain SQL columns from dotted cross-join fields.
// "id,status,user.user_name,asset.asset_status" with crossJoinEntities=["user","asset"]
// returns sqlCols=["id","status"], crossJoinCols=["user","asset"]
func splitColumns(columns string, crossJoinEntities []string) (sqlCols []string, crossEntities []string) {
    entitySet := make(map[string]struct{}, len(crossJoinEntities))
    for _, e := range crossJoinEntities {
        entitySet[e] = struct{}{}
    }
    seen := make(map[string]struct{})
    for _, col := range strings.Split(columns, ",") {
        col = strings.TrimSpace(col)
        if col == "" {
            continue
        }
        if idx := strings.Index(col, "."); idx > 0 {
            entity := col[:idx]
            if _, ok := entitySet[entity]; ok {
                if _, added := seen[entity]; !added {
                    crossEntities = append(crossEntities, entity)
                    seen[entity] = struct{}{}
                }
                continue // skip from SQL SELECT
            }
        }
        sqlCols = append(sqlCols, sanitizeIdent(col))
    }
    return
}
```

---

## Routing: OLTP vs Analytics

```go
// At the service / repository call site:
querybuilder.EnforcePagination(&qs)
compiled, err := querybuilder.Compile(qs, tenantSchema)

if compiled.IsAnalytics {
    // group_by non-empty → route to DuckDB analytics executor
    return repo.Analytics(ctx, tenantSchema, qs)
} else {
    // no group_by → route to standard OLTP executor
    return repo.List(ctx, tenantSchema, qs)
}
```

---

## QueryStruct Examples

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

1. **Calling `Compile()` without `EnforcePagination()`** — missing limit, missing default order.
2. **Passing dotted cross-join fields without listing entity in `cross_join`** — they end up in the SQL SELECT as invalid column names.
3. **Calling `Analytics()` when `group_by` is empty** — use `List()` for plain selects.
4. **Writing raw SQL instead of QueryStruct** — bypasses pagination enforcement, schema routing, and encoding contract.
5. **Returning plain `group_by` queries through `List()`** — skips `force_duckdb_execution`, runs on PG planner instead of DuckDB.
