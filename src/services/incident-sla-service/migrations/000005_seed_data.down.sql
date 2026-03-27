-- [traces-to: migration]
-- =============================================================================
-- DOWN: incident-sla-service — Migration 000005: Seed data
-- Removes seeded default SLA config rows (identified by system actor UUID).
-- =============================================================================

DELETE FROM :schema.sla_targets_config
WHERE created_by = '00000000-0000-0000-0000-000000000000';

DELETE FROM :schema.business_hours_schedules
WHERE id = '00000000-0000-0000-0000-000000000001';
