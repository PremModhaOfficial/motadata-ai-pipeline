// Global type declarations for the frontend application

// Extend Window with any global utilities (if needed)
declare global {
  interface Window {
    /** DuckDB WASM instance — set by DuckDBManager after init */
    __duckdbInitialized?: boolean;
  }
}

// Ensure this file is treated as a module
export {};
