-- Reverse of 000008_seed_roles
-- Removes only seed data inserted by this migration (is_seed=true roles and associated permissions)

DELETE FROM :schema.permissions
WHERE role_id IN (
    SELECT id FROM :schema.roles WHERE is_seed = true
);

DELETE FROM :schema.account_settings
WHERE created_by = '00000000-0000-0000-0000-000000000001'::UUID;

DELETE FROM :schema.roles WHERE is_seed = true;
