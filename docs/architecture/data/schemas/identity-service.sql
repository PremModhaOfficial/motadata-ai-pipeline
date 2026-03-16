-- =============================================================================
-- identity-service Database Schema
-- Service: identity-service (Bounded Contexts: Identity/Auth, User Mgmt, Group Mgmt)
-- Database: PostgreSQL 16 — per-tenant dedicated database
-- Multi-tenancy: database-per-tenant (NO tenant_id columns; isolation via dedicated DB)
-- Run: 858978e0-72d7-4160-8f9a-9494cf138bb9
-- Applied via: golang-migrate during tenant provisioning
-- =============================================================================
-- NOTE: gen_random_uuid() is built-in since PG 13. No uuid-ossp extension required.
-- =============================================================================

-- =============================================================================
-- Custom Types
-- =============================================================================

CREATE TYPE user_status AS ENUM ('active', 'deactivated');

CREATE TYPE credential_event_type AS ENUM (
    'login_success',
    'login_failed',
    'logout',
    'force_logout',
    'password_changed',
    'password_reset_requested',
    'password_reset_completed'
);

-- =============================================================================
-- updated_at trigger function
-- Shared by all tables that have an updated_at column.
-- =============================================================================

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- =============================================================================
-- Table: users
-- Aggregate Root for User entity.
-- INV-1: email UNIQUE per tenant database (dedicated DB enforces single-tenant scope).
-- INV-2: soft-delete only — status transitions active -> deactivated. Never DELETE.
-- INV-5: single primary location and department per user (nullable cross-service refs).
-- password_hash: argon2id (time=1, mem=64MB, threads=4, keyLen=32). Never plaintext.
-- location_id / department_id: logical FKs to org-structure-service (no DB enforcement).
-- =============================================================================

CREATE TABLE users (
    id              UUID        NOT NULL DEFAULT gen_random_uuid(),
    email           VARCHAR(255) NOT NULL,
    first_name      VARCHAR(100) NOT NULL,
    last_name       VARCHAR(100) NOT NULL,
    phone           VARCHAR(50),
    avatar_url      VARCHAR(500),
    password_hash   VARCHAR(255) NOT NULL,
    status          user_status  NOT NULL DEFAULT 'active',
    location_id     UUID,
    department_id   UUID,
    last_login_at   TIMESTAMPTZ,
    created_by      UUID,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_users PRIMARY KEY (id),
    CONSTRAINT uq_users_email UNIQUE (email),
    CONSTRAINT fk_users_created_by FOREIGN KEY (created_by)
        REFERENCES users (id) ON DELETE SET NULL
);

CREATE INDEX idx_users_email_lower   ON users (lower(email));
CREATE INDEX idx_users_status        ON users (status);
CREATE INDEX idx_users_location_id   ON users (location_id)   WHERE location_id IS NOT NULL;
CREATE INDEX idx_users_department_id ON users (department_id) WHERE department_id IS NOT NULL;
CREATE INDEX idx_users_last_login    ON users (last_login_at DESC NULLS LAST);
CREATE INDEX idx_users_created_at    ON users (created_at DESC);
-- Partial: active users for directory listing
CREATE INDEX idx_users_active        ON users (created_at DESC) WHERE status = 'active';
-- Generated tsvector column for full-text search (PG 12+)
ALTER TABLE users ADD COLUMN search_vector tsvector
    GENERATED ALWAYS AS (
        to_tsvector('english',
            coalesce(first_name, '') || ' ' ||
            coalesce(last_name,  '') || ' ' ||
            coalesce(email,      ''))
    ) STORED;
CREATE INDEX idx_users_fts ON users USING GIN (search_vector);

CREATE TRIGGER trg_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =============================================================================
-- Table: sessions
-- One user may hold many concurrent sessions (multi-device).
-- token_hash: SHA-256 of opaque session token. Never store raw token.
-- expires_at: sliding 30-min window; renewed on each validated request.
-- invalidated_at: NULL = active; set on logout / force-logout / expiry.
-- =============================================================================

CREATE TABLE sessions (
    id               UUID        NOT NULL DEFAULT gen_random_uuid(),
    user_id          UUID        NOT NULL,
    token_hash       VARCHAR(255) NOT NULL,
    ip_address       INET,
    user_agent       VARCHAR(500),
    last_activity_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    expires_at       TIMESTAMPTZ  NOT NULL,
    invalidated_at   TIMESTAMPTZ,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_sessions PRIMARY KEY (id),
    CONSTRAINT uq_sessions_token_hash UNIQUE (token_hash),
    CONSTRAINT fk_sessions_user FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE CASCADE
);

CREATE INDEX idx_sessions_user_id ON sessions (user_id);
-- Partial: active sessions only (hot path for token validation)
CREATE INDEX idx_sessions_active_token ON sessions (token_hash)
    WHERE invalidated_at IS NULL;
CREATE INDEX idx_sessions_active_user ON sessions (user_id)
    WHERE invalidated_at IS NULL;
CREATE INDEX idx_sessions_expires ON sessions (expires_at)
    WHERE invalidated_at IS NULL;

-- =============================================================================
-- Table: password_reset_tokens
-- Single-use (used_at set on consumption), 1-hour expiry.
-- token_hash: SHA-256 of the reset token. Never store raw token.
-- =============================================================================

CREATE TABLE password_reset_tokens (
    id          UUID        NOT NULL DEFAULT gen_random_uuid(),
    user_id     UUID        NOT NULL,
    token_hash  VARCHAR(255) NOT NULL,
    expires_at  TIMESTAMPTZ  NOT NULL,
    used_at     TIMESTAMPTZ,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_password_reset_tokens PRIMARY KEY (id),
    CONSTRAINT uq_prt_token_hash UNIQUE (token_hash),
    CONSTRAINT fk_prt_user FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE CASCADE
);

