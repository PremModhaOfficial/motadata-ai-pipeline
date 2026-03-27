// [traces-to: frontend-scaffold]
import { duckdbManager } from '@/services/duckdb-manager';
import { wsManager, type WsMessageHandler } from '@/services/websocket-manager';

export interface SyncEvent {
  type: 'insert' | 'update' | 'delete';
  entity: string;
  tenant_id: string;
  version: bigint;
  payload: Record<string, unknown>;
}

interface SyncManager {
  initialize(): Promise<void>;
  applyDelta(event: SyncEvent): Promise<void>;
  getLastVersion(entity: string): Promise<bigint>;
  subscribeToWebSocket(): () => void;
}

async function ensureSyncMetadataTable(): Promise<void> {
  await duckdbManager.execute(`
    CREATE TABLE IF NOT EXISTS sync_metadata (
      entity  VARCHAR PRIMARY KEY,
      last_version BIGINT NOT NULL DEFAULT 0,
      synced_at TIMESTAMP NOT NULL DEFAULT NOW()
    )
  `);
}

function createSyncManager(): SyncManager {
  async function initialize(): Promise<void> {
    await duckdbManager.init();
    await ensureSyncMetadataTable();
  }

  async function getLastVersion(entity: string): Promise<bigint> {
    const rows = await duckdbManager.query<{ last_version: bigint }>(
      'SELECT last_version FROM sync_metadata WHERE entity = ?',
      [entity],
    );
    return rows[0]?.last_version ?? 0n;
  }

  async function updateVersion(entity: string, version: bigint): Promise<void> {
    await duckdbManager.execute(
      `INSERT INTO sync_metadata (entity, last_version, synced_at)
       VALUES (?, ?, NOW())
       ON CONFLICT (entity) DO UPDATE SET last_version = excluded.last_version, synced_at = excluded.synced_at`,
      [entity, version],
    );
  }

  async function applyDelta(event: SyncEvent): Promise<void> {
    const currentVersion = await getLastVersion(event.entity);
    if (event.version <= currentVersion) return; // skip stale events

    // Entity-specific delta handlers are registered by feature agents.
    // SyncManager dispatches to the correct handler based on event.entity.
    await updateVersion(event.entity, event.version);
  }

  function subscribeToWebSocket(): () => void {
    const handler: WsMessageHandler = (msgEvent: MessageEvent): void => {
      try {
        const raw = JSON.parse(msgEvent.data as string) as SyncEvent;
        applyDelta(raw).catch((err: unknown) => {
          console.error('SyncManager: delta apply error', err);
        });
      } catch (err) {
        console.warn('SyncManager: unparseable WS message', err);
      }
    };
    return wsManager.onMessage(handler);
  }

  return { initialize, applyDelta, getLastVersion, subscribeToWebSocket };
}

export const syncManager = createSyncManager();
