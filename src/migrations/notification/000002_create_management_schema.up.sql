-- Migration: 000002_create_management_schema
-- Database: motadata_notification
-- Description: Create _mgmt schema with tenant registry for notification database
-- Migration tracking: x-migrations-table=schema_migrations_notification

CREATE SCHEMA IF NOT EXISTS _mgmt;

COMMENT ON SCHEMA _mgmt IS 'Management schema: tenant registry and system configuration for motadata_notification';

CREATE TABLE IF NOT EXISTS _mgmt.tenant_registry (
    id               UUID NOT NULL DEFAULT gen_random_uuid(),
    tenant_id        TEXT NOT NULL
        CONSTRAINT chk_notif_tenant_registry_tenant_id_len CHECK (char_length(tenant_id) <= 64),
    schema_name      TEXT NOT NULL
        CONSTRAINT chk_notif_tenant_registry_schema_name_len CHECK (char_length(schema_name) <= 64),
    status           TEXT NOT NULL DEFAULT 'active'
        CONSTRAINT chk_notif_tenant_registry_status CHECK (status IN ('active', 'suspended', 'deprovisioning', 'deprovisioned')),
    provisioned_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    suspended_at     TIMESTAMPTZ,
    deprovisioned_at TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by       UUID NOT NULL,
    updated_by       UUID NOT NULL,
    is_deleted       BOOLEAN NOT NULL DEFAULT false,
    deleted_at       TIMESTAMPTZ,
    version          INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_notif_tenant_registry PRIMARY KEY (id),
    CONSTRAINT uq_notif_tenant_registry_tenant_id UNIQUE (tenant_id),
    CONSTRAINT uq_notif_tenant_registry_schema_name UNIQUE (schema_name)
);

COMMENT ON TABLE _mgmt.tenant_registry IS 'Registry of all tenant schemas provisioned in motadata_notification database';
COMMENT ON COLUMN _mgmt.tenant_registry.tenant_id IS 'Logical tenant identifier (e.g. t_a1b2c3d4)';
COMMENT ON COLUMN _mgmt.tenant_registry.schema_name IS 'PostgreSQL schema name in this database (e.g. t_a1b2c3d4)';
COMMENT ON COLUMN _mgmt.tenant_registry.status IS 'Lifecycle state: active | suspended | deprovisioning | deprovisioned';
COMMENT ON COLUMN _mgmt.tenant_registry.version IS 'Optimistic locking version counter';
