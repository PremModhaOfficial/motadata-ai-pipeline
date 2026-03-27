// [traces-to: frontend-scaffold]
import * as duckdb from '@duckdb/duckdb-wasm';

let db: duckdb.AsyncDuckDB | null = null;
let initPromise: Promise<duckdb.AsyncDuckDB> | null = null;

/**
 * Initializes DuckDB WASM singleton (idempotent).
 * All DuckDB queries must go through this instance.
 */
async function initDuckDB(): Promise<duckdb.AsyncDuckDB> {
  if (db) return db;
  if (initPromise) return initPromise;

  initPromise = (async (): Promise<duckdb.AsyncDuckDB> => {
    const JSDELIVR_BUNDLES = duckdb.getJsDelivrBundles();
    const bundle = await duckdb.selectBundle(JSDELIVR_BUNDLES);

    const workerUrl = URL.createObjectURL(
      new Blob([`importScripts("${bundle.mainWorker ?? ''}");`], { type: 'text/javascript' }),
    );
    const worker = new Worker(workerUrl);
    const logger = new duckdb.ConsoleLogger(duckdb.LogLevel.WARNING);
    const instance = new duckdb.AsyncDuckDB(logger, worker);
    await instance.instantiate(bundle.mainModule, bundle.pthreadWorker);

    db = instance;
    return db;
  })();

  return initPromise;
}

/**
 * Returns a DuckDB connection. Caller must call conn.close() when done.
 */
async function getConnection(): Promise<duckdb.AsyncDuckDBConnection> {
  const instance = await initDuckDB();
  return instance.connect();
}

/**
 * Executes a parameterized query and returns rows as plain objects.
 * Always include tenant_id in WHERE clause for multi-tenant safety.
 */
async function query<T extends Record<string, unknown>>(
  sql: string,
  params?: unknown[],
): Promise<T[]> {
  const conn = await getConnection();
  try {
    const stmt = await conn.prepare(sql);
    const result = await stmt.query(...(params ?? []));
    await stmt.close();
    return result.toArray().map((row) => row.toJSON() as T);
  } finally {
    await conn.close();
  }
}

/**
 * Executes a statement (INSERT, UPDATE, DELETE, CREATE TABLE).
 */
async function execute(sql: string, params?: unknown[]): Promise<void> {
  const conn = await getConnection();
  try {
    const stmt = await conn.prepare(sql);
    await stmt.query(...(params ?? []));
    await stmt.close();
  } finally {
    await conn.close();
  }
}

export const duckdbManager = {
  init: initDuckDB,
  getConnection,
  query,
  execute,
};
