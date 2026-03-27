-- [traces-to: migration]
-- =============================================================================
-- Management Schema Migration — _mgmt (motadata_incident database)
-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb
--
-- Creates the _mgmt management schema and its core tables:
--   - _mgmt.tenants           : tenant registry (schema name → tenant UUID)
--   - _mgmt.schema_migrations : per-tenant migration state tracking
--   - _mgmt.provisioning_log  : audit of tenant schema lifecycle events
--
-- NOTE: Uses literal '_mgmt' schema — NOT the :schema placeholder.
--       The :schema placeholder is used ONLY in per-tenant migrations.
-- NOTE: golang-migrate tracking table: x-migrations-table=schema_migrations_mgmt
--       in the _mgmt schema itself.
-- =============================================================================

-- Create management schema (idempotent)
CREATE SCHEMA IF NOT EXISTS _mgmt;

-- ---------------------------------------------------------------------------
-- _mgmt.tenants — registry of all tenant schemas in this database
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS _mgmt.tenants (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    updated_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    -- Tenant identity
    schema_name         TEXT            NOT NULL,
    tenant_slug         TEXT            NOT NULL,
    status              TEXT            NOT NULL DEFAULT 'active',
    suspended_at        TIMESTAMPTZ,
    archived_at         TIMESTAMPTZ,
    metadata            JSONB           NOT NULL DEFAULT '{}'::jsonb,

    CONSTRAINT pk_tenants PRIMARY KEY (id),
    CONSTRAINT tenants_schema_name_unique UNIQUE (schema_name),
    CONSTRAINT tenants_slug_unique UNIQUE (tenant_slug),
    CONSTRAINT chk_tenants_status CHECK (status IN ('active', 'suspended', 'archived')),
    CONSTRAINT chk_tenants_schema_name_len CHECK (char_length(schema_name) <= 20),
    CONSTRAINT chk_tenants_slug_len CHECK (char_length(tenant_slug) <= 100)
);

COMMENT ON TABLE _mgmt.tenants IS
    'Tenant registry: maps tenant UUIDs to t_{8hex} schema names. One row per tenant in this database.';
COMMENT ON COLUMN _mgmt.tenants.schema_name IS
    'PostgreSQL schema name in format t_{8hex}. Used for connection routing via search_path.';
COMMENT ON COLUMN _mgmt.tenants.status IS
    'active | suspended | archived. Suspended tenants block new connections; archived schemas are dropped.';

-- Fast lookup by schema_name (used by every request for connection routing)
CREATE INDEX IF NOT EXISTS idx_tenants_schema_name
    ON _mgmt.tenants (schema_name);

-- Active tenant lookup (most common operational query)
CREATE INDEX IF NOT EXISTS idx_tenants_status_active
    ON _mgmt.tenants (status)
    WHERE status = 'active';

-- ---------------------------------------------------------------------------
-- _mgmt.schema_migrations — tracks per-tenant migration state
-- Used by MigrateAllTenantSchemas worker pool to track applied versions.
-- NOTE: This table tracks application-level migration history for all tenants.
--       golang-migrate's own tracking (schema_migrations_<service>) lives per
--       tenant schema — not in _mgmt.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS _mgmt.schema_migrations (
    id                  BIGSERIAL       NOT NULL,
    tenant_id           UUID            NOT NULL,
    schema_name         TEXT            NOT NULL,
    version             TEXT            NOT NULL,
    applied_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    direction           TEXT            NOT NULL DEFAULT 'up',
    execution_ms        INTEGER,

    CONSTRAINT pk_schema_migrations PRIMARY KEY (id),
    CONSTRAINT schema_migrations_tenant_version_dir_unique
        UNIQUE (tenant_id, version, direction),
    CONSTRAINT chk_schema_migrations_direction CHECK (direction IN ('up', 'down')),
    CONSTRAINT chk_schema_migrations_version_len CHECK (char_length(version) <= 20)
);

COMMENT ON TABLE _mgmt.schema_migrations IS
    'Per-tenant migration version tracking. Managed by MigrateAllTenantSchemas worker pool.';
COMMENT ON COLUMN _mgmt.schema_migrations.version IS
    'Migration version string, e.g. "000001". Matches file prefix in service migrations/ dirs.';
COMMENT ON COLUMN _mgmt.schema_migrations.direction IS
    'up (applied) or down (rolled back).';

CREATE INDEX IF NOT EXISTS idx_schema_migrations_tenant_id
    ON _mgmt.schema_migrations (tenant_id);

CREATE INDEX IF NOT EXISTS idx_schema_migrations_schema_name
    ON _mgmt.schema_migrations (schema_name);

-- ---------------------------------------------------------------------------
-- _mgmt.provisioning_log — audit of tenant schema creation and archival
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS _mgmt.provisioning_log (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    updated_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    tenant_id           UUID            NOT NULL,
    event_type          TEXT            NOT NULL,
    schema_name         TEXT            NOT NULL,
    actor_id            UUID,
    details             JSONB           NOT NULL DEFAULT '{}'::jsonb,
    occurred_at         TIMESTAMPTZ     NOT NULL DEFAULT now(),

    CONSTRAINT pk_provisioning_log PRIMARY KEY (id),
    CONSTRAINT chk_provisioning_log_event_type CHECK (
        event_type IN ('schema_created', 'schema_archived', 'migration_applied', 'migration_rolled_back', 'schema_suspended')
    )
);

COMMENT ON TABLE _mgmt.provisioning_log IS
    'Audit log for tenant schema lifecycle events. Immutable in practice — never soft-deleted.';
COMMENT ON COLUMN _mgmt.provisioning_log.event_type IS
    'schema_created | schema_archived | migration_applied | migration_rolled_back | schema_suspended';
COMMENT ON COLUMN _mgmt.provisioning_log.actor_id IS
    'Admin user UUID who triggered the provisioning action. NULL for system-automated events.';

CREATE INDEX IF NOT EXISTS idx_provisioning_log_tenant_id
    ON _mgmt.provisioning_log (tenant_id);

CREATE INDEX IF NOT EXISTS idx_provisioning_log_occurred_at
    ON _mgmt.provisioning_log (occurred_at DESC);
