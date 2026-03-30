// [traces-to: ALL listing features]
import { useState, useEffect, useCallback } from 'react';
import { duckdbManager } from '@/services/duckdb-manager';
import { syncManager, type SyncTableConfig } from '@/services/sync-manager';

interface UseDuckDBOptions extends SyncTableConfig {
  enabled?: boolean;
}

interface UseDuckDBResult<T> {
  data: T[];
  isLoading: boolean;
  error: Error | null;
  query: (sql: string, params?: unknown[]) => Promise<T[]>;
  refetch: () => void;
}

/**
 * Hook for DuckDB-backed listing data.
 * Handles initial sync, real-time updates, and client-side querying.
 */
export function useDuckDB<T extends Record<string, unknown>>(
  options: UseDuckDBOptions,
): UseDuckDBResult<T> {
  const { tableName, enabled = true } = options;
  const [data, setData] = useState<T[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<Error | null>(null);
  const [refetchToken, setRefetchToken] = useState(0);

  const executeQuery = useCallback(
    async (sql: string, params?: unknown[]): Promise<T[]> => {
      return duckdbManager.query<T>(sql, params);
    },
    [],
  );

  const refetch = useCallback((): void => {
    setRefetchToken((t) => t + 1);
  }, []);

  useEffect(() => {
    if (!enabled) return;

    let cancelled = false;

    async function load(): Promise<void> {
      setIsLoading(true);
      setError(null);

      try {
        await syncManager.syncTable(options);
        if (cancelled) return;

        // Initial query — feature hooks provide specific SQL
        const rows = await duckdbManager.query<T>(`SELECT * FROM ${tableName} LIMIT 1000`);
        if (!cancelled) {
          setData(rows);
          setIsLoading(false);
        }
      } catch (err) {
        if (!cancelled) {
          setError(err instanceof Error ? err : new Error('DuckDB query failed'));
          setIsLoading(false);
        }
      }
    }

    void load();

    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [tableName, enabled, refetchToken]);

  // Cleanup WebSocket subscription on unmount
  useEffect(() => {
    return () => {
      syncManager.unsyncTable(tableName, options.wsChannel);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [tableName, options.wsChannel]);

  return { data, isLoading, error, query: executeQuery, refetch };
}
