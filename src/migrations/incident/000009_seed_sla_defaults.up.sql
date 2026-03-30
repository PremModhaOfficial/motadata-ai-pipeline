-- Migration: 000009_seed_sla_defaults
-- Database: motadata_incident (tenant schema :schema)
-- Description: Seed default SLA policy, targets, and default business hours schedule
-- Migration tracking: x-migrations-table=schema_migrations_incident

DO $$
DECLARE
    v_system_id UUID := '00000000-0000-0000-0000-000000000001'::UUID;
    v_default_policy_id UUID := '00000000-0000-0000-0002-000000000001'::UUID;
BEGIN
    -- Default SLA policy: 24x7 (no business hours restriction)
    INSERT INTO :schema.sla_policies (id, schedule_type, schedule_id, created_by, updated_by)
    VALUES (v_default_policy_id, '24x7', NULL, v_system_id, v_system_id)
    ON CONFLICT DO NOTHING;

    -- Default SLA targets per priority
    INSERT INTO :schema.sla_targets (policy_id, priority, response_minutes, resolution_minutes, created_by, updated_by)
    VALUES
        (v_default_policy_id, 'P1', 15,   240,  v_system_id, v_system_id),
        (v_default_policy_id, 'P2', 30,   480,  v_system_id, v_system_id),
        (v_default_policy_id, 'P3', 120,  1440, v_system_id, v_system_id),
        (v_default_policy_id, 'P4', 480,  2880, v_system_id, v_system_id)
    ON CONFLICT (policy_id, priority) DO NOTHING;
END $$;
