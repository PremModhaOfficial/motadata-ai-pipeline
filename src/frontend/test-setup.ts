// [traces-to: ALL frontend features]
// Vitest + RTL test setup
import '@testing-library/jest-dom';
import { cleanup } from '@testing-library/react';
import { afterEach, beforeAll, vi } from 'vitest';

// Clean up RTL after each test
afterEach(() => {
  cleanup();
});

// Mock DuckDB WASM in tests — not available in jsdom
beforeAll(() => {
  vi.mock('@duckdb/duckdb-wasm', () => ({
    getJsDelivrBundles: vi.fn(() => ({})),
    selectBundle: vi.fn(() => Promise.resolve({ mainModule: '', mainWorker: '', pthreadWorker: '' })),
    AsyncDuckDB: vi.fn().mockImplementation(() => ({
      instantiate: vi.fn(() => Promise.resolve()),
      connect: vi.fn(() =>
        Promise.resolve({
          query: vi.fn(() => Promise.resolve({ toArray: () => [] })),
          prepare: vi.fn(() => Promise.resolve({ query: vi.fn(() => Promise.resolve({ toArray: () => [] })) })),
          close: vi.fn(() => Promise.resolve()),
        }),
      ),
      terminate: vi.fn(() => Promise.resolve()),
    })),
    ConsoleLogger: vi.fn(),
  }));

  // Mock WebSocket
  vi.stubGlobal('WebSocket', class MockWebSocket {
    static OPEN = 1;
    readyState = 1;
    onopen: (() => void) | null = null;
    onmessage: ((e: MessageEvent) => void) | null = null;
    onclose: (() => void) | null = null;
    onerror: ((e: Event) => void) | null = null;
    send = vi.fn();
    close = vi.fn();
  });

  // Mock matchMedia
  Object.defineProperty(window, 'matchMedia', {
    writable: true,
    value: vi.fn().mockImplementation((query: string) => ({
      matches: false,
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    })),
  });
});
