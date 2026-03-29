// [traces-to: ALL listing features with real-time updates]
// SyncManager: WebSocket -> DuckDB bridge with version tracking
import { websocketManager, type WSEvent } from '@/services/websocket-manager';
import { duckdbManager, type DeltaUpdate } from '@/services/duckdb-manager';
import { apiClient } from '@/services/api-client';

export interface SyncTableConfig {
  /** DuckDB table name */
  tableName: string;
  /** API endpoint to fetch initial data */
  fetchEndpoint: string;
  /** WebSocket channel to subscribe to */
  wsChannel: string;
  /** DDL to ensure table exists */
  ddl: string;
}

type SyncStatus = 'idle' | 'loading' | 'synced' | 'error' | 'offline';
type SyncStatusListener = (status: SyncStatus) => void;

class SyncManager {
  private syncedTables: Set<string> = new Set();
  private statusListeners: Map<string, Set<SyncStatusListener>> = new Map();
  private handlerRefs: Map<string, (event: WSEvent) => void> = new Map();

  /**
   * Initialize a DuckDB table with data from the API and subscribe to real-time updates.
   * Idempotent — safe to call multiple times for the same table.
   */
  async syncTable<T extends Record<string, unknown>>(config: SyncTableConfig): Promise<void> {
    if (this.syncedTables.has(config.tableName)) return;

    this.setStatus(config.tableName, 'loading');

    try {
      // Ensure DuckDB table exists
      await duckdbManager.ensureTable(config.ddl);

      // Fetch initial data from API
      const data = await apiClient.get<T[]>(config.fetchEndpoint);
      await duckdbManager.batchInsert(config.tableName, data as Record<string, unknown>[]);

      // Subscribe to WebSocket for real-time deltas
      const handler = (event: WSEvent): void => {
        if (event.type === 'delta' && event.payload) {
          const delta = event.payload as unknown as DeltaUpdate;
          void duckdbManager.applyDelta(config.tableName, delta);
        }
      };
      this.handlerRefs.set(config.tableName, handler);
      websocketManager.subscribe(config.wsChannel, handler);

      this.syncedTables.add(config.tableName);
      this.setStatus(config.tableName, 'synced');
    } catch (err) {
      this.setStatus(config.tableName, 'error');
      throw err;
    }
  }

  /**
   * Unsubscribe from WebSocket updates for a table.
   * Call on component unmount.
   */
  unsyncTable(tableName: string, wsChannel: string): void {
    const handler = this.handlerRefs.get(tableName);
    if (handler) {
      websocketManager.unsubscribe(wsChannel, handler);
      this.handlerRefs.delete(tableName);
    }
    this.syncedTables.delete(tableName);
  }

  /** Subscribe to sync status changes for a table */
  onStatusChange(tableName: string, listener: SyncStatusListener): () => void {
    if (!this.statusListeners.has(tableName)) {
      this.statusListeners.set(tableName, new Set());
    }
    this.statusListeners.get(tableName)!.add(listener);
    return () => this.statusListeners.get(tableName)?.delete(listener);
  }

  private setStatus(tableName: string, status: SyncStatus): void {
    this.statusListeners.get(tableName)?.forEach(l => l(status));
  }

  isSynced(tableName: string): boolean {
    return this.syncedTables.has(tableName);
  }
}

export const syncManager = new SyncManager();
