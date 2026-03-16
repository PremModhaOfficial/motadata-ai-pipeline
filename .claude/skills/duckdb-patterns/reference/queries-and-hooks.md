# DuckDB — Query Builder, Hooks & Diff Application Reference

Detailed implementation for client-side queries, React hooks, and WebSocket diff application.

## Client-Side Queries (Sort / Filter / Search)

### Listing Page Query Builder

```typescript
interface ListingQuery {
  tableName: string
  tenantId: string
  filters?: readonly FilterClause[]
  search?: { columns: readonly string[]; term: string }
  sort?: { column: string; direction: 'ASC' | 'DESC' }
  pagination?: { offset: number; limit: number }
}

interface FilterClause {
  column: string
  operator: '=' | '!=' | '>' | '<' | '>=' | '<=' | 'IN' | 'LIKE'
  value: string | number | readonly string[]
}

function buildListingQuery(query: ListingQuery): string {
  const conditions: string[] = [
    `tenant_id = '${escapeSql(query.tenantId)}'`,
  ]

  // Filters
  if (query.filters) {
    for (const filter of query.filters) {
      if (filter.operator === 'IN' && Array.isArray(filter.value)) {
        const values = filter.value.map((v) => `'${escapeSql(String(v))}'`).join(', ')
        conditions.push(`${filter.column} IN (${values})`)
      } else {
        conditions.push(
          `${filter.column} ${filter.operator} ${formatSqlValue(filter.value)}`
        )
      }
    }
  }

  // Search (ILIKE across multiple columns)
  if (query.search && query.search.term.trim()) {
    const searchTerm = escapeSql(query.search.term.trim())
    const searchConditions = query.search.columns
      .map((col) => `${col} ILIKE '%${searchTerm}%'`)
      .join(' OR ')
    conditions.push(`(${searchConditions})`)
  }

  let sql = `SELECT * FROM ${query.tableName} WHERE ${conditions.join(' AND ')}`

  // Sort
  if (query.sort) {
    sql += ` ORDER BY ${query.sort.column} ${query.sort.direction}`
  }

  // Pagination
  if (query.pagination) {
    sql += ` LIMIT ${query.pagination.limit} OFFSET ${query.pagination.offset}`
  }

  return sql
}

// Count query for pagination
function buildCountQuery(query: Omit<ListingQuery, 'sort' | 'pagination'>): string {
  const baseQuery = buildListingQuery({ ...query, sort: undefined, pagination: undefined })
  return `SELECT COUNT(*) as total FROM (${baseQuery}) sub`
}
```

### Usage in React Hook

```typescript
// src/frontend/features/users/hooks/useUsersListing.ts
import { useState, useEffect, useCallback } from 'react'
import { DuckDBManager } from '@/services/duckdb-manager'
import type { ListingQuery } from '@/services/query-builder'

interface UseListingOptions {
  tableName: string
  tenantId: string
  searchColumns: readonly string[]
  defaultSort: { column: string; direction: 'ASC' | 'DESC' }
  pageSize: number
}

function useLocalListing<T>(options: UseListingOptions) {
  const [data, setData] = useState<readonly T[]>([])
  const [total, setTotal] = useState(0)
  const [isLoading, setIsLoading] = useState(true)
  const [filters, setFilters] = useState<readonly FilterClause[]>([])
  const [search, setSearch] = useState('')
  const [sort, setSort] = useState(options.defaultSort)
  const [page, setPage] = useState(0)

  const executeQuery = useCallback(async () => {
    setIsLoading(true)
    const db = DuckDBManager.getInstance()

    const query: ListingQuery = {
      tableName: options.tableName,
      tenantId: options.tenantId,
      filters,
      search: search ? { columns: options.searchColumns, term: search } : undefined,
      sort,
      pagination: { offset: page * options.pageSize, limit: options.pageSize },
    }

    const [result, countResult] = await Promise.all([
      db.query<T>(buildListingQuery(query)),
      db.query<{ total: number }>(buildCountQuery(query)),
    ])

    setData(result.rows)
    setTotal(countResult.rows[0]?.total ?? 0)
    setIsLoading(false)
  }, [filters, search, sort, page, options])

  useEffect(() => {
    executeQuery()
  }, [executeQuery])

  return {
    data,
    total,
    isLoading,
    filters,
    setFilters,
    search,
    setSearch,
    sort,
    setSort,
    page,
    setPage,
    refetch: executeQuery,
  } as const
}
```

