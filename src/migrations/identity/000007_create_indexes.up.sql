-- Migration: 000007_create_indexes
-- Database: motadata_identity (tenant schema :schema)
-- Description: All B-tree and GIN indexes for identity tables
-- Migration tracking: x-migrations-table=schema_migrations_identity
-- NOTE: All indexes use CONCURRENTLY — must run OUTSIDE transaction block

-- users indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_users_email
    ON :schema.users (email) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_users_status
    ON :schema.users (status) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_users_primary_location_id
    ON :schema.users (primary_location_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_users_primary_department_id
    ON :schema.users (primary_department_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_users_created_at
    ON :schema.users (created_at DESC) WHERE is_deleted = false;

-- sessions indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sessions_user_id
    ON :schema.sessions (user_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sessions_token_hash
    ON :schema.sessions (token_hash) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sessions_expires_at
    ON :schema.sessions (expires_at) WHERE is_deleted = false;

-- password_reset_tokens indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_prt_user_id
    ON :schema.password_reset_tokens (user_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_prt_token_hash
    ON :schema.password_reset_tokens (token_hash) WHERE is_deleted = false AND used = false;

-- roles indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_roles_status
    ON :schema.roles (status) WHERE is_deleted = false;

-- permissions indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_permissions_role_id
    ON :schema.permissions (role_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_permissions_entity_type_action
    ON :schema.permissions (entity_type, action) WHERE is_deleted = false;

-- user_role_assignments indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_user_role_assignments_user_id
    ON :schema.user_role_assignments (user_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_user_role_assignments_role_id
    ON :schema.user_role_assignments (role_id) WHERE is_deleted = false;

-- group_roles indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_group_roles_group_id
    ON :schema.group_roles (group_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_group_roles_role_id
    ON :schema.group_roles (role_id) WHERE is_deleted = false;

-- group_memberships indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_group_memberships_group_id
    ON :schema.group_memberships (group_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_group_memberships_user_id
    ON :schema.group_memberships (user_id) WHERE is_deleted = false;

-- locations indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_locations_parent_id
    ON :schema.locations (parent_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_locations_path
    ON :schema.locations (path text_pattern_ops) WHERE is_deleted = false;

-- departments indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_departments_parent_id
    ON :schema.departments (parent_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_departments_path
    ON :schema.departments (path text_pattern_ops) WHERE is_deleted = false;

-- identity_outbox_events indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_identity_outbox_unpublished
    ON :schema.identity_outbox_events (created_at ASC) WHERE published_at IS NULL AND is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_identity_outbox_aggregate_id
    ON :schema.identity_outbox_events (aggregate_id) WHERE is_deleted = false;
