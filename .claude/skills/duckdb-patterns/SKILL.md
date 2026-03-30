---
name: duckdb-patterns
description: DuckDB WASM initialization, table schema design, batch inserts, sync_metadata version tracking, client-side SQL queries for sort/filter/search, aggregation for dashboards, and offline-first data layer patterns for the Motadata frontend. Use when generating listing pages, dashboard components, or any component that queries local data.
---

# DuckDB WASM Patterns

Client-side analytical database patterns for listing pages, dashboards, and offline-first data access.

## When to Activate

- When creating a listing page (table, grid, list with 50+ records)
- When implementing client-side sort, filter, or search
- When building dashboard aggregation queries
- When setting up initial data sync from REST API
- When applying WebSocket diff events to local data
- Used by: state-architect, page-generator, component-generator

For query builder, React hooks, diff application, and dashboard queries, see [reference/queries-and-hooks.md](reference/queries-and-hooks.md).

## DuckDBManager Service

### Initialization (Singleton)

```typescript
// src/frontend/services/duckdb-manager.ts
import * as duckdb from '@duckdb/duckdb-wasm'

interface QueryResult<T = Record<string, unknown>> {
  rows: readonly T[]
  rowCount: number
}

let instance: DuckDBManager | null = null

class DuckDBManager {
  private db: duckdb.AsyncDuckDB | null = null
  private conn: duckdb.AsyncDuckDBConnection | null = null
  private initPromise: Promise<void> | null = null

  private constructor() {}

  static getInstance(): DuckDBManager {
    if (!instance) {
      instance = new DuckDBManager()
    }
    return instance
  }

  async initialize(): Promise<void> {
    if (this.db) return
    if (this.initPromise) return this.initPromise
    this.initPromise = this._init()
    return this.initPromise
  }

  private async _init(): Promise<void> {
    const DUCKDB_BUNDLES = await duckdb.selectBundle(duckdb.getJsDelivrBundles())
    const worker = new Worker(DUCKDB_BUNDLES.mainWorker!)
    const logger = new duckdb.ConsoleLogger()
    this.db = new duckdb.AsyncDuckDB(logger, worker)
    await this.db.instantiate(DUCKDB_BUNDLES.mainModule)
    this.conn = await this.db.connect()

    // Create sync_metadata table on first init
    await this.conn.query(`
      CREATE TABLE IF NOT EXISTS sync_metadata (
        table_name  VARCHAR PRIMARY KEY,
        version     BIGINT NOT NULL DEFAULT 0,
        last_sync   TIMESTAMP NOT NULL DEFAULT current_timestamp,
        record_count BIGINT NOT NULL DEFAULT 0,
        tenant_id   VARCHAR NOT NULL
      )
    `)
  }

  async query<T = Record<string, unknown>>(sql: string, params?: unknown[]): Promise<QueryResult<T>> {
    await this.initialize()
    const stmt = await this.conn!.prepare(sql)
    const result = params ? await stmt.query(...params) : await stmt.query()
    const rows = result.toArray().map((row) => row.toJSON() as T)
    return { rows, rowCount: rows.length }
  }

  async execute(sql: string): Promise<void> {
    await this.initialize()
    await this.conn!.query(sql)
  }

  async close(): Promise<void> {
    if (this.conn) { await this.conn.close(); this.conn = null }
    if (this.db) { await this.db.terminate(); this.db = null }
    instance = null
    this.initPromise = null
  }
}

export { DuckDBManager }
export type { QueryResult }
```

### Critical Rules

1. **Always singleton** — only one DuckDB instance per app
2. **Always await initialize()** before any query
3. **Never expose raw connection** — all queries go through DuckDBManager methods
4. **Always include tenant_id** — every table and query is tenant-scoped

## Table Schema Design

### Naming Convention

```sql
-- Table names: {resource}_list (plural resource, _list suffix)
-- Column names: snake_case
-- Primary key: always 'id' (VARCHAR)
-- Tenant key: always 'tenant_id' (VARCHAR)

CREATE TABLE IF NOT EXISTS users_list (
  id          VARCHAR PRIMARY KEY,
  tenant_id   VARCHAR NOT NULL,
  email       VARCHAR NOT NULL,
  name        VARCHAR NOT NULL,
  role        VARCHAR NOT NULL,
  status      VARCHAR NOT NULL DEFAULT 'active',
  created_at  TIMESTAMP NOT NULL,
  updated_at  TIMESTAMP NOT NULL
);
```

### Dynamic Table Creation

```typescript
interface TableSchema {
  tableName: string
  columns: readonly ColumnDef[]
  tenantId: string
}

interface ColumnDef {
  name: string
  type: 'VARCHAR' | 'BIGINT' | 'INTEGER' | 'TIMESTAMP' | 'BOOLEAN' | 'DOUBLE'
  nullable?: boolean
  defaultValue?: string
}

async function createTable(db: DuckDBManager, schema: TableSchema): Promise<void> {
  const columnDefs = schema.columns
    .map((col) => {
      const nullable = col.nullable ? '' : ' NOT NULL'
      const defaultVal = col.defaultValue ? ` DEFAULT ${col.defaultValue}` : ''
      return `${col.name} ${col.type}${nullable}${defaultVal}`
    })
    .join(',\n  ')

  await db.execute(`
    CREATE TABLE IF NOT EXISTS ${schema.tableName} (
      id VARCHAR PRIMARY KEY,
      tenant_id VARCHAR NOT NULL,
      ${columnDefs}
    )
  `)
}
```

## Batch Insert Pattern

### Initial Data Load (from REST API response)

