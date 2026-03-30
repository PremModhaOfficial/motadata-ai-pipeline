-- Install pg_duckdb extension for analytics queries (production only)
-- In dev mode with postgres:16-alpine, pg_duckdb is not available.
-- Analytics queries fall back to standard PostgreSQL planner.
-- In production, use duckdb/duckdb:latest which has pg_duckdb pre-installed.
DO $$
BEGIN
  CREATE EXTENSION IF NOT EXISTS pg_duckdb;
EXCEPTION WHEN OTHERS THEN
  RAISE NOTICE 'pg_duckdb not available — analytics will use PostgreSQL planner (dev mode)';
END
$$;
