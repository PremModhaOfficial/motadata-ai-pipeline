// [traces-to: ALL real-time features]
// WebSocket connection with auto-reconnect and heartbeat

type WSEventHandler = (event: WSEvent) => void;

export interface WSEvent {
  channel: string;
  type: string;
  payload: Record<string, unknown>;
  version?: number;
}

const HEARTBEAT_INTERVAL_MS = 30_000;
const HEARTBEAT_TIMEOUT_MS = 10_000;
const RECONNECT_BASE_DELAY_MS = 1_000;
const RECONNECT_MAX_DELAY_MS = 30_000;
const RECONNECT_JITTER_MS = 500;

class WebSocketManager {
  private ws: WebSocket | null = null;
  private url: string = '';
  private token: string = '';
  private handlers: Map<string, Set<WSEventHandler>> = new Map();
  private reconnectAttempts = 0;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private heartbeatTimer: ReturnType<typeof setInterval> | null = null;
  private pongTimer: ReturnType<typeof setTimeout> | null = null;
  private isManuallyClosed = false;

  connect(url: string, token: string): void {
    this.url = url;
    this.token = token;
    this.isManuallyClosed = false;
    this._connect();
  }

  private _connect(): void {
    const wsUrl = `${this.url}?token=${encodeURIComponent(this.token)}`;
    this.ws = new WebSocket(wsUrl);

    this.ws.onopen = () => {
      this.reconnectAttempts = 0;
      this._startHeartbeat();
    };

    this.ws.onmessage = (event: MessageEvent) => {
      try {
        const data = JSON.parse(String(event.data)) as WSEvent;
        if (data.type === 'pong') {
          this._clearPongTimer();
          return;
        }
        const handlers = this.handlers.get(data.channel);
        handlers?.forEach(handler => handler(data));
      } catch {
        // Malformed message — ignore
      }
    };

    this.ws.onclose = () => {
      this._stopHeartbeat();
      if (!this.isManuallyClosed) {
        this._scheduleReconnect();
      }
    };

    this.ws.onerror = () => {
      this.ws?.close();
    };
  }

  subscribe(channel: string, handler: WSEventHandler): void {
    if (!this.handlers.has(channel)) {
      this.handlers.set(channel, new Set());
    }
    this.handlers.get(channel)!.add(handler);
  }

  unsubscribe(channel: string, handler?: WSEventHandler): void {
    if (!handler) {
      this.handlers.delete(channel);
    } else {
      this.handlers.get(channel)?.delete(handler);
    }
  }

  disconnect(): void {
    this.isManuallyClosed = true;
    if (this.reconnectTimer) clearTimeout(this.reconnectTimer);
    this._stopHeartbeat();
    this.ws?.close();
    this.ws = null;
  }

  private _startHeartbeat(): void {
    this.heartbeatTimer = setInterval(() => {
      if (this.ws?.readyState === WebSocket.OPEN) {
        this.ws.send(JSON.stringify({ type: 'ping' }));
        this.pongTimer = setTimeout(() => {
          // No pong received — force reconnect
          this.ws?.close();
        }, HEARTBEAT_TIMEOUT_MS);
      }
    }, HEARTBEAT_INTERVAL_MS);
  }

  private _stopHeartbeat(): void {
    if (this.heartbeatTimer) clearInterval(this.heartbeatTimer);
    this._clearPongTimer();
  }

  private _clearPongTimer(): void {
    if (this.pongTimer) clearTimeout(this.pongTimer);
    this.pongTimer = null;
  }

  private _scheduleReconnect(): void {
    const delay = Math.min(
      RECONNECT_BASE_DELAY_MS * Math.pow(2, this.reconnectAttempts) +
        Math.random() * RECONNECT_JITTER_MS,
      RECONNECT_MAX_DELAY_MS,
    );
    this.reconnectAttempts++;
    this.reconnectTimer = setTimeout(() => this._connect(), delay);
  }

  get isConnected(): boolean {
    return this.ws?.readyState === WebSocket.OPEN;
  }
}

export const websocketManager = new WebSocketManager();