```typescript
async function batchInsert<T extends Record<string, unknown>>(
  db: DuckDBManager,
  tableName: string,
  rows: readonly T[],
  tenantId: string
): Promise<void> {
  if (rows.length === 0) return

  // Clear existing data for this tenant before full load
  await db.execute(
    `DELETE FROM ${tableName} WHERE tenant_id = '${escapeSql(tenantId)}'`
  )

  // Batch insert in chunks of 500
  const CHUNK_SIZE = 500
  for (let i = 0; i < rows.length; i += CHUNK_SIZE) {
    const chunk = rows.slice(i, i + CHUNK_SIZE)
    const columns = Object.keys(chunk[0]!)
    const values = chunk
      .map((row) => {
        const vals = columns.map((col) => formatSqlValue(row[col]))
        return `(${vals.join(', ')})`
      })
      .join(',\n')

    await db.execute(`
      INSERT INTO ${tableName} (${columns.join(', ')})
      VALUES ${values}
    `)
  }

  // Update sync_metadata
  await db.execute(`
    INSERT OR REPLACE INTO sync_metadata (table_name, version, last_sync, record_count, tenant_id)
    VALUES ('${tableName}', 0, current_timestamp, ${rows.length}, '${escapeSql(tenantId)}')
  `)
}

function escapeSql(value: string): string {
  return value.replace(/'/g, "''")
}

function formatSqlValue(value: unknown): string {
  if (value === null || value === undefined) return 'NULL'
  if (typeof value === 'number') return String(value)
  if (typeof value === 'boolean') return value ? 'TRUE' : 'FALSE'
  return `'${escapeSql(String(value))}'`
}
```

## sync_metadata Table

### Freshness Check (on component mount)

```typescript
interface SyncStatus {
  isFresh: boolean
  version: number
  lastSync: Date
}

async function checkSyncStatus(
  db: DuckDBManager,
  tableName: string,
  maxAgeMs: number = 5 * 60 * 1000  // 5 minutes default
): Promise<SyncStatus | null> {
  const result = await db.query<{
    version: number
    last_sync: string
  }>(
    `SELECT version, last_sync
     FROM sync_metadata
     WHERE table_name = '${escapeSql(tableName)}'`
  )

  if (result.rowCount === 0) return null

  const row = result.rows[0]!
  const lastSync = new Date(row.last_sync)
  const age = Date.now() - lastSync.getTime()

  return {
    isFresh: age < maxAgeMs,
    version: row.version,
    lastSync,
  }
}
```

## Anti-Patterns

```typescript
// NEVER: Store auth tokens in DuckDB
await db.execute(`INSERT INTO tokens ...`)  // BAD — security risk

// NEVER: Use DuckDB for simple single-record fetches
await db.query(`SELECT * FROM users_list WHERE id = '${id}'`)
// BAD for detail pages — use TanStack Query instead

// NEVER: Skip tenant_id in queries
await db.query(`SELECT * FROM users_list`)  // BAD — no tenant isolation

// NEVER: Store UI state in DuckDB
await db.execute(`INSERT INTO ui_state ...`)  // BAD — use Redux

// NEVER: Query DuckDB on every keystroke for search
// GOOD — debounce search input by 300ms before querying

// NEVER: Use string interpolation for SQL values (SQL INJECTION)
await db.execute(`... WHERE name = '${userInput}'`)  // BAD — SQL injection BLOCKER
await db.execute(`DELETE FROM ${table} WHERE id = '${row.id}'`)  // BAD — SQL injection BLOCKER

// GOOD: Use parameterized queries with DuckDB prepared statements
await db.query(`SELECT * FROM users_list WHERE name = ? AND tenant_id = ?`, [userInput, tenantId])
await db.execute(`DELETE FROM ? WHERE id = ?`, [table, rowId])

// GOOD: For table names (which can't be parameterized), use a whitelist
const ALLOWED_TABLES = ['users_list', 'roles_list', 'incidents_list'] as const;
if (!ALLOWED_TABLES.includes(table)) throw new Error(`Unknown table: ${table}`);
await db.query(`SELECT * FROM ${table} WHERE tenant_id = ?`, [tenantId])
```

## Common Mistakes

1. **Using DuckDB for single-record detail pages** — DuckDB is for listing pages with 50+ records that need client-side sort/filter/search. For detail pages (single record by ID), use TanStack Query directly. Mixing these roles breaks the data layer separation.

2. **Forgetting tenant_id in WHERE clauses** — Every DuckDB query MUST include `WHERE tenant_id = '...'`. Without it, data from other tenants could leak through. This is a code review BLOCKER.

3. **Querying on every keystroke** — Search queries against DuckDB should be debounced by 300ms. Without debouncing, rapid typing triggers dozens of queries, causing UI jank and excessive CPU usage.

4. **Creating multiple DuckDB instances** — `DuckDBManager.getInstance()` is a singleton for a reason. Multiple instances consume extra memory (each allocates up to 256MB) and cause data inconsistency between instances.

5. **Storing sensitive data in DuckDB** — Auth tokens, passwords, PII beyond what's needed for display — none of these belong in DuckDB. The in-browser database is accessible via DevTools. Only store listing display data.

6. **String interpolation in SQL queries (BLOCKER — SQL injection)** — NEVER use `${variable}` in DuckDB SQL strings. This is the #1 security vulnerability found in pipeline runs. Use parameterized queries (`?` placeholders) for all values. For table names (which can't be parameterized), use a strict whitelist. The `frontend-code-reviewer` will flag any string interpolation in DuckDB queries as a BLOCKER finding.
