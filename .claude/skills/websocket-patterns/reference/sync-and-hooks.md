# WebSocket — SyncManager & React Hooks Reference

Detailed implementation for SyncManager bridge and React hooks.

## SyncManager (WebSocket → DuckDB Bridge)

```typescript
// src/frontend/services/sync-manager.ts
import type { DuckDBManager } from './duckdb-manager'
import type { WebSocketManager, WebSocketEvent } from './websocket-manager'

interface SyncManagerConfig {
  db: DuckDBManager
  ws: WebSocketManager
  /** Function to fetch full dataset for a resource */
  fetchFullDataset: (resource: string, tenantId: string) => Promise<{
    data: readonly Record<string, unknown>[]
    version: number
  }>
  /** Max version gap before triggering full re-sync (default: 10) */
  maxVersionGap?: number
}

interface ResourceSubscription {
  resource: string
  tableName: string
  tenantId: string
  /** Called after DuckDB is updated */
  onUpdate: () => void
}

class SyncManager {
  private readonly subscriptions = new Map<string, ResourceSubscription>()
  private readonly unsubscribeFns: Array<() => void> = []

  constructor(private readonly config: SyncManagerConfig) {
    // Listen to connection state for reconnect re-sync
    const unsub = config.ws.onConnectionChange(async (state) => {
      if (state === 'connected') {
        await this.checkVersionGaps()
      }
    })
    this.unsubscribeFns.push(unsub)
  }

  /** Subscribe a resource table to WebSocket updates */
  async subscribeResource(sub: ResourceSubscription): Promise<() => void> {
    this.subscriptions.set(sub.resource, sub)

    // Subscribe to all events for this resource
    const unsub = this.config.ws.subscribe(`${sub.resource}.*`, async (event) => {
      await this.handleEvent(sub, event)
    })

    this.unsubscribeFns.push(unsub)
    return unsub
  }

  private async handleEvent(
    sub: ResourceSubscription,
    event: WebSocketEvent
  ): Promise<void> {
    const db = this.config.db

    // Check for version gap
    const syncStatus = await db.query<{ version: number }>(
      `SELECT version FROM sync_metadata WHERE table_name = '${sub.tableName}'`
    )

    if (syncStatus.rowCount > 0) {
      const currentVersion = syncStatus.rows[0]!.version
      const gap = event.version - currentVersion

      if (gap > (this.config.maxVersionGap ?? 10)) {
        // Version gap too large — full re-sync
        console.warn(
          `[SyncManager] Version gap detected for ${sub.tableName}: ` +
          `current=${currentVersion}, received=${event.version}. Triggering full re-sync.`
        )
        await this.fullResync(sub)
        return
      }

      if (gap <= 0) {
        // Already applied or older — skip
        return
      }
    }

    // Apply the diff event
    await applyDiffEvent(db, sub.tableName, event)

    // Notify component to re-query
    sub.onUpdate()
  }

  private async fullResync(sub: ResourceSubscription): Promise<void> {
    const { data, version } = await this.config.fetchFullDataset(
      sub.resource,
      sub.tenantId
    )

    await batchInsert(this.config.db, sub.tableName, data, sub.tenantId)

    await this.config.db.execute(
      `UPDATE sync_metadata
       SET version = ${version}, last_sync = current_timestamp, record_count = ${data.length}
       WHERE table_name = '${sub.tableName}'`
    )

    sub.onUpdate()
  }

  /** Check all subscribed resources for version gaps after reconnect */
  private async checkVersionGaps(): Promise<void> {
    for (const [, sub] of this.subscriptions) {
      const syncStatus = await this.config.db.query<{
        version: number
        last_sync: string
      }>(
        `SELECT version, last_sync FROM sync_metadata WHERE table_name = '${sub.tableName}'`
      )

      if (syncStatus.rowCount === 0) {
        continue
      }

      // If stale (>5 min since last sync), trigger full re-sync
      const lastSync = new Date(syncStatus.rows[0]!.last_sync)
      const age = Date.now() - lastSync.getTime()

      if (age > 5 * 60 * 1000) {
        await this.fullResync(sub)
      }
    }
  }

  destroy(): void {
    for (const unsub of this.unsubscribeFns) {
      unsub()
    }
    this.unsubscribeFns.length = 0
    this.subscriptions.clear()
  }
}

export { SyncManager }
export type { SyncManagerConfig, ResourceSubscription }
```

## React Hooks

### useWebSocket Hook

