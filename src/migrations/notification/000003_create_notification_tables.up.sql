-- Migration: 000003_create_notification_tables
-- Database: motadata_notification (tenant schema :schema)
-- Description: SMTP configurations, email templates, email deliveries
-- Migration tracking: x-migrations-table=schema_migrations_notification

CREATE TABLE IF NOT EXISTS :schema.smtp_configurations (
    id                 UUID NOT NULL DEFAULT gen_random_uuid(),
    host               TEXT NOT NULL
        CONSTRAINT chk_smtp_host_len CHECK (char_length(host) <= 255),
    port               INTEGER NOT NULL
        CONSTRAINT chk_smtp_port CHECK (port > 0 AND port <= 65535),
    username           TEXT NOT NULL
        CONSTRAINT chk_smtp_username_len CHECK (char_length(username) <= 255),
    password_encrypted TEXT NOT NULL
        CONSTRAINT chk_smtp_password_encrypted_len CHECK (char_length(password_encrypted) <= 1024),
    sender_address     TEXT NOT NULL
        CONSTRAINT chk_smtp_sender_address_len CHECK (char_length(sender_address) <= 255),
    use_tls            BOOLEAN NOT NULL DEFAULT true,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by         UUID NOT NULL,
    updated_by         UUID NOT NULL,
    is_deleted         BOOLEAN NOT NULL DEFAULT false,
    deleted_at         TIMESTAMPTZ,
    version            INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_smtp_configurations PRIMARY KEY (id)
);

COMMENT ON TABLE :schema.smtp_configurations IS 'SMTP server configuration per tenant. Password stored encrypted (AES-256-GCM at app layer).';
COMMENT ON COLUMN :schema.smtp_configurations.password_encrypted IS 'AES-256-GCM encrypted SMTP password. Never stored in plaintext.';
COMMENT ON COLUMN :schema.smtp_configurations.sender_address IS 'From address for outbound emails';
COMMENT ON COLUMN :schema.smtp_configurations.version IS 'Optimistic locking version counter';

CREATE TABLE IF NOT EXISTS :schema.email_templates (
    id               UUID NOT NULL DEFAULT gen_random_uuid(),
    name             TEXT NOT NULL
        CONSTRAINT chk_email_templates_name_len CHECK (char_length(name) <= 200),
    category         TEXT NOT NULL
        CONSTRAINT chk_email_templates_category CHECK (category IN ('password_reset', 'watcher', 'escalation', 'status_change')),
    event_type       TEXT NOT NULL
        CONSTRAINT chk_email_templates_event_type_len CHECK (char_length(event_type) <= 200),
    subject_template TEXT NOT NULL
        CONSTRAINT chk_email_templates_subject_template_len CHECK (char_length(subject_template) <= 1000),
    body_template    TEXT NOT NULL
        CONSTRAINT chk_email_templates_body_template_len CHECK (char_length(body_template) <= 100000),
    status           TEXT NOT NULL DEFAULT 'Active'
        CONSTRAINT chk_email_templates_status CHECK (status IN ('Active', 'Inactive')),
    is_seed          BOOLEAN NOT NULL DEFAULT false,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by       UUID NOT NULL,
    updated_by       UUID NOT NULL,
    is_deleted       BOOLEAN NOT NULL DEFAULT false,
    deleted_at       TIMESTAMPTZ,
    version          INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_email_templates PRIMARY KEY (id)
);

COMMENT ON TABLE :schema.email_templates IS 'Email template definitions using Go text/template syntax. is_seed templates are system-provided defaults.';
COMMENT ON COLUMN :schema.email_templates.category IS 'password_reset | watcher | escalation | status_change';
COMMENT ON COLUMN :schema.email_templates.event_type IS 'NATS event type that triggers this template';
COMMENT ON COLUMN :schema.email_templates.body_template IS 'Go text/template string with {{.FieldName}} variable interpolation';
COMMENT ON COLUMN :schema.email_templates.is_seed IS 'True for system-provided default templates';
COMMENT ON COLUMN :schema.email_templates.version IS 'Optimistic locking version counter';

CREATE TABLE IF NOT EXISTS :schema.email_deliveries (
    id                UUID NOT NULL DEFAULT gen_random_uuid(),
    template_id       UUID,
    recipient_address TEXT NOT NULL
        CONSTRAINT chk_email_deliveries_recipient_len CHECK (char_length(recipient_address) <= 255),
    subject           TEXT NOT NULL
        CONSTRAINT chk_email_deliveries_subject_len CHECK (char_length(subject) <= 1000),
    status            TEXT NOT NULL DEFAULT 'pending'
        CONSTRAINT chk_email_deliveries_status CHECK (status IN ('pending', 'sent', 'failed')),
    sent_at           TIMESTAMPTZ,
    error_message     TEXT
        CONSTRAINT chk_email_deliveries_error_message_len CHECK (char_length(error_message) <= 5000),
    retry_count       INTEGER NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by        UUID NOT NULL,
    updated_by        UUID NOT NULL,
    is_deleted        BOOLEAN NOT NULL DEFAULT false,
    deleted_at        TIMESTAMPTZ,
    version           INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_email_deliveries PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.email_deliveries IS 'Email delivery log. JetStream MaxDeliver=5 for retry. Permanent failures marked failed with error_message.';
COMMENT ON COLUMN :schema.email_deliveries.template_id IS 'References email_templates.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.email_deliveries.status IS 'pending | sent | failed';
COMMENT ON COLUMN :schema.email_deliveries.retry_count IS 'Number of delivery attempts. Incremented on each retry up to MaxDeliver=5.';
COMMENT ON COLUMN :schema.email_deliveries.version IS 'Optimistic locking version counter';
