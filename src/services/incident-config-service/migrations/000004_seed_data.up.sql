-- [traces-to: migration]
-- =============================================================================
-- incident-config-service — Migration 000004: Seed data
-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb
--
-- Seeds default category_settings singleton row per tenant.
-- Uses INSERT ... ON CONFLICT DO NOTHING for idempotency.
-- No sensitive data seeded.
-- golang-migrate tracking: x-migrations-table=schema_migrations_incident_config
-- =============================================================================

-- Seed default category_settings (singleton per tenant)
-- App layer ensures at most one active (is_deleted=false) row exists.
INSERT INTO :schema.category_settings (
    id,
    created_by,
    updated_by,
    category_required,
    require_leaf_only
) VALUES (
    gen_random_uuid(),
    '00000000-0000-0000-0000-000000000000',
    '00000000-0000-0000-0000-000000000000',
    'optional',
    true
)
ON CONFLICT DO NOTHING;
