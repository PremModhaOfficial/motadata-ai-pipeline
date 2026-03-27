-- [traces-to: migration]
-- =============================================================================
-- incident-sla-service — Migration 000005: Seed data
-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb
--
-- Seeds:
--   1. Default 24x7 business hours schedule
--   2. Default SLA target configs (P1-P4, response+resolution)
-- Uses INSERT ... ON CONFLICT DO NOTHING for idempotency.
-- No sensitive data seeded.
-- golang-migrate tracking: x-migrations-table=schema_migrations_incident_sla
-- =============================================================================

-- Seed default 24x7 business hours schedule
INSERT INTO :schema.business_hours_schedules (
    id,
    created_by,
    updated_by,
    name,
    description,
    timezone,
    working_hours,
    is_default
) VALUES (
    '00000000-0000-0000-0000-000000000001',
    '00000000-0000-0000-0000-000000000000',
    '00000000-0000-0000-0000-000000000000',
    '24x7',
    'Round-the-clock support schedule. All hours, all days.',
    'UTC',
    '[{"day":0,"start":"00:00","end":"23:59"},{"day":1,"start":"00:00","end":"23:59"},{"day":2,"start":"00:00","end":"23:59"},{"day":3,"start":"00:00","end":"23:59"},{"day":4,"start":"00:00","end":"23:59"},{"day":5,"start":"00:00","end":"23:59"},{"day":6,"start":"00:00","end":"23:59"}]',
    true
)
ON CONFLICT DO NOTHING;

-- Seed default SLA target configs per priority and type
-- P1 Response: 1 hour (3600s), P1 Resolution: 4 hours (14400s)
INSERT INTO :schema.sla_targets_config (
    created_by, updated_by, priority, sla_type, target_seconds, schedule_id, is_active
) VALUES
    ('00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'p1', 'response',   3600,   NULL, true),
    ('00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'p1', 'resolution',  14400,  NULL, true),
    ('00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'p2', 'response',   14400,  NULL, true),
    ('00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'p2', 'resolution',  28800,  NULL, true),
    ('00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'p3', 'response',   28800,  NULL, true),
    ('00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'p3', 'resolution',  72000,  NULL, true),
    ('00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'p4', 'response',   86400,  NULL, true),
    ('00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'p4', 'resolution',  259200, NULL, true)
ON CONFLICT (priority, sla_type) DO NOTHING;
