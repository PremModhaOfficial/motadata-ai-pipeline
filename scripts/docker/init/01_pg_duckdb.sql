-- Install pg_duckdb extension for analytics queries
-- This runs on first container start via /docker-entrypoint-initdb.d/
-- Using duckdb/duckdb:latest image which has pg_duckdb pre-installed
CREATE EXTENSION IF NOT EXISTS pg_duckdb;