CREATE INDEX idx_prt_user_id ON password_reset_tokens (user_id);
CREATE INDEX idx_prt_expires ON password_reset_tokens (expires_at);
-- Partial: unused tokens only (fast validation lookup)
CREATE INDEX idx_prt_unused  ON password_reset_tokens (token_hash)
    WHERE used_at IS NULL;

-- =============================================================================
-- Table: groups
-- Flat groups (INV-4: no hierarchy). Name unique within tenant database.
-- =============================================================================

CREATE TABLE groups (
    id          UUID        NOT NULL DEFAULT gen_random_uuid(),
    name        VARCHAR(200) NOT NULL,
    description TEXT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_groups PRIMARY KEY (id),
    CONSTRAINT uq_groups_name UNIQUE (name)
);

CREATE INDEX idx_groups_name ON groups (name);

CREATE TRIGGER trg_groups_updated_at
    BEFORE UPDATE ON groups
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =============================================================================
-- Table: user_role_assignments
-- Direct role assignment to a user (M:N).
-- role_id: logical FK to access-control-service.roles (cross-service, no DB enforcement).
-- assigned_by: nullable to support system-assigned roles during provisioning.
-- =============================================================================

CREATE TABLE user_role_assignments (
    id          UUID        NOT NULL DEFAULT gen_random_uuid(),
    user_id     UUID        NOT NULL,
    role_id     UUID        NOT NULL,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    assigned_by UUID,

    CONSTRAINT pk_user_role_assignments PRIMARY KEY (id),
    CONSTRAINT uq_ura_user_role UNIQUE (user_id, role_id),
    CONSTRAINT fk_ura_user FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_ura_assigned_by FOREIGN KEY (assigned_by)
        REFERENCES users (id) ON DELETE SET NULL
);

CREATE INDEX idx_ura_user_id ON user_role_assignments (user_id);
CREATE INDEX idx_ura_role_id ON user_role_assignments (role_id);

-- =============================================================================
-- Table: user_group_memberships
-- User belongs to 0 or more flat groups.
-- =============================================================================

CREATE TABLE user_group_memberships (
    id          UUID        NOT NULL DEFAULT gen_random_uuid(),
    user_id     UUID        NOT NULL,
    group_id    UUID        NOT NULL,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    assigned_by UUID,

    CONSTRAINT pk_user_group_memberships PRIMARY KEY (id),
    CONSTRAINT uq_ugm_user_group UNIQUE (user_id, group_id),
    CONSTRAINT fk_ugm_user FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_ugm_group FOREIGN KEY (group_id)
        REFERENCES groups (id) ON DELETE CASCADE,
    CONSTRAINT fk_ugm_assigned_by FOREIGN KEY (assigned_by)
        REFERENCES users (id) ON DELETE SET NULL
);

CREATE INDEX idx_ugm_user_id  ON user_group_memberships (user_id);
CREATE INDEX idx_ugm_group_id ON user_group_memberships (group_id);

-- =============================================================================
-- Table: group_role_assignments
-- Roles assigned to a group; members inherit these roles additively (INV-3).
-- role_id: logical FK to access-control-service.roles.
-- =============================================================================

CREATE TABLE group_role_assignments (
    id          UUID        NOT NULL DEFAULT gen_random_uuid(),
    group_id    UUID        NOT NULL,
    role_id     UUID        NOT NULL,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    assigned_by UUID,

    CONSTRAINT pk_group_role_assignments PRIMARY KEY (id),
    CONSTRAINT uq_gra_group_role UNIQUE (group_id, role_id),
    CONSTRAINT fk_gra_group FOREIGN KEY (group_id)
        REFERENCES groups (id) ON DELETE CASCADE,
    CONSTRAINT fk_gra_assigned_by FOREIGN KEY (assigned_by)
        REFERENCES users (id) ON DELETE SET NULL
);

CREATE INDEX idx_gra_group_id ON group_role_assignments (group_id);
CREATE INDEX idx_gra_role_id  ON group_role_assignments (role_id);

-- =============================================================================
-- Table: credential_audit_log
-- Append-only audit trail for authentication events. SOC2 compliance.
-- No FK to users: audit records survive user status changes.
-- =============================================================================

CREATE TABLE credential_audit_log (
    id          UUID                  NOT NULL DEFAULT gen_random_uuid(),
    user_id     UUID                  NOT NULL,
    event_type  credential_event_type NOT NULL,
    ip_address  INET,
    user_agent  VARCHAR(500),
    metadata    JSONB,
    created_at  TIMESTAMPTZ           NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_credential_audit_log PRIMARY KEY (id)
);

CREATE INDEX idx_cal_user_event ON credential_audit_log (user_id, created_at DESC);
CREATE INDEX idx_cal_event_type ON credential_audit_log (event_type, created_at DESC);
CREATE INDEX idx_cal_created_at ON credential_audit_log (created_at DESC);

-- =============================================================================
-- Table: outbox_events
-- Transactional outbox for reliable NATS JetStream event publishing.
-- Application: INSERT into this table in the SAME transaction as the domain change.
-- Outbox poller: SELECT WHERE published_at IS NULL, publish to NATS, set published_at.
-- Retention: purge rows WHERE published_at < NOW() - INTERVAL '7 days'.
-- Events published: identity.user.created/updated/deactivated,
--   identity.user.password-reset.requested, identity.session.force-logout,
--   identity.group.*, identity.user.role.assigned/removed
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

-- Partial index: unpublished events — the poller's hot path
CREATE INDEX idx_outbox_unpublished ON outbox_events (created_at ASC)
    WHERE published_at IS NULL;
CREATE INDEX idx_outbox_aggregate ON outbox_events (aggregate_id);
