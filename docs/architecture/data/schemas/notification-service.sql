-- =============================================================================
-- notification-service Database Schema
-- Service: notification-service (Bounded Context: Notification)
-- Database: PostgreSQL 16 — per-tenant dedicated database
-- Multi-tenancy: database-per-tenant (NO tenant_id columns)
-- Run: 858978e0-72d7-4160-8f9a-9494cf138bb9
-- Applied via: golang-migrate during tenant provisioning
-- =============================================================================

-- =============================================================================
-- Custom Types
-- =============================================================================

CREATE TYPE template_category AS ENUM ('account', 'incident', 'asset');
CREATE TYPE delivery_status   AS ENUM ('queued', 'sent', 'failed');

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
-- Table: smtp_configurations
-- Singleton per tenant database (enforced at application layer: max 1 row).
-- password_encrypted: AES-256-GCM encrypted bytes. Encryption key from AWS KMS
--   or app secret manager. NEVER exposed in API responses or logs.
-- tls_enabled: enables STARTTLS / TLS on connect.
-- verified_at: timestamp of last successful test email delivery.
-- =============================================================================

CREATE TABLE smtp_configurations (
    id                  UUID        NOT NULL DEFAULT gen_random_uuid(),
    host                VARCHAR(255) NOT NULL,
    port                INT         NOT NULL,
    username            VARCHAR(255) NOT NULL,
    password_encrypted  BYTEA       NOT NULL,
    sender_address      VARCHAR(255) NOT NULL,
    sender_name         VARCHAR(200),
    tls_enabled         BOOLEAN     NOT NULL DEFAULT TRUE,
    verified_at         TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_smtp_configurations PRIMARY KEY (id),
    CONSTRAINT chk_smtp_port CHECK (port > 0 AND port <= 65535)
);

-- Singleton: always fetched by full scan (1 row). No secondary indexes needed.

CREATE TRIGGER trg_smtp_updated_at
    BEFORE UPDATE ON smtp_configurations
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =============================================================================
-- Table: email_templates
-- Aggregate Root for EmailTemplate entity.
-- event_type UNIQUE: one template resolves per NATS event type.
-- INV-7: body uses {{entity.field}} merge-field syntax only.
-- INV-9: Foundation owns rendering and delivery. Downstream modules do not
--   send emails — they produce events; Foundation resolves template and sends.
-- is_enabled = FALSE: email is suppressed without error (no send, no failure log).
-- Seed templates are inserted during tenant provisioning.
-- =============================================================================

CREATE TABLE email_templates (
    id          UUID              NOT NULL DEFAULT gen_random_uuid(),
    name        VARCHAR(200)      NOT NULL,
    event_type  VARCHAR(200)      NOT NULL,
    category    template_category NOT NULL,
    subject     VARCHAR(500)      NOT NULL,
    body        TEXT              NOT NULL,
    is_enabled  BOOLEAN           NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ       NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ       NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_email_templates PRIMARY KEY (id),
    CONSTRAINT uq_email_templates_event_type UNIQUE (event_type)
);

-- Primary access pattern: resolve template by event_type (hot path per notification)
CREATE INDEX idx_templates_event_type ON email_templates (event_type);
CREATE INDEX idx_templates_category   ON email_templates (category);
-- Partial: enabled templates only (fast check before rendering)
CREATE INDEX idx_templates_enabled    ON email_templates (event_type)
    WHERE is_enabled = TRUE;

CREATE TRIGGER trg_templates_updated_at
    BEFORE UPDATE ON email_templates
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =============================================================================
-- Table: delivery_records
-- Append-only delivery audit log. Records every send attempt.
-- status=queued: pending send; failed: terminal failure; sent: successful delivery.
-- subject_rendered: denormalized rendered subject line for audit after template edit.
-- retry_count: incremented on transient SMTP failures before terminal status.
-- sent_at: set when status transitions to 'sent'.
-- Retention: purge rows older than 1 year (data-lifecycle.md).
-- =============================================================================

CREATE TABLE delivery_records (
    id               UUID            NOT NULL DEFAULT gen_random_uuid(),
    template_id      UUID            NOT NULL,
    recipient_email  VARCHAR(255)    NOT NULL,
    event_type       VARCHAR(200)    NOT NULL,
    subject_rendered VARCHAR(500)    NOT NULL,
    status           delivery_status NOT NULL DEFAULT 'queued',
    error_message    TEXT,
    sent_at          TIMESTAMPTZ,
    retry_count      INT             NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ     NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_delivery_records PRIMARY KEY (id),
    CONSTRAINT fk_delivery_template FOREIGN KEY (template_id)
        REFERENCES email_templates (id) ON DELETE RESTRICT,
    CONSTRAINT chk_delivery_retry_count CHECK (retry_count >= 0)
);

-- Monitoring: recent deliveries per template (admin delivery dashboard)
CREATE INDEX idx_delivery_template_id ON delivery_records (template_id);
-- Status dashboard: list failed/queued records
CREATE INDEX idx_delivery_status      ON delivery_records (status);
-- Time-based retention purge query
CREATE INDEX idx_delivery_created_at  ON delivery_records (created_at DESC);
-- Retry poller: queued records ordered by creation time
CREATE INDEX idx_delivery_queued      ON delivery_records (created_at ASC)
    WHERE status = 'queued';

-- =============================================================================
-- Table: outbox_events
-- Transactional outbox for NATS JetStream event publishing.
-- Events: notification.email.sent, notification.email.failed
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

-- =============================================================================
-- SEED DATA
-- Default email templates seeded during tenant provisioning.
-- Placeholders use {{entity.field}} syntax (INV-7).
-- event_type values map to NATS subjects published by identity-service.
-- =============================================================================

INSERT INTO email_templates (name, event_type, category, subject, body, is_enabled) VALUES
(
    'Welcome Email',
    'identity.user.created',
    'account',
    'Welcome to {{account.name}}',
    E'Hello {{user.first_name}},\n\nYour account on {{account.name}} has been created.\n\nPlease set your password to get started:\n{{reset.link}}\n\nThis link expires in 1 hour.\n\nRegards,\n{{account.name}} Team',
    TRUE
),
(
    'Password Reset',
    'identity.user.password-reset.requested',
    'account',
    'Reset your {{account.name}} password',
    E'Hello {{user.first_name}},\n\nA password reset was requested for your account.\n\nClick the link below to reset your password (expires in 1 hour):\n{{reset.link}}\n\nIf you did not request this, you can safely ignore this email.\n\nRegards,\n{{account.name}} Team',
    TRUE
);
