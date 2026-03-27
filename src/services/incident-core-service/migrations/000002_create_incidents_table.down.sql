-- [traces-to: migration]
-- =============================================================================
-- DOWN: incident-core-service — Migration 000002: incidents table
-- =============================================================================

DROP TABLE IF EXISTS :schema.incidents CASCADE;
DROP SEQUENCE IF EXISTS :schema.incident_number_seq;
