-- [traces-to: migration]
-- =============================================================================
-- DOWN: Management Schema Migration — _mgmt
-- Reverses 000001_create_mgmt_schema.up.sql
-- WARNING: Drops all management tables. Use only in development environments.
-- =============================================================================

DROP INDEX IF EXISTS _mgmt.idx_provisioning_log_occurred_at;
DROP INDEX IF EXISTS _mgmt.idx_provisioning_log_tenant_id;
DROP TABLE IF EXISTS _mgmt.provisioning_log CASCADE;

DROP INDEX IF EXISTS _mgmt.idx_schema_migrations_schema_name;
DROP INDEX IF EXISTS _mgmt.idx_schema_migrations_tenant_id;
DROP TABLE IF EXISTS _mgmt.schema_migrations CASCADE;

DROP INDEX IF EXISTS _mgmt.idx_tenants_status_active;
DROP INDEX IF EXISTS _mgmt.idx_tenants_schema_name;
DROP TABLE IF EXISTS _mgmt.tenants CASCADE;

-- NOTE: Does NOT drop _mgmt schema itself — it may be shared with other migrations.
-- To fully remove: DROP SCHEMA IF EXISTS _mgmt CASCADE;
