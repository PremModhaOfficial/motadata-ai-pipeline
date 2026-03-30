// [traces-to: ALL frontend listing features]
// DuckDB WASM initialization and query execution
import * as duckdb from '@duckdb/duckdb-wasm';

export interface DeltaUpdate {
  operation: 'insert' | 'update' | 'delete';
  rows: Record<string, unknown>[];
  version: number;
}

class DuckDBManager {
  private db: duckdb.AsyncDuckDB | null = null;
  private conn: duckdb.AsyncDuckDBConnection | null = null;
  private initPromise: Promise<void> | null = null;
  private initialized = false;

  async init(): Promise<void> {
    if (this.initialized) return;
    if (this.initPromise) return this.initPromise;

    this.initPromise = this._init();
    return this.initPromise;
  }

  private async _init(): Promise<void> {
    const JSDELIVR_BUNDLES = duckdb.getJsDelivrBundles();
    const bundle = await duckdb.selectBundle(JSDELIVR_BUNDLES);

    const worker_url = URL.createObjectURL(
      new Blob([`importScripts("${bundle.mainWorker ?? ''}");`], { type: 'text/javascript' }),
    );

    const worker = new Worker(worker_url);
    const logger = new duckdb.ConsoleLogger();
    this.db = new duckdb.AsyncDuckDB(logger, worker);
    await this.db.instantiate(bundle.mainModule, bundle.pthreadWorker);

    URL.revokeObjectURL(worker_url);

    this.conn = await this.db.connect();
    await this.ensureTables();
    this.initialized = true;
    window.__duckdbInitialized = true;
  }

  async ensureTables(): Promise<void> {
    const conn = this.getConn();

    await conn.query(`
      CREATE TABLE IF NOT EXISTS sync_metadata (
        table_name VARCHAR PRIMARY KEY,
        last_sync_version BIGINT DEFAULT 0,
        last_sync_at TIMESTAMP,
        total_rows INTEGER DEFAULT 0
      )
    `);

    // Tables are created per-feature as needed via ensureTable()
  }

  async ensureTable(ddl: string): Promise<void> {
    const conn = this.getConn();
    await conn.query(ddl);
  }

  async query<T = Record<string, unknown>>(sql: string, params?: unknown[]): Promise<T[]> {
    await this.init();
    const conn = this.getConn();

    // DuckDB WASM prepared statements for parameterized queries
    if (params && params.length > 0) {
      const stmt = await conn.prepare(sql);
      const result = await stmt.query(...params);
      return result.toArray() as T[];
    }

    const result = await conn.query(sql);
    return result.toArray() as T[];
  }

  async batchInsert(table: string, rows: Record<string, unknown>[]): Promise<void> {
    if (rows.length === 0) return;
    await this.init();
    const conn = this.getConn();

    // Use Arrow batch insert for performance
    const columns = Object.keys(rows[0] ?? {});
    const placeholders = columns.map((_, i) => `$${i + 1}`).join(', ');
    const insertSql = `INSERT OR REPLACE INTO ${table} (${columns.join(', ')}) VALUES (${placeholders})`;

    const stmt = await conn.prepare(insertSql);
    for (const row of rows) {
      await stmt.query(...columns.map(col => row[col]));
    }

    await this.updateSyncMetadata(table, rows.length);
  }

  async applyDelta(table: string, delta: DeltaUpdate): Promise<void> {
    await this.init();
    const conn = this.getConn();

    if (delta.operation === 'delete') {
      for (const row of delta.rows) {
        // Use parameterized query to prevent SQL injection
        const stmt = await conn.prepare(`DELETE FROM ${table} WHERE id = $1`);
        await stmt.query(String(row['id']));
      }
    } else {
      await this.batchInsert(table, delta.rows);
    }

    await this.updateSyncVersion(table, delta.version);
  }

  async getSyncVersion(table: string): Promise<number> {
    await this.init();
    const conn = this.getConn();
    // Use parameterized query for table_name lookup
    const stmt = await conn.prepare(
      'SELECT last_sync_version FROM sync_metadata WHERE table_name = $1',
    );
    const result = await stmt.query(table);
    const rows = result.toArray();
    return (rows[0] as { last_sync_version: number } | undefined)?.last_sync_version ?? 0;
  }

  private async updateSyncMetadata(table: string, count: number): Promise<void> {
    const conn = this.getConn();
    // Use parameterized query to prevent SQL injection
    const stmt = await conn.prepare(`
      INSERT OR REPLACE INTO sync_metadata (table_name, last_sync_at, total_rows)
      VALUES ($1, NOW(), $2)
    `);
    await stmt.query(table, count);
  }

  private async updateSyncVersion(table: string, version: number): Promise<void> {
    const conn = this.getConn();
    // Use parameterized query to prevent SQL injection
    const stmt = await conn.prepare(`
      UPDATE sync_metadata SET last_sync_version = $2, last_sync_at = NOW()
      WHERE table_name = $1
    `);
    await stmt.query(table, version);
  }

  private getConn(): duckdb.AsyncDuckDBConnection {
    if (!this.conn) throw new Error('DuckDB not initialized. Call init() first.');
    return this.conn;
  }

  async close(): Promise<void> {
    if (this.conn) {
      await this.conn.close();
      this.conn = null;
    }
    if (this.db) {
      await this.db.terminate();
      this.db = null;
    }
    this.initialized = false;
    this.initPromise = null;
  }
}

export const duckdbManager = new DuckDBManager();