```typescript
// src/frontend/hooks/useWebSocket.ts
import { useEffect, useRef, useCallback, useSyncExternalStore } from 'react'
import { WebSocketManager, type ConnectionState } from '@/services/websocket-manager'

/** Access connection state reactively */
function useWebSocketState(wsManager: WebSocketManager): ConnectionState {
  const subscribe = useCallback(
    (callback: () => void) => wsManager.onConnectionChange(callback),
    [wsManager]
  )

  return useSyncExternalStore(
    subscribe,
    () => wsManager.getState()
  )
}

/** Subscribe to specific events with auto-cleanup */
function useWebSocketEvent(
  wsManager: WebSocketManager,
  eventPattern: string,
  handler: (event: WebSocketEvent) => void
): void {
  const handlerRef = useRef(handler)
  handlerRef.current = handler

  useEffect(() => {
    const unsubscribe = wsManager.subscribe(eventPattern, (event) => {
      handlerRef.current(event)
    })

    return unsubscribe
  }, [wsManager, eventPattern])
}
```

### useRealtimeListing Hook (Complete Pattern)

```typescript
// src/frontend/hooks/useRealtimeListing.ts
import { useState, useEffect, useCallback, useRef } from 'react'
import { DuckDBManager } from '@/services/duckdb-manager'
import { useWebSocketEvent } from './useWebSocket'

interface UseRealtimeListingOptions<T> {
  resource: string
  tableName: string
  tenantId: string
  searchColumns: readonly string[]
  defaultSort: { column: string; direction: 'ASC' | 'DESC' }
  pageSize: number
  /** TanStack Query function for initial/full fetch */
  fetchFn: (tenantId: string) => Promise<{ data: readonly T[]; version: number }>
  wsManager: WebSocketManager
}

function useRealtimeListing<T extends Record<string, unknown>>(
  options: UseRealtimeListingOptions<T>
) {
  const db = DuckDBManager.getInstance()
  const [data, setData] = useState<readonly T[]>([])
  const [total, setTotal] = useState(0)
  const [isLoading, setIsLoading] = useState(true)
  const [filters, setFilters] = useState<readonly FilterClause[]>([])
  const [search, setSearch] = useState('')
  const [sort, setSort] = useState(options.defaultSort)
  const [page, setPage] = useState(0)
  const versionRef = useRef(0)

  // Execute local query against DuckDB
  const executeQuery = useCallback(async () => {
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
  }, [db, filters, search, sort, page, options])

  // Initial load
  useEffect(() => {
    async function init() {
      setIsLoading(true)
      const syncStatus = await checkSyncStatus(db, options.tableName)

      if (syncStatus?.isFresh) {
        versionRef.current = syncStatus.version
      } else {
        const { data: serverData, version } = await options.fetchFn(options.tenantId)
        await batchInsert(db, options.tableName, serverData, options.tenantId)
        versionRef.current = version
      }

      await executeQuery()
      setIsLoading(false)
    }

    init()
  }, [options.tableName, options.tenantId])

  // Re-execute query when filters/sort/page change
  useEffect(() => {
    if (!isLoading) {
      executeQuery()
    }
  }, [executeQuery, isLoading])

  // Listen for real-time events
  useWebSocketEvent(options.wsManager, `${options.resource}.*`, async (event) => {
    if (event.version <= versionRef.current) return

    await applyDiffEvent(db, options.tableName, event)
    versionRef.current = event.version
    await executeQuery()
  })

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

## Connection State UI

```typescript
// Show connection status indicator
function ConnectionIndicator() {
  const state = useWebSocketState(wsManager)

  const statusMap = {
    connected: { label: 'Connected', className: 'mdt-bg-success' },
    connecting: { label: 'Connecting...', className: 'mdt-bg-warning' },
    reconnecting: { label: 'Reconnecting...', className: 'mdt-bg-warning mdt-animate-pulse' },
    disconnected: { label: 'Offline', className: 'mdt-bg-destructive' },
  } as const

  const status = statusMap[state]

  return (
    <div className={cn('mdt-h-2 mdt-w-2 mdt-rounded-full', status.className)}>
      <span className="mdt-sr-only">{status.label}</span>
    </div>
  )
}
```

## Provider Setup

```typescript
// src/frontend/app/providers/WebSocketProvider.tsx
import { createContext, useContext, useEffect, useRef, type ReactNode } from 'react'
import { WebSocketManager } from '@/services/websocket-manager'

const WebSocketContext = createContext<WebSocketManager | null>(null)

function WebSocketProvider({ children }: { children: ReactNode }) {
  const wsRef = useRef<WebSocketManager | null>(null)

  if (!wsRef.current) {
    wsRef.current = new WebSocketManager({
      url: import.meta.env.VITE_WS_URL,
      getAuthToken: () => authStore.getAccessToken(),
    })
  }

  useEffect(() => {
    wsRef.current!.connect()
    return () => {
      wsRef.current!.destroy()
    }
  }, [])

  return (
    <WebSocketContext.Provider value={wsRef.current}>
      {children}
    </WebSocketContext.Provider>
  )
}

function useWebSocketManager(): WebSocketManager {
  const ws = useContext(WebSocketContext)
  if (!ws) throw new Error('useWebSocketManager must be used within WebSocketProvider')
  return ws
}

export { WebSocketProvider, useWebSocketManager }
```
