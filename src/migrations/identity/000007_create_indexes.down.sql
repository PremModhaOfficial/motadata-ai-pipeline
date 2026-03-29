-- Reverse of 000007_create_indexes

DROP INDEX IF EXISTS :schema.idx_identity_outbox_aggregate_id;
DROP INDEX IF EXISTS :schema.idx_identity_outbox_unpublished;
DROP INDEX IF EXISTS :schema.idx_departments_path;
DROP INDEX IF EXISTS :schema.idx_departments_parent_id;
DROP INDEX IF EXISTS :schema.idx_locations_path;
DROP INDEX IF EXISTS :schema.idx_locations_parent_id;
DROP INDEX IF EXISTS :schema.idx_group_memberships_user_id;
DROP INDEX IF EXISTS :schema.idx_group_memberships_group_id;
DROP INDEX IF EXISTS :schema.idx_group_roles_role_id;
DROP INDEX IF EXISTS :schema.idx_group_roles_group_id;
DROP INDEX IF EXISTS :schema.idx_user_role_assignments_role_id;
DROP INDEX IF EXISTS :schema.idx_user_role_assignments_user_id;
DROP INDEX IF EXISTS :schema.idx_permissions_entity_type_action;
DROP INDEX IF EXISTS :schema.idx_permissions_role_id;
DROP INDEX IF EXISTS :schema.idx_roles_status;
DROP INDEX IF EXISTS :schema.idx_prt_token_hash;
DROP INDEX IF EXISTS :schema.idx_prt_user_id;
DROP INDEX IF EXISTS :schema.idx_sessions_expires_at;
DROP INDEX IF EXISTS :schema.idx_sessions_token_hash;
DROP INDEX IF EXISTS :schema.idx_sessions_user_id;
DROP INDEX IF EXISTS :schema.idx_users_created_at;
DROP INDEX IF EXISTS :schema.idx_users_primary_department_id;
DROP INDEX IF EXISTS :schema.idx_users_primary_location_id;
DROP INDEX IF EXISTS :schema.idx_users_status;
DROP INDEX IF EXISTS :schema.idx_users_email;
