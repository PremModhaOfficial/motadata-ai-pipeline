-- Migration: 000003_create_user_tables
-- Database: motadata_identity (tenant schema :schema)
-- Description: Users, sessions, and password reset tokens
-- Migration tracking: x-migrations-table=schema_migrations_identity
-- NOTE: All DDL uses :schema placeholder, replaced at runtime by migration runner

CREATE TABLE IF NOT EXISTS :schema.users (
    id                    UUID NOT NULL DEFAULT gen_random_uuid(),
    cognito_sub           TEXT
        CONSTRAINT chk_users_cognito_sub_len CHECK (char_length(cognito_sub) <= 255),
    email                 TEXT NOT NULL
        CONSTRAINT chk_users_email_len CHECK (char_length(email) <= 255),
    password_hash         TEXT NOT NULL
        CONSTRAINT chk_users_password_hash_len CHECK (char_length(password_hash) <= 512),
    first_name            TEXT NOT NULL
        CONSTRAINT chk_users_first_name_len CHECK (char_length(first_name) <= 100),
    last_name             TEXT NOT NULL
        CONSTRAINT chk_users_last_name_len CHECK (char_length(last_name) <= 100),
    phone                 TEXT
        CONSTRAINT chk_users_phone_len CHECK (char_length(phone) <= 50),
    avatar_url            TEXT
        CONSTRAINT chk_users_avatar_url_len CHECK (char_length(avatar_url) <= 1024),
    status                TEXT NOT NULL DEFAULT 'Active'
        CONSTRAINT chk_users_status CHECK (status IN ('Active', 'Deactivated')),
    primary_location_id   UUID,
    primary_department_id UUID,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by            UUID NOT NULL,
    updated_by            UUID NOT NULL,
    is_deleted            BOOLEAN NOT NULL DEFAULT false,
    deleted_at            TIMESTAMPTZ,
    version               INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_users PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints — DAL enforces referential integrity at runtime
);

COMMENT ON TABLE :schema.users IS 'Platform users for this tenant. Passwords hashed with argon2id.';
COMMENT ON COLUMN :schema.users.cognito_sub IS 'AWS Cognito sub claim (optional, for Cognito-linked users)';
COMMENT ON COLUMN :schema.users.password_hash IS 'argon2id hash: time=1, memory=64MB, threads=4, keyLen=32';
COMMENT ON COLUMN :schema.users.status IS 'Active | Deactivated — deactivated users cannot login';
COMMENT ON COLUMN :schema.users.primary_location_id IS 'References locations.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.users.primary_department_id IS 'References departments.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.users.version IS 'Optimistic locking version counter';

CREATE TABLE IF NOT EXISTS :schema.sessions (
    id         UUID NOT NULL DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL,
    token_hash TEXT NOT NULL
        CONSTRAINT chk_sessions_token_hash_len CHECK (char_length(token_hash) <= 512),
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    deleted_at TIMESTAMPTZ,
    version    INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_sessions PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.sessions IS 'Active user sessions. Token stored as SHA-256 hash. TTL enforced via expires_at.';
COMMENT ON COLUMN :schema.sessions.user_id IS 'References users.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.sessions.token_hash IS 'SHA-256 hash of the bearer token (base64url encoded 32-byte random)';
COMMENT ON COLUMN :schema.sessions.expires_at IS 'Session TTL: 24h, extended on each validation (sliding window)';

CREATE TABLE IF NOT EXISTS :schema.password_reset_tokens (
    id         UUID NOT NULL DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL,
    token_hash TEXT NOT NULL
        CONSTRAINT chk_prt_token_hash_len CHECK (char_length(token_hash) <= 512),
    used       BOOLEAN NOT NULL DEFAULT false,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    deleted_at TIMESTAMPTZ,
    version    INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_password_reset_tokens PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.password_reset_tokens IS 'Password reset tokens. Compared using crypto/subtle.ConstantTimeCompare.';
COMMENT ON COLUMN :schema.password_reset_tokens.user_id IS 'References users.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.password_reset_tokens.token_hash IS 'SHA-256 hash of the one-time reset token';
COMMENT ON COLUMN :schema.password_reset_tokens.used IS 'True once the token has been consumed. Cannot be reused.';
