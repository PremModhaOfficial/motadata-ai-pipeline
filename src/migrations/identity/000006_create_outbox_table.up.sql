-- Migration: 000006_create_outbox_table
-- Database: motadata_identity (tenant schema :schema)
-- Description: Service-prefixed event outbox for reliable NATS publishing (LP-1: CRITICAL)
-- Migration tracking: x-migrations-table=schema_migrations_identity

CREATE TABLE IF NOT EXISTS :schema.identity_outbox_events (
    id             UUID NOT NULL DEFAULT gen_random_uuid(),
    aggregate_type TEXT NOT NULL
        CONSTRAINT chk_identity_outbox_aggregate_type_len CHECK (char_length(aggregate_type) <= 100),
    aggregate_id   UUID NOT NULL,
    event_type     TEXT NOT NULL
        CONSTRAINT chk_identity_outbox_event_type_len CHECK (char_length(event_type) <= 200),
    payload        JSONB NOT NULL,
    published_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by     UUID NOT NULL,
    updated_by     UUID NOT NULL,
    is_deleted     BOOLEAN NOT NULL DEFAULT false,
    deleted_at     TIMESTAMPTZ,
    version        INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_identity_outbox_events PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.identity_outbox_events IS 'Event outbox for reliable NATS JetStream publishing. Service-prefixed to avoid cross-service collisions in shared tenant database.';
COMMENT ON COLUMN :schema.identity_outbox_events.aggregate_type IS 'Domain aggregate type (e.g. user, role, group, session)';
COMMENT ON COLUMN :schema.identity_outbox_events.aggregate_id IS 'UUID of the domain aggregate that changed';
COMMENT ON COLUMN :schema.identity_outbox_events.event_type IS 'Full NATS event subject (e.g. tenant.{tid}.identity.user.event.created)';
COMMENT ON COLUMN :schema.identity_outbox_events.payload IS 'MsgPack payload serialized to JSONB for storage; re-serialized to MsgPack on publish';
COMMENT ON COLUMN :schema.identity_outbox_events.published_at IS 'Set when event is successfully published to NATS JetStream. NULL = pending.';
