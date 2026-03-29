-- Reverse of 000004_create_role_tables

DROP TABLE IF EXISTS :schema.group_memberships CASCADE;
DROP TABLE IF EXISTS :schema.group_roles CASCADE;
DROP TABLE IF EXISTS :schema.groups CASCADE;
DROP TABLE IF EXISTS :schema.user_role_assignments CASCADE;
DROP TABLE IF EXISTS :schema.permissions CASCADE;
DROP TABLE IF EXISTS :schema.roles CASCADE;
