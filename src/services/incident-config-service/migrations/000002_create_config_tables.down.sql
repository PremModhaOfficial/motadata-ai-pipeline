-- [traces-to: migration]
-- =============================================================================
-- DOWN: incident-config-service — Migration 000002: Configuration tables
-- =============================================================================

DROP TABLE IF EXISTS :schema.config_outbox_events CASCADE;
DROP TABLE IF EXISTS :schema.category_settings CASCADE;
DROP TABLE IF EXISTS :schema.dropdown_options CASCADE;
DROP TABLE IF EXISTS :schema.custom_field_definitions CASCADE;
DROP TABLE IF EXISTS :schema.categories CASCADE;
