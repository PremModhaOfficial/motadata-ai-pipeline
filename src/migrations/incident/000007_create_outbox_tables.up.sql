-- Migration: 000007_create_outbox_tables
-- Database: motadata_incident (tenant schema :schema)
-- Description: Service-prefixed event outbox tables for incident-service and sla-service (LP-1: CRITICAL)
-- Both services share motadata_incident database — table names MUST be unique
-- Migration tracking: x-migrations-table=schema_migrations_incident

-- incident-service outbox
CREATE TABLE IF NOT EXISTS :schema.incident_outbox_events (
    id             UUID NOT NULL DEFAULT gen_random_uuid(),
    aggregate_type TEXT NOT NULL
        CONSTRAINT chk_incident_outbox_aggregate_type_len CHECK (char_length(aggregate_type) <= 100),
    aggregate_id   UUID NOT NULL,
    event_type     TEXT NOT NULL
        CONSTRAINT chk_incident_outbox_event_type_len CHECK (char_length(event_type) <= 200),
    payload        JSONB NOT NULL,
    published_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by     UUID NOT NULL,
    updated_by     UUID NOT NULL,
    is_deleted     BOOLEAN NOT NULL DEFAULT false,
    deleted_at     TIMESTAMPTZ,
    version        INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_incident_outbox_events PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.incident_outbox_events IS 'Event outbox for incident-service reliable NATS JetStream publishing. Service-prefixed to avoid collisions with sla_outbox_events in same database.';
COMMENT ON COLUMN :schema.incident_outbox_events.aggregate_type IS 'Domain aggregate type (e.g. incident, category, custom_field, conversation, task)';
COMMENT ON COLUMN :schema.incident_outbox_events.aggregate_id IS 'UUID of the domain aggregate that changed';
COMMENT ON COLUMN :schema.incident_outbox_events.event_type IS 'Full NATS event subject (e.g. tenant.{tid}.incident.incident.event.created)';
COMMENT ON COLUMN :schema.incident_outbox_events.payload IS 'MsgPack payload serialized to JSONB for storage';
COMMENT ON COLUMN :schema.incident_outbox_events.published_at IS 'Set when published to NATS JetStream. NULL = pending.';

-- sla-service outbox
CREATE TABLE IF NOT EXISTS :schema.sla_outbox_events (
    id             UUID NOT NULL DEFAULT gen_random_uuid(),
    aggregate_type TEXT NOT NULL
        CONSTRAINT chk_sla_outbox_aggregate_type_len CHECK (char_length(aggregate_type) <= 100),
    aggregate_id   UUID NOT NULL,
    event_type     TEXT NOT NULL
        CONSTRAINT chk_sla_outbox_event_type_len CHECK (char_length(event_type) <= 200),
    payload        JSONB NOT NULL,
    published_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by     UUID NOT NULL,
    updated_by     UUID NOT NULL,
    is_deleted     BOOLEAN NOT NULL DEFAULT false,
    deleted_at     TIMESTAMPTZ,
    version        INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_sla_outbox_events PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.sla_outbox_events IS 'Event outbox for sla-service reliable NATS JetStream publishing. Service-prefixed to avoid collisions with incident_outbox_events in same database.';
COMMENT ON COLUMN :schema.sla_outbox_events.aggregate_type IS 'Domain aggregate type (e.g. sla_timer, escalation_rule, sla_policy)';
COMMENT ON COLUMN :schema.sla_outbox_events.aggregate_id IS 'UUID of the domain aggregate that changed';
COMMENT ON COLUMN :schema.sla_outbox_events.event_type IS 'Full NATS event subject (e.g. tenant.{tid}.sla.timer.event.breached)';
COMMENT ON COLUMN :schema.sla_outbox_events.payload IS 'MsgPack payload serialized to JSONB for storage';
COMMENT ON COLUMN :schema.sla_outbox_events.published_at IS 'Set when published to NATS JetStream. NULL = pending.';
