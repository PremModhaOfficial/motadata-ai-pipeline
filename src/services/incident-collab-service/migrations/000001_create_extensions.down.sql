-- [traces-to: migration]
-- =============================================================================
-- DOWN: incident-collab-service — Migration 000001: Extensions
-- Extensions are shared database resources. NOT dropped in DOWN migration.
-- =============================================================================

SELECT 1; -- no-op placeholder for golang-migrate
