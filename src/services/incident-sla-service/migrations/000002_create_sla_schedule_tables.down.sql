-- [traces-to: migration]
-- =============================================================================
-- DOWN: incident-sla-service — Migration 000002: Schedule and policy tables
-- =============================================================================

DROP TABLE IF EXISTS :schema.sla_targets_config CASCADE;
DROP TABLE IF EXISTS :schema.holidays CASCADE;
DROP TABLE IF EXISTS :schema.business_hours_schedules CASCADE;
