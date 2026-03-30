-- Migration: 000001_create_extensions
-- Database: motadata_control
-- Description: Enable required PostgreSQL extensions for control database
-- Migration tracking: x-migrations-table=schema_migrations_control

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

COMMENT ON EXTENSION "uuid-ossp" IS 'UUID generation functions';
COMMENT ON EXTENSION "pgcrypto" IS 'Cryptographic functions including gen_random_uuid()';
