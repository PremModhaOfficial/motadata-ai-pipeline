-- Install pg_duckdb extension for analytics queries (if available)
-- This runs on first container start via /docker-entrypoint-initdb.d/
-- pg_duckdb may not be available on standard postgres:18 image — skip gracefully
DO $$
BEGIN
    CREATE EXTENSION IF NOT EXISTS pg_duckdb;
    RAISE NOTICE 'pg_duckdb extension installed successfully';
EXCEPTION WHEN OTHERS THEN
    RAISE NOTICE 'pg_duckdb extension not available — analytics will use standard PostgreSQL';
END $$;
