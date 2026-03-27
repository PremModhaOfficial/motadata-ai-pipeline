-- [traces-to: migration]
-- =============================================================================
-- DOWN: incident-core-service — Migration 000001: Extensions
-- NOTE: Extensions are database-scoped and shared across services.
-- We do NOT drop extensions in DOWN migrations to avoid breaking co-tenant services.
-- =============================================================================

-- Intentionally empty: extensions are shared database resources.
-- DROP EXTENSION IF EXISTS "uuid-ossp";  -- UNSAFE: other services depend on this
-- DROP EXTENSION IF EXISTS "pgcrypto";   -- UNSAFE: other services depend on this
SELECT 1; -- no-op placeholder for golang-migrate
