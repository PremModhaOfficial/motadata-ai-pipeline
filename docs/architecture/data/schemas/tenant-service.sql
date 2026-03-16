-- =============================================================================
-- tenant-service Database Schema
-- Service: tenant-service (Bounded Context: Tenant Management)
-- Database: SHARED control-plane PostgreSQL — NOT per-tenant
-- This is the ONLY schema that is NOT in a per-tenant database.
-- It serves as the tenant registry and stores connection metadata for all tenants.
-- Run: 858978e0-72d7-4160-8f9a-9494cf138bb9
-- Applied via: golang-migrate on control-plane database at service startup
-- =============================================================================
-- IMPORTANT: This schema DOES include tenant-identifying columns (id, name, db_name)
-- because this IS the tenant registry. All other service schemas have NO tenant_id.
-- =============================================================================

-- =============================================================================
-- Custom Types
-- =============================================================================

CREATE TYPE tenant_status AS ENUM ('provisioning', 'active', 'suspended');

-- =============================================================================
-- updated_at trigger function
-- =============================================================================

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- =============================================================================
-- Table: tenants
-- Aggregate Root for Tenant entity.
-- Stores tenant identity + the database connection metadata for TenantDBResolver.
-- db_credentials_encrypted: AES-256-GCM encrypted JSON containing
--   {username, password}. Encryption key from AWS KMS.
--   NEVER exposed in API responses or logs.
-- migration_version: tracks the highest successfully applied migration sequence
--   number across this tenant's dedicated database (e.g., "000012").
-- provisioned_at: set when status transitions to 'active'.
-- =============================================================================

CREATE TABLE tenants (
    id                       UUID          NOT NULL DEFAULT gen_random_uuid(),
    name                     VARCHAR(200)  NOT NULL,
    status                   tenant_status NOT NULL DEFAULT 'provisioning',
    db_host                  VARCHAR(255)  NOT NULL,
    db_port                  INT           NOT NULL DEFAULT 5432,
    db_name                  VARCHAR(100)  NOT NULL,
    db_credentials_encrypted BYTEA         NOT NULL,
    migration_version        VARCHAR(50)   NOT NULL DEFAULT '000000',
    provisioned_at           TIMESTAMPTZ,
    created_at               TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at               TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_tenants PRIMARY KEY (id),
    CONSTRAINT uq_tenants_name    UNIQUE (name),
    CONSTRAINT uq_tenants_db_name UNIQUE (db_name),
    CONSTRAINT chk_tenants_db_port CHECK (db_port > 0 AND db_port <= 65535)
);

-- Primary access pattern: TenantDBResolver lookup by tenant name or id
CREATE INDEX idx_tenants_name   ON tenants (name);
CREATE INDEX idx_tenants_status ON tenants (status);

CREATE TRIGGER trg_tenants_updated_at
    BEFORE UPDATE ON tenants
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =============================================================================
-- Table: tenant_migration_log
-- Tracks migration execution history per tenant for audit and rollback tracking.
-- Applied at: the migration run timestamp.
-- Allows: "which tenants are behind on migration X?" queries.
-- =============================================================================

CREATE TABLE tenant_migration_log (
    id                UUID        NOT NULL DEFAULT gen_random_uuid(),
    tenant_id         UUID        NOT NULL,
    migration_version VARCHAR(50) NOT NULL,
    migration_name    VARCHAR(255) NOT NULL,
    direction         VARCHAR(4)  NOT NULL,
    applied_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    duration_ms       INT,
    status            VARCHAR(20) NOT NULL DEFAULT 'success',
    error_message     TEXT,

    CONSTRAINT pk_tenant_migration_log PRIMARY KEY (id),
    CONSTRAINT fk_tml_tenant FOREIGN KEY (tenant_id)
        REFERENCES tenants (id) ON DELETE CASCADE,
    CONSTRAINT chk_tml_direction CHECK (direction IN ('up', 'down')),
    CONSTRAINT chk_tml_status    CHECK (status IN ('success', 'failed'))
);

CREATE INDEX idx_tml_tenant_id ON tenant_migration_log (tenant_id, applied_at DESC);
CREATE INDEX idx_tml_version   ON tenant_migration_log (migration_version);
-- Find tenants at a specific version for coordinated rollout monitoring
CREATE INDEX idx_tml_version_tenant ON tenant_migration_log (migration_version, tenant_id);

-- =============================================================================
-- Table: outbox_events
-- Transactional outbox for NATS JetStream event publishing.
-- Note: tenant-service events use BOTH prefixed and non-prefixed subjects:
--   tenant.{tid}.tenant.registered      (after name + ID are known)
--   tenant.{tid}.tenant.provisioned     (after DB is ready and seeded)
--   tenant.{tid}.tenant.suspended
--   tenant.{tid}.tenant.migration.completed
-- The outbox poller substitutes {tid} with the actual tenant_id at publish time
-- using the nats_subject template stored in this table.
-- =============================================================================

CREATE TABLE outbox_events (
    id           UUID        NOT NULL DEFAULT gen_random_uuid(),
    aggregate_id UUID        NOT NULL,
    event_type   VARCHAR(200) NOT NULL,
    nats_subject VARCHAR(500) NOT NULL,
    payload      JSONB        NOT NULL,
    published_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_outbox_events PRIMARY KEY (id)
);

CREATE INDEX idx_outbox_unpublished ON outbox_events (created_at ASC)
    WHERE published_at IS NULL;
CREATE INDEX idx_outbox_aggregate   ON outbox_events (aggregate_id);
