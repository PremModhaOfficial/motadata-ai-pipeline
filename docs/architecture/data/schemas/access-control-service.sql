-- =============================================================================
-- access-control-service Database Schema
-- Service: access-control-service (Bounded Context: Access Control)
-- Database: PostgreSQL 16 — per-tenant dedicated database
-- Multi-tenancy: database-per-tenant (NO tenant_id columns)
-- Run: 858978e0-72d7-4160-8f9a-9494cf138bb9
-- Applied via: golang-migrate during tenant provisioning
-- =============================================================================

-- =============================================================================
-- Custom Types
-- =============================================================================

CREATE TYPE role_status      AS ENUM ('active', 'deactivated');
CREATE TYPE permission_scope AS ENUM ('me', 'my_group', 'my_department', 'all');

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
-- Table: roles
-- Aggregate Root for Role entity.
-- INV-4: Roles are flat; no role hierarchy.
-- INV-8: is_seed = TRUE roles (Admin, Agent, End-User) cannot be deleted,
--        only deactivated. Enforced at application layer.
-- name: UNIQUE within this tenant database.
-- =============================================================================

CREATE TABLE roles (
    id          UUID        NOT NULL DEFAULT gen_random_uuid(),
    name        VARCHAR(200) NOT NULL,
    description TEXT,
    is_seed     BOOLEAN      NOT NULL DEFAULT FALSE,
    status      role_status  NOT NULL DEFAULT 'active',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_roles PRIMARY KEY (id),
    CONSTRAINT uq_roles_name UNIQUE (name)
);

CREATE INDEX idx_roles_status  ON roles (status);
CREATE INDEX idx_roles_is_seed ON roles (is_seed) WHERE is_seed = TRUE;
-- Active roles for listing
CREATE INDEX idx_roles_active  ON roles (name) WHERE status = 'active';

CREATE TRIGGER trg_roles_updated_at
    BEFORE UPDATE ON roles
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =============================================================================
-- Table: entity_action_catalog
-- Static catalog of valid (module, entity, action) triplets.
-- Seeded during tenant provisioning; not modified at runtime.
-- entity + action UNIQUE: each entity-action pair belongs to exactly one module.
-- =============================================================================

CREATE TABLE entity_action_catalog (
    id          UUID        NOT NULL DEFAULT gen_random_uuid(),
    module      VARCHAR(100) NOT NULL,
    entity      VARCHAR(100) NOT NULL,
    action      VARCHAR(100) NOT NULL,
    description VARCHAR(500),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_entity_action_catalog PRIMARY KEY (id),
    CONSTRAINT uq_eac_entity_action UNIQUE (entity, action)
);

CREATE INDEX idx_eac_module ON entity_action_catalog (module);
CREATE INDEX idx_eac_entity ON entity_action_catalog (entity);

-- =============================================================================
-- Table: permissions
-- Each permission is a (role_id, entity, action, scope) tuple.
-- INV-3: Additive only — no deny rules. Permission union at resolution time.
-- INV-6: scope levels are fixed platform constants.
-- UNIQUE(role_id, entity, action): one scope per entity-action per role.
--   Broadest scope wins when resolving across multiple roles (app layer logic).
-- entity + action values should exist in entity_action_catalog
--   (enforced at application layer; not a DB FK to keep migrations independent).
-- =============================================================================

CREATE TABLE permissions (
    id          UUID             NOT NULL DEFAULT gen_random_uuid(),
    role_id     UUID             NOT NULL,
    entity      VARCHAR(100)     NOT NULL,
    action      VARCHAR(100)     NOT NULL,
    scope       permission_scope NOT NULL,
    created_at  TIMESTAMPTZ      NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_permissions PRIMARY KEY (id),
    CONSTRAINT uq_permissions_role_entity_action UNIQUE (role_id, entity, action),
    CONSTRAINT fk_permissions_role FOREIGN KEY (role_id)
        REFERENCES roles (id) ON DELETE CASCADE
);

CREATE INDEX idx_permissions_role_id      ON permissions (role_id);
CREATE INDEX idx_permissions_entity       ON permissions (entity);
CREATE INDEX idx_permissions_entity_action ON permissions (entity, action);

-- =============================================================================
-- Table: outbox_events
-- Transactional outbox for NATS JetStream event publishing.
-- Events: access.role.created, access.role.updated, access.role.deactivated,
--         access.permission.changed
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
-- Inserted during tenant provisioning (on tenant.provisioned event).
-- Fixed UUIDs for seed roles to enable cross-service logical references
-- and idempotent re-seeding.
-- =============================================================================

