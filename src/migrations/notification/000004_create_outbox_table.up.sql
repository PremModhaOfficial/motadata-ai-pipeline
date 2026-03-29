-- Migration: 000004_create_outbox_table
-- Database: motadata_notification (tenant schema :schema)
-- Description: Service-prefixed event outbox for notification-service reliable NATS publishing (LP-1)
-- Migration tracking: x-migrations-table=schema_migrations_notification

CREATE TABLE IF NOT EXISTS :schema.notif_outbox_events (
    id             UUID NOT NULL DEFAULT gen_random_uuid(),
    aggregate_type TEXT NOT NULL
        CONSTRAINT chk_notif_outbox_aggregate_type_len CHECK (char_length(aggregate_type) <= 100),
    aggregate_id   UUID NOT NULL,
    event_type     TEXT NOT NULL
        CONSTRAINT chk_notif_outbox_event_type_len CHECK (char_length(event_type) <= 200),
    payload        JSONB NOT NULL,
    published_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by     UUID NOT NULL,
    updated_by     UUID NOT NULL,
    is_deleted     BOOLEAN NOT NULL DEFAULT false,
    deleted_at     TIMESTAMPTZ,
    version        INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_notif_outbox_events PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.notif_outbox_events IS 'Event outbox for notification-service reliable NATS JetStream publishing. Prefixed notif_ per LP-1 service-prefix convention.';
COMMENT ON COLUMN :schema.notif_outbox_events.aggregate_type IS 'Domain aggregate type (e.g. email_delivery, smtp_config)';
COMMENT ON COLUMN :schema.notif_outbox_events.aggregate_id IS 'UUID of the domain aggregate that changed';
COMMENT ON COLUMN :schema.notif_outbox_events.event_type IS 'Full NATS event subject (e.g. tenant.{tid}.notification.email.event.sent)';
COMMENT ON COLUMN :schema.notif_outbox_events.payload IS 'MsgPack payload serialized to JSONB for storage';
COMMENT ON COLUMN :schema.notif_outbox_events.published_at IS 'Set when published to NATS JetStream. NULL = pending.';
