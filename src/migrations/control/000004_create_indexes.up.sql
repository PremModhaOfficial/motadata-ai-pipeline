-- Migration: 000004_create_indexes
-- Database: motadata_control
-- Description: All B-tree and GIN indexes for control database tables
-- Migration tracking: x-migrations-table=schema_migrations_control
-- NOTE: All indexes use CONCURRENTLY — must run OUTSIDE transaction block

-- tenants indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tenants_status
    ON _mgmt.tenants (status) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tenants_subdomain
    ON _mgmt.tenants (subdomain) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tenants_created_at
    ON _mgmt.tenants (created_at DESC) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tenants_metadata
    ON _mgmt.tenants USING GIN (metadata) WHERE is_deleted = false;

-- tenant_schema_assignments indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tsa_tenant_id
    ON _mgmt.tenant_schema_assignments (tenant_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tsa_app_database
    ON _mgmt.tenant_schema_assignments (app_database, status) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tsa_status
    ON _mgmt.tenant_schema_assignments (status) WHERE is_deleted = false;

-- tenant_outbox_events indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tenant_outbox_unpublished
    ON _mgmt.tenant_outbox_events (created_at ASC) WHERE published_at IS NULL AND is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tenant_outbox_aggregate_id
    ON _mgmt.tenant_outbox_events (aggregate_id) WHERE is_deleted = false;
