-- [traces-to: migration]
-- =============================================================================
-- incident-config-service — Migration 000001: Extensions
-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb
--
-- Enables required PostgreSQL extensions in the shared app database.
-- golang-migrate tracking: x-migrations-table=schema_migrations_incident_config
-- =============================================================================

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
