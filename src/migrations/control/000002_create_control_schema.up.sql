-- Migration: 000002_create_control_schema
-- Database: motadata_control
-- Description: Global tenant management tables in _mgmt schema
-- tenant-service owns BC-5: Tenant Management
-- Migration tracking: x-migrations-table=schema_migrations_control

CREATE SCHEMA IF NOT EXISTS _mgmt;

COMMENT ON SCHEMA _mgmt IS 'Global management schema: master tenant registry, cross-database tenant state';

-- Master tenant registry: one row per tenant across the entire platform
CREATE TABLE IF NOT EXISTS _mgmt.tenants (
    id                  UUID NOT NULL DEFAULT gen_random_uuid(),
    tenant_id           TEXT NOT NULL
        CONSTRAINT chk_tenants_tenant_id_len CHECK (char_length(tenant_id) <= 64),
    name                TEXT NOT NULL
        CONSTRAINT chk_tenants_name_len CHECK (char_length(name) <= 200),
    subdomain           TEXT NOT NULL
        CONSTRAINT chk_tenants_subdomain_len CHECK (char_length(subdomain) <= 100),
    status              TEXT NOT NULL DEFAULT 'provisioning'
        CONSTRAINT chk_tenants_status CHECK (status IN ('provisioning', 'active', 'suspended', 'deprovisioning', 'deprovisioned')),
    admin_email         TEXT NOT NULL
        CONSTRAINT chk_tenants_admin_email_len CHECK (char_length(admin_email) <= 255),
    plan_tier           TEXT NOT NULL DEFAULT 'standard'
        CONSTRAINT chk_tenants_plan_tier_len CHECK (char_length(plan_tier) <= 50),
    provisioned_at      TIMESTAMPTZ,
    suspended_at        TIMESTAMPTZ,
    deprovisioned_at    TIMESTAMPTZ,
    metadata            JSONB NOT NULL DEFAULT '{}'::JSONB,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          UUID NOT NULL,
    updated_by          UUID NOT NULL,
    is_deleted          BOOLEAN NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_tenants PRIMARY KEY (id),
    CONSTRAINT uq_tenants_tenant_id UNIQUE (tenant_id),
    CONSTRAINT uq_tenants_subdomain UNIQUE (subdomain)
);

COMMENT ON TABLE _mgmt.tenants IS 'Master tenant registry. One row per tenant. Status lifecycle: provisioning -> active -> suspended -> deprovisioning -> deprovisioned.';
COMMENT ON COLUMN _mgmt.tenants.tenant_id IS 'Logical tenant identifier used in NATS subjects and schema names (e.g. t_a1b2c3d4)';
COMMENT ON COLUMN _mgmt.tenants.subdomain IS 'Tenant subdomain for routing (e.g. acme -> acme.motadata.io)';
COMMENT ON COLUMN _mgmt.tenants.status IS 'provisioning | active | suspended | deprovisioning | deprovisioned';
COMMENT ON COLUMN _mgmt.tenants.admin_email IS 'Initial admin user email address for tenant provisioning';
COMMENT ON COLUMN _mgmt.tenants.plan_tier IS 'Subscription plan tier (e.g. standard, enterprise)';
COMMENT ON COLUMN _mgmt.tenants.metadata IS 'Flexible JSONB metadata for plan-specific configuration and feature flags';
COMMENT ON COLUMN _mgmt.tenants.version IS 'Optimistic locking version counter';

-- Per-database schema tracking: records which schemas have been provisioned per app-database
CREATE TABLE IF NOT EXISTS _mgmt.tenant_schema_assignments (
    id              UUID NOT NULL DEFAULT gen_random_uuid(),
    tenant_id       TEXT NOT NULL
        CONSTRAINT chk_tsa_tenant_id_len CHECK (char_length(tenant_id) <= 64),
    app_database    TEXT NOT NULL
        CONSTRAINT chk_tsa_app_database CHECK (app_database IN ('motadata_identity', 'motadata_incident', 'motadata_notification')),
    schema_name     TEXT NOT NULL
        CONSTRAINT chk_tsa_schema_name_len CHECK (char_length(schema_name) <= 64),
    migration_version INTEGER NOT NULL DEFAULT 0,
    status          TEXT NOT NULL DEFAULT 'pending'
        CONSTRAINT chk_tsa_status CHECK (status IN ('pending', 'provisioned', 'failed', 'deprovisioned')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      UUID NOT NULL,
    updated_by      UUID NOT NULL,
    is_deleted      BOOLEAN NOT NULL DEFAULT false,
    deleted_at      TIMESTAMPTZ,
    version         INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_tenant_schema_assignments PRIMARY KEY (id),
    CONSTRAINT uq_tsa_tenant_database UNIQUE (tenant_id, app_database)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE _mgmt.tenant_schema_assignments IS 'Tracks which PostgreSQL schema is assigned to each tenant in each app-database. Used by DAL MigrateAllTenantSchemas worker pool.';
COMMENT ON COLUMN _mgmt.tenant_schema_assignments.tenant_id IS 'References _mgmt.tenants.tenant_id — DAL enforces';
COMMENT ON COLUMN _mgmt.tenant_schema_assignments.app_database IS 'App database name: motadata_identity | motadata_incident | motadata_notification';
COMMENT ON COLUMN _mgmt.tenant_schema_assignments.schema_name IS 'PostgreSQL schema name in the target app-database (e.g. t_a1b2c3d4)';
COMMENT ON COLUMN _mgmt.tenant_schema_assignments.migration_version IS 'Last successfully applied migration version number for this schema';
COMMENT ON COLUMN _mgmt.tenant_schema_assignments.status IS 'pending | provisioned | failed | deprovisioned';
COMMENT ON COLUMN _mgmt.tenant_schema_assignments.version IS 'Optimistic locking version counter';
