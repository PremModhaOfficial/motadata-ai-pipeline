-- Migration: 000004_create_role_tables
-- Database: motadata_identity (tenant schema :schema)
-- Description: Roles, permissions, user-role assignments, groups, group roles, group memberships
-- Migration tracking: x-migrations-table=schema_migrations_identity

CREATE TABLE IF NOT EXISTS :schema.roles (
    id          UUID NOT NULL DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL
        CONSTRAINT chk_roles_name_len CHECK (char_length(name) <= 100),
    description TEXT
        CONSTRAINT chk_roles_description_len CHECK (char_length(description) <= 500),
    is_seed     BOOLEAN NOT NULL DEFAULT false,
    status      TEXT NOT NULL DEFAULT 'Active'
        CONSTRAINT chk_roles_status CHECK (status IN ('Active', 'Deactivated')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by  UUID NOT NULL,
    updated_by  UUID NOT NULL,
    is_deleted  BOOLEAN NOT NULL DEFAULT false,
    deleted_at  TIMESTAMPTZ,
    version     INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_roles PRIMARY KEY (id),
    CONSTRAINT uq_roles_name UNIQUE (name)
);

COMMENT ON TABLE :schema.roles IS 'RBAC roles for this tenant. Seed roles (Admin, Agent, EndUser) cannot be deleted.';
COMMENT ON COLUMN :schema.roles.is_seed IS 'True for system-seeded roles that cannot be deleted or deactivated';
COMMENT ON COLUMN :schema.roles.status IS 'Active | Deactivated. Deactivated roles still exist on user assignments.';
COMMENT ON COLUMN :schema.roles.version IS 'Optimistic locking version counter';

CREATE TABLE IF NOT EXISTS :schema.permissions (
    id          UUID NOT NULL DEFAULT gen_random_uuid(),
    role_id     UUID NOT NULL,
    entity_type TEXT NOT NULL
        CONSTRAINT chk_permissions_entity_type_len CHECK (char_length(entity_type) <= 100),
    action      TEXT NOT NULL
        CONSTRAINT chk_permissions_action CHECK (action IN ('create', 'read', 'update', 'delete', 'list')),
    scope_level TEXT NOT NULL
        CONSTRAINT chk_permissions_scope_level CHECK (scope_level IN ('global', 'own', 'group')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by  UUID NOT NULL,
    updated_by  UUID NOT NULL,
    is_deleted  BOOLEAN NOT NULL DEFAULT false,
    deleted_at  TIMESTAMPTZ,
    version     INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_permissions PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.permissions IS 'Permission grants per role. Resolved at runtime by aggregating direct + group role permissions.';
COMMENT ON COLUMN :schema.permissions.role_id IS 'References roles.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.permissions.entity_type IS 'Domain entity type this permission applies to (e.g. user, incident, role)';
COMMENT ON COLUMN :schema.permissions.action IS 'create | read | update | delete | list';
COMMENT ON COLUMN :schema.permissions.scope_level IS 'global (all records) | own (created by user) | group (user group)';

CREATE TABLE IF NOT EXISTS :schema.user_role_assignments (
    id         UUID NOT NULL DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL,
    role_id    UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    deleted_at TIMESTAMPTZ,
    version    INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_user_role_assignments PRIMARY KEY (id),
    CONSTRAINT uq_user_role_assignments UNIQUE (user_id, role_id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.user_role_assignments IS 'Direct role assignments to users. Deactivating a role does not remove assignments.';
COMMENT ON COLUMN :schema.user_role_assignments.user_id IS 'References users.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.user_role_assignments.role_id IS 'References roles.id — DAL enforces referential integrity';

CREATE TABLE IF NOT EXISTS :schema.groups (
    id          UUID NOT NULL DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL
        CONSTRAINT chk_groups_name_len CHECK (char_length(name) <= 100),
    description TEXT
        CONSTRAINT chk_groups_description_len CHECK (char_length(description) <= 500),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by  UUID NOT NULL,
    updated_by  UUID NOT NULL,
    is_deleted  BOOLEAN NOT NULL DEFAULT false,
    deleted_at  TIMESTAMPTZ,
    version     INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_groups PRIMARY KEY (id),
    CONSTRAINT uq_groups_name UNIQUE (name)
);

COMMENT ON TABLE :schema.groups IS 'User groups for grouping users and assigning group-level roles';
COMMENT ON COLUMN :schema.groups.version IS 'Optimistic locking version counter';

CREATE TABLE IF NOT EXISTS :schema.group_roles (
    id         UUID NOT NULL DEFAULT gen_random_uuid(),
    group_id   UUID NOT NULL,
    role_id    UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    deleted_at TIMESTAMPTZ,
    version    INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_group_roles PRIMARY KEY (id),
    CONSTRAINT uq_group_roles UNIQUE (group_id, role_id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.group_roles IS 'Role assignments to groups. Users inherit these roles via group membership.';
COMMENT ON COLUMN :schema.group_roles.group_id IS 'References groups.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.group_roles.role_id IS 'References roles.id — DAL enforces referential integrity';

CREATE TABLE IF NOT EXISTS :schema.group_memberships (
    id         UUID NOT NULL DEFAULT gen_random_uuid(),
    group_id   UUID NOT NULL,
    user_id    UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    deleted_at TIMESTAMPTZ,
    version    INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_group_memberships PRIMARY KEY (id),
    CONSTRAINT uq_group_memberships UNIQUE (group_id, user_id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.group_memberships IS 'User membership in groups. Used for group-scoped permission resolution.';
COMMENT ON COLUMN :schema.group_memberships.group_id IS 'References groups.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.group_memberships.user_id IS 'References users.id — DAL enforces referential integrity';
