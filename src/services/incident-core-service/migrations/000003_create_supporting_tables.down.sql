-- [traces-to: migration]
-- =============================================================================
-- DOWN: incident-core-service — Migration 000003: Supporting tables
-- =============================================================================

DROP TABLE IF EXISTS :schema.core_outbox_events CASCADE;
DROP TABLE IF EXISTS :schema.saved_filter_presets CASCADE;
DROP TABLE IF EXISTS :schema.incident_links CASCADE;
DROP TABLE IF EXISTS :schema.audit_entries CASCADE;
