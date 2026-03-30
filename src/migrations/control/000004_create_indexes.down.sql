-- Reverse of 000004_create_indexes

DROP INDEX IF EXISTS _mgmt.idx_tenant_outbox_aggregate_id;
DROP INDEX IF EXISTS _mgmt.idx_tenant_outbox_unpublished;
DROP INDEX IF EXISTS _mgmt.idx_tsa_status;
DROP INDEX IF EXISTS _mgmt.idx_tsa_app_database;
DROP INDEX IF EXISTS _mgmt.idx_tsa_tenant_id;
DROP INDEX IF EXISTS _mgmt.idx_tenants_metadata;
DROP INDEX IF EXISTS _mgmt.idx_tenants_created_at;
DROP INDEX IF EXISTS _mgmt.idx_tenants_subdomain;
DROP INDEX IF EXISTS _mgmt.idx_tenants_status;
