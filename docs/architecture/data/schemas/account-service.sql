-- =============================================================================
-- account-service Database Schema
-- Service: account-service (Bounded Context: Account & Branding)
-- Database: PostgreSQL 16 — per-tenant dedicated database
-- Multi-tenancy: database-per-tenant (NO tenant_id columns)
-- Run: 858978e0-72d7-4160-8f9a-9494cf138bb9
-- Applied via: golang-migrate during tenant provisioning
-- NOTE: portal_configurations is REMOVED — C8 (Support Portal) is descoped.
-- =============================================================================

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
-- Table: account_settings
-- Singleton per tenant database (enforced at application layer: max 1 row).
-- Provides account identity, branding defaults, and locale preferences.
-- Consumed by: email template rendering, API Gateway branding endpoint, frontend SPA.
-- logo_url: URL pointing to NATS Object Store blob (bucket: os.account-logos).
-- primary_color: hex color in #RRGGBB format.
-- timezone: IANA timezone identifier (e.g., "UTC", "America/New_York").
-- date_format: e.g., "YYYY-MM-DD", "DD/MM/YYYY", "MM/DD/YYYY".
-- Caching: application-layer NATS KV cache kv.branding.{tenant_id} (10-min TTL).
--   Cache invalidated by account.branding.updated event (published via outbox).
-- =============================================================================

CREATE TABLE account_settings (
    id            UUID        NOT NULL DEFAULT gen_random_uuid(),
    account_name  VARCHAR(200) NOT NULL DEFAULT 'Platform',
    logo_url      VARCHAR(500),
    primary_color VARCHAR(7)  NOT NULL DEFAULT '#6B7280',
    timezone      VARCHAR(50) NOT NULL DEFAULT 'UTC',
    date_format   VARCHAR(20) NOT NULL DEFAULT 'YYYY-MM-DD',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_account_settings PRIMARY KEY (id),
    CONSTRAINT chk_account_primary_color
        CHECK (primary_color ~ '^#[0-9A-Fa-f]{6}$')
);

-- Singleton: always fetched by full scan (1 row). No secondary indexes needed.

CREATE TRIGGER trg_account_settings_updated_at
    BEFORE UPDATE ON account_settings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =============================================================================
-- Table: outbox_events
-- Transactional outbox for NATS JetStream event publishing.
-- Events: account.branding.updated, account.locale.updated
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
-- Default account settings seeded during tenant provisioning.
-- =============================================================================

INSERT INTO account_settings (account_name, logo_url, primary_color, timezone, date_format)
VALUES ('My Platform', NULL, '#6B7280', 'UTC', 'YYYY-MM-DD');