## Diff Application (from WebSocket events)

### Apply Single Event

```typescript
interface DiffEvent {
  event: string                               // "user.updated"
  tenant_id: string
  version: number
  timestamp: string
  payload: Record<string, unknown>
  diff?: Record<string, { old: unknown; new: unknown }>
}

async function applyDiffEvent(
  db: DuckDBManager,
  tableName: string,
  event: DiffEvent
): Promise<void> {
  const eventType = event.event.split('.').pop()  // "created" | "updated" | "deleted"

  switch (eventType) {
    case 'created': {
      const columns = Object.keys(event.payload)
      const values = columns.map((col) => formatSqlValue(event.payload[col]))
      await db.execute(
        `INSERT INTO ${tableName} (${columns.join(', ')}) VALUES (${values.join(', ')})`
      )
      break
    }

    case 'updated': {
      if (!event.diff) break
      const setClauses = Object.entries(event.diff)
        .map(([col, change]) => `${col} = ${formatSqlValue(change.new)}`)
        .join(', ')
      const id = escapeSql(String(event.payload.id))
      const tenantId = escapeSql(event.tenant_id)
      await db.execute(
        `UPDATE ${tableName} SET ${setClauses}
         WHERE id = '${id}' AND tenant_id = '${tenantId}'`
      )
      break
    }

    case 'deleted': {
      const id = escapeSql(String(event.payload.id))
      const tenantId = escapeSql(event.tenant_id)
      await db.execute(
        `DELETE FROM ${tableName} WHERE id = '${id}' AND tenant_id = '${tenantId}'`
      )
      break
    }
  }

  // Update version in sync_metadata
  await db.execute(
    `UPDATE sync_metadata SET version = ${event.version}, last_sync = current_timestamp
     WHERE table_name = '${escapeSql(tableName)}'`
  )
}
```

## Dashboard Aggregation Queries

```typescript
// Count by status
const statusCounts = await db.query<{ status: string; count: number }>(
  `SELECT status, COUNT(*) as count
   FROM incidents_list
   WHERE tenant_id = '${tenantId}'
   GROUP BY status`
)

// Trend over time (group by day)
const dailyTrend = await db.query<{ day: string; count: number }>(
  `SELECT DATE_TRUNC('day', created_at) as day, COUNT(*) as count
   FROM incidents_list
   WHERE tenant_id = '${tenantId}'
     AND created_at >= current_timestamp - INTERVAL 30 DAY
   GROUP BY day
   ORDER BY day`
)

// Top N with aggregation
const topAssignees = await db.query<{ assignee: string; open_count: number }>(
  `SELECT assignee, COUNT(*) as open_count
   FROM incidents_list
   WHERE tenant_id = '${tenantId}' AND status = 'open'
   GROUP BY assignee
   ORDER BY open_count DESC
   LIMIT 10`
)
```

## Cleanup on Logout

```typescript
async function clearTenantData(db: DuckDBManager, tenantId: string): Promise<void> {
  // Get all tables for this tenant
  const tables = await db.query<{ table_name: string }>(
    `SELECT table_name FROM sync_metadata WHERE tenant_id = '${escapeSql(tenantId)}'`
  )

  for (const table of tables.rows) {
    await db.execute(`DELETE FROM ${table.table_name} WHERE tenant_id = '${escapeSql(tenantId)}'`)
  }

  await db.execute(`DELETE FROM sync_metadata WHERE tenant_id = '${escapeSql(tenantId)}'`)
}
```
