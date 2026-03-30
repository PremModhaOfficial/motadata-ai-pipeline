-- Migration: 000001_create_extensions
-- Database: motadata_notification
-- Description: Enable required PostgreSQL extensions for notification database
-- Migration tracking: x-migrations-table=schema_migrations_notification

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

COMMENT ON EXTENSION "uuid-ossp" IS 'UUID generation functions';
COMMENT ON EXTENSION "pgcrypto" IS 'Cryptographic functions including gen_random_uuid()';
