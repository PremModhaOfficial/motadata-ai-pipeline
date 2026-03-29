-- Migration: 000008_seed_roles
-- Database: motadata_identity (tenant schema :schema)
-- Description: Seed default roles and permissions for all tenants
-- Migration tracking: x-migrations-table=schema_migrations_identity
-- NOTE: Uses INSERT ... ON CONFLICT DO NOTHING for idempotency
-- ASSUMPTION: System user UUID 00000000-0000-0000-0000-000000000001 is the seeder actor

-- System actor UUID used as created_by/updated_by for seeded data
-- This is a well-known sentinel UUID, not a real user
DO $$
DECLARE
    v_system_id UUID := '00000000-0000-0000-0000-000000000001'::UUID;
    v_admin_role_id UUID := '00000000-0000-0000-0001-000000000001'::UUID;
    v_agent_role_id UUID := '00000000-0000-0000-0001-000000000002'::UUID;
    v_enduser_role_id UUID := '00000000-0000-0000-0001-000000000003'::UUID;
BEGIN
    -- Seed roles: Admin, Agent, EndUser (is_seed=true, cannot be deleted or deactivated)
    INSERT INTO :schema.roles (id, name, description, is_seed, status, created_by, updated_by)
    VALUES
        (v_admin_role_id,   'Admin',   'Full platform access including configuration', true, 'Active', v_system_id, v_system_id),
        (v_agent_role_id,   'Agent',   'Can manage and resolve incidents',             true, 'Active', v_system_id, v_system_id),
        (v_enduser_role_id, 'EndUser', 'Can create and track their own incidents',     true, 'Active', v_system_id, v_system_id)
    ON CONFLICT (name) DO NOTHING;

    -- Admin permissions: global access to all entities
    INSERT INTO :schema.permissions (role_id, entity_type, action, scope_level, created_by, updated_by)
    VALUES
        (v_admin_role_id, 'user',     'create', 'global', v_system_id, v_system_id),
        (v_admin_role_id, 'user',     'read',   'global', v_system_id, v_system_id),
        (v_admin_role_id, 'user',     'update', 'global', v_system_id, v_system_id),
        (v_admin_role_id, 'user',     'delete', 'global', v_system_id, v_system_id),
        (v_admin_role_id, 'user',     'list',   'global', v_system_id, v_system_id),
        (v_admin_role_id, 'role',     'create', 'global', v_system_id, v_system_id),
        (v_admin_role_id, 'role',     'read',   'global', v_system_id, v_system_id),
        (v_admin_role_id, 'role',     'update', 'global', v_system_id, v_system_id),
        (v_admin_role_id, 'role',     'list',   'global', v_system_id, v_system_id),
        (v_admin_role_id, 'group',    'create', 'global', v_system_id, v_system_id),
        (v_admin_role_id, 'group',    'read',   'global', v_system_id, v_system_id),
        (v_admin_role_id, 'group',    'update', 'global', v_system_id, v_system_id),
        (v_admin_role_id, 'group',    'delete', 'global', v_system_id, v_system_id),
        (v_admin_role_id, 'group',    'list',   'global', v_system_id, v_system_id),
        (v_admin_role_id, 'incident', 'create', 'global', v_system_id, v_system_id),
        (v_admin_role_id, 'incident', 'read',   'global', v_system_id, v_system_id),
        (v_admin_role_id, 'incident', 'update', 'global', v_system_id, v_system_id),
        (v_admin_role_id, 'incident', 'delete', 'global', v_system_id, v_system_id),
        (v_admin_role_id, 'incident', 'list',   'global', v_system_id, v_system_id),
        (v_admin_role_id, 'account',  'read',   'global', v_system_id, v_system_id),
        (v_admin_role_id, 'account',  'update', 'global', v_system_id, v_system_id)
    ON CONFLICT DO NOTHING;

    -- Agent permissions: global incident access, read-only on users
    INSERT INTO :schema.permissions (role_id, entity_type, action, scope_level, created_by, updated_by)
    VALUES
        (v_agent_role_id, 'incident', 'create', 'global', v_system_id, v_system_id),
        (v_agent_role_id, 'incident', 'read',   'global', v_system_id, v_system_id),
        (v_agent_role_id, 'incident', 'update', 'global', v_system_id, v_system_id),
        (v_agent_role_id, 'incident', 'list',   'global', v_system_id, v_system_id),
        (v_agent_role_id, 'user',     'read',   'global', v_system_id, v_system_id),
        (v_agent_role_id, 'user',     'list',   'global', v_system_id, v_system_id)
    ON CONFLICT DO NOTHING;

    -- EndUser permissions: own incidents only
    INSERT INTO :schema.permissions (role_id, entity_type, action, scope_level, created_by, updated_by)
    VALUES
        (v_enduser_role_id, 'incident', 'create', 'own', v_system_id, v_system_id),
        (v_enduser_role_id, 'incident', 'read',   'own', v_system_id, v_system_id),
        (v_enduser_role_id, 'incident', 'list',   'own', v_system_id, v_system_id)
    ON CONFLICT DO NOTHING;

    -- Default account_settings row (one per tenant schema)
    INSERT INTO :schema.account_settings (account_name, timezone, date_format, created_by, updated_by)
    VALUES ('', 'UTC', 'YYYY-MM-DD', v_system_id, v_system_id)
    ON CONFLICT DO NOTHING;
END $$;
