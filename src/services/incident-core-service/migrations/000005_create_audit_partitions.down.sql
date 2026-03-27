-- [traces-to: migration]
-- =============================================================================
-- DOWN: incident-core-service — Migration 000005: Audit partition bootstrap
-- =============================================================================

DROP TABLE IF EXISTS :schema.audit_entries_2026_05 CASCADE;
DROP TABLE IF EXISTS :schema.audit_entries_2026_04 CASCADE;
DROP TABLE IF EXISTS :schema.audit_entries_2026_03 CASCADE;
