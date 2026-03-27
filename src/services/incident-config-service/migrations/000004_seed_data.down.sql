-- [traces-to: migration]
-- =============================================================================
-- DOWN: incident-config-service — Migration 000004: Seed data
-- Removes seeded default category_settings row.
-- NOTE: This identifies the seed row by system actor UUID to avoid
--       accidentally removing tenant-configured data.
-- =============================================================================

DELETE FROM :schema.category_settings
WHERE created_by = '00000000-0000-0000-0000-000000000000'
  AND is_deleted = false;
