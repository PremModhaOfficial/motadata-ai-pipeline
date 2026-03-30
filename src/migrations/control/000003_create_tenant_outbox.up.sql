-- Migration: 000003_create_tenant_outbox
-- Database: motadata_control
-- Description: Service-prefixed event outbox for tenant-service (LP-1)
-- NOTE: tenant-service operates on _mgmt schema, not per-tenant schema
-- The outbox table lives in _mgmt schema (no :schema placeholder)
-- Migration tracking: x-migrations-table=schema_migrations_control

CREATE TABLE IF NOT EXISTS _mgmt.tenant_outbox_events (
    id             UUID NOT NULL DEFAULT gen_random_uuid(),
    aggregate_type TEXT NOT NULL
        CONSTRAINT chk_tenant_outbox_aggregate_type_len CHECK (char_length(aggregate_type) <= 100),
    aggregate_id   UUID NOT NULL,
    event_type     TEXT NOT NULL
        CONSTRAINT chk_tenant_outbox_event_type_len CHECK (char_length(event_type) <= 200),
    payload        JSONB NOT NULL,
    published_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by     UUID NOT NULL,
    updated_by     UUID NOT NULL,
    is_deleted     BOOLEAN NOT NULL DEFAULT false,
    deleted_at     TIMESTAMPTZ,
    version        INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_tenant_outbox_events PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE _mgmt.tenant_outbox_events IS 'Event outbox for tenant-service reliable NATS JetStream publishing. In _mgmt schema as tenant-service is not tenant-scoped.';
COMMENT ON COLUMN _mgmt.tenant_outbox_events.aggregate_type IS 'Domain aggregate type (e.g. tenant, schema_assignment)';
COMMENT ON COLUMN _mgmt.tenant_outbox_events.aggregate_id IS 'UUID of the domain aggregate that changed';
COMMENT ON COLUMN _mgmt.tenant_outbox_events.event_type IS 'Full NATS event subject (e.g. tenant.mgmt.tenant.tenant.event.provisioned)';
COMMENT ON COLUMN _mgmt.tenant_outbox_events.payload IS 'MsgPack payload serialized to JSONB for storage';
COMMENT ON COLUMN _mgmt.tenant_outbox_events.published_at IS 'Set when published to NATS JetStream. NULL = pending.';
