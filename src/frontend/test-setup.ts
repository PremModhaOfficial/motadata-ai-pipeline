// [traces-to: frontend-scaffold]
import '@testing-library/jest-dom';
import { cleanup } from '@testing-library/react';
import { afterEach, vi } from 'vitest';

// Auto-cleanup after each test to prevent memory leaks and test pollution
afterEach(() => {
  cleanup();
});

// Mock import.meta.env for tests
vi.stubEnv('VITE_API_URL', 'http://localhost:8080');
vi.stubEnv('VITE_WS_URL', 'ws://localhost:8080/ws');
vi.stubEnv('VITE_APP_TITLE', 'Motadata Test');

// Mock DuckDB WASM (not available in jsdom)
vi.mock('@duckdb/duckdb-wasm', () => ({
  getJsDelivrBundles: vi.fn(() => ({})),
  selectBundle: vi.fn(() => Promise.resolve({ mainModule: '', mainWorker: '', pthreadWorker: '' })),
  ConsoleLogger: vi.fn(),
  LogLevel: { WARNING: 'warning' },
  AsyncDuckDB: vi.fn().mockImplementation(() => ({
    instantiate: vi.fn(),
    connect: vi.fn(() =>
      Promise.resolve({
        prepare: vi.fn(() =>
          Promise.resolve({
            query: vi.fn(() =>
              Promise.resolve({
                toArray: vi.fn(() => []),
              }),
            ),
            close: vi.fn(),
          }),
        ),
        close: vi.fn(),
      }),
    ),
  })),
}));
