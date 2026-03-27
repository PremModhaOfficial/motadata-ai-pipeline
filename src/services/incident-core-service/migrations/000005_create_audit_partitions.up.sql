-- [traces-to: migration]
-- =============================================================================
-- incident-core-service — Migration 000005: Audit partition bootstrap
-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb
--
-- Creates initial monthly partition tables for audit_entries.
-- The migration runner must create 3 months of partitions at startup
-- and the background partition manager creates future months on a schedule.
-- golang-migrate tracking: x-migrations-table=schema_migrations_incident_core
-- =============================================================================

-- Partition for 2026-03 (current month at initial deployment)
CREATE TABLE IF NOT EXISTS :schema.audit_entries_2026_03
    PARTITION OF :schema.audit_entries
    FOR VALUES FROM ('2026-03-01') TO ('2026-04-01');

-- Partition for 2026-04 (next month)
CREATE TABLE IF NOT EXISTS :schema.audit_entries_2026_04
    PARTITION OF :schema.audit_entries
    FOR VALUES FROM ('2026-04-01') TO ('2026-05-01');

-- Partition for 2026-05 (month after next — lookahead buffer)
CREATE TABLE IF NOT EXISTS :schema.audit_entries_2026_05
    PARTITION OF :schema.audit_entries
    FOR VALUES FROM ('2026-05-01') TO ('2026-06-01');

COMMENT ON TABLE :schema.audit_entries_2026_03 IS
    'Monthly partition of audit_entries for 2026-03. Auto-created by bootstrap migration.';
COMMENT ON TABLE :schema.audit_entries_2026_04 IS
    'Monthly partition of audit_entries for 2026-04. Auto-created by bootstrap migration.';
COMMENT ON TABLE :schema.audit_entries_2026_05 IS
    'Monthly partition of audit_entries for 2026-05. Auto-created by bootstrap migration.';
