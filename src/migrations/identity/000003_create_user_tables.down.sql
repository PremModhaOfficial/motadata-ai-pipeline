-- Reverse of 000003_create_user_tables

DROP TABLE IF EXISTS :schema.password_reset_tokens CASCADE;
DROP TABLE IF EXISTS :schema.sessions CASCADE;
DROP TABLE IF EXISTS :schema.users CASCADE;
