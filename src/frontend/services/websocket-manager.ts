// [traces-to: frontend-scaffold]

const WS_URL = import.meta.env['VITE_WS_URL'] ?? 'ws://localhost:8080/ws';
const RECONNECT_DELAY_MS = 2000;
const MAX_RECONNECT_ATTEMPTS = 10;
const HEARTBEAT_INTERVAL_MS = 30000;

export type WsMessageHandler = (event: MessageEvent) => void;

interface WebSocketManager {
  connect(tenantId: string, token: string): void;
  disconnect(): void;
  onMessage(handler: WsMessageHandler): () => void;
  isConnected(): boolean;
}

function createWebSocketManager(): WebSocketManager {
  let socket: WebSocket | null = null;
  let reconnectAttempts = 0;
  let heartbeatTimer: ReturnType<typeof setInterval> | null = null;
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  const handlers = new Set<WsMessageHandler>();

  function clearTimers(): void {
    if (heartbeatTimer !== null) {
      clearInterval(heartbeatTimer);
      heartbeatTimer = null;
    }
    if (reconnectTimer !== null) {
      clearTimeout(reconnectTimer);
      reconnectTimer = null;
    }
  }

  function startHeartbeat(): void {
    heartbeatTimer = setInterval(() => {
      if (socket?.readyState === WebSocket.OPEN) {
        socket.send(JSON.stringify({ type: 'ping' }));
      }
    }, HEARTBEAT_INTERVAL_MS);
  }

  function connect(tenantId: string, token: string): void {
    if (socket?.readyState === WebSocket.OPEN) return;

    const url = `${WS_URL}?tenant_id=${encodeURIComponent(tenantId)}&token=${encodeURIComponent(token)}`;
    socket = new WebSocket(url);

    socket.onopen = (): void => {
      reconnectAttempts = 0;
      startHeartbeat();
    };

    socket.onmessage = (event: MessageEvent): void => {
      handlers.forEach((h) => h(event));
    };

    socket.onclose = (): void => {
      clearTimers();
      if (reconnectAttempts < MAX_RECONNECT_ATTEMPTS) {
        reconnectAttempts += 1;
        reconnectTimer = setTimeout(() => connect(tenantId, token), RECONNECT_DELAY_MS);
      } else {
        console.warn('WebSocketManager: max reconnect attempts reached');
      }
    };

    socket.onerror = (err: Event): void => {
      console.error('WebSocketManager: connection error', err);
    };
  }

  function disconnect(): void {
    clearTimers();
    reconnectAttempts = MAX_RECONNECT_ATTEMPTS; // prevent auto-reconnect
    socket?.close();
    socket = null;
  }

  function onMessage(handler: WsMessageHandler): () => void {
    handlers.add(handler);
    return (): void => {
      handlers.delete(handler);
    };
  }

  function isConnected(): boolean {
    return socket?.readyState === WebSocket.OPEN;
  }

  return { connect, disconnect, onMessage, isConnected };
}

export const wsManager = createWebSocketManager();