-- Seed roles (INV-8: protected from deletion)
INSERT INTO roles (id, name, description, is_seed, status) VALUES
    ('00000000-0000-0000-0001-000000000001', 'Admin',    'Platform administrator — full access',  TRUE, 'active'),
    ('00000000-0000-0000-0001-000000000002', 'Agent',    'ITSM staff member — operational access', TRUE, 'active'),
    ('00000000-0000-0000-0001-000000000003', 'End-User', 'Self-service requester — limited access', TRUE, 'active');

-- Entity-action catalog: Foundation module
INSERT INTO entity_action_catalog (module, entity, action, description) VALUES
    ('foundation', 'user',              'create',     'Create new users'),
    ('foundation', 'user',              'view',       'View user profiles'),
    ('foundation', 'user',              'edit',       'Edit user profiles'),
    ('foundation', 'user',              'deactivate', 'Deactivate users (soft-delete)'),
    ('foundation', 'role',              'create',     'Create custom roles'),
    ('foundation', 'role',              'view',       'View roles and permissions'),
    ('foundation', 'role',              'edit',       'Edit role details and permissions'),
    ('foundation', 'role',              'deactivate', 'Deactivate roles'),
    ('foundation', 'group',             'create',     'Create groups'),
    ('foundation', 'group',             'view',       'View groups and members'),
    ('foundation', 'group',             'edit',       'Edit group details and membership'),
    ('foundation', 'group',             'delete',     'Delete groups'),
    ('foundation', 'location',          'create',     'Create locations'),
    ('foundation', 'location',          'view',       'View location hierarchy'),
    ('foundation', 'location',          'edit',       'Edit location details'),
    ('foundation', 'location',          'delete',     'Delete locations'),
    ('foundation', 'department',        'create',     'Create departments'),
    ('foundation', 'department',        'view',       'View department hierarchy'),
    ('foundation', 'department',        'edit',       'Edit department details'),
    ('foundation', 'department',        'delete',     'Delete departments'),
    ('foundation', 'smtp_configuration','view',       'View SMTP configuration'),
    ('foundation', 'smtp_configuration','edit',       'Configure SMTP settings'),
    ('foundation', 'email_template',    'create',     'Create email templates'),
    ('foundation', 'email_template',    'view',       'View email templates'),
    ('foundation', 'email_template',    'edit',       'Edit email templates'),
    ('foundation', 'email_template',    'delete',     'Delete email templates'),
    ('foundation', 'account_settings',  'view',       'View account settings'),
    ('foundation', 'account_settings',  'edit',       'Edit account settings and branding');

-- Entity-action catalog: Incident module (pre-registered for downstream use)
INSERT INTO entity_action_catalog (module, entity, action, description) VALUES
    ('incident', 'incident', 'create', 'Create incidents'),
    ('incident', 'incident', 'view',   'View incidents'),
    ('incident', 'incident', 'edit',   'Edit incident details'),
    ('incident', 'incident', 'delete', 'Delete incidents'),
    ('incident', 'incident', 'assign', 'Assign incidents to agents/groups');

-- Entity-action catalog: Asset module (pre-registered for downstream use)
INSERT INTO entity_action_catalog (module, entity, action, description) VALUES
    ('asset', 'asset', 'create', 'Create assets'),
    ('asset', 'asset', 'view',   'View assets'),
    ('asset', 'asset', 'edit',   'Edit asset details'),
    ('asset', 'asset', 'delete', 'Delete assets');

-- Default Admin permissions: all foundation entities, scope=all
INSERT INTO permissions (role_id, entity, action, scope)
SELECT
    '00000000-0000-0000-0001-000000000001',
    entity,
    action,
    'all'::permission_scope
FROM entity_action_catalog
WHERE module = 'foundation';

-- Default Agent permissions: view users/groups/locations/departments (scope=all)
INSERT INTO permissions (role_id, entity, action, scope) VALUES
    ('00000000-0000-0000-0001-000000000002', 'user',       'view', 'all'),
    ('00000000-0000-0000-0001-000000000002', 'group',      'view', 'all'),
    ('00000000-0000-0000-0001-000000000002', 'location',   'view', 'all'),
    ('00000000-0000-0000-0001-000000000002', 'department',  'view', 'all');

-- Default End-User permissions: view own profile only (scope=me)
INSERT INTO permissions (role_id, entity, action, scope) VALUES
    ('00000000-0000-0000-0001-000000000003', 'user', 'view', 'me');
