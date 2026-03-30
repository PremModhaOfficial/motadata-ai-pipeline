-- Migration: 000005_create_org_tables
-- Database: motadata_identity (tenant schema :schema)
-- Description: Locations, departments, account settings
-- Migration tracking: x-migrations-table=schema_migrations_identity

CREATE TABLE IF NOT EXISTS :schema.locations (
    id         UUID NOT NULL DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL
        CONSTRAINT chk_locations_name_len CHECK (char_length(name) <= 200),
    parent_id  UUID,
    path       TEXT NOT NULL DEFAULT ''
        CONSTRAINT chk_locations_path_len CHECK (char_length(path) <= 2000),
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    deleted_at TIMESTAMPTZ,
    version    INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_locations PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.locations IS 'Organizational location hierarchy using materialized path pattern';
COMMENT ON COLUMN :schema.locations.parent_id IS 'Self-reference to locations.id for tree structure — DAL enforces';
COMMENT ON COLUMN :schema.locations.path IS 'Materialized path: "root_id/parent_id/this_id" for efficient tree traversal';
COMMENT ON COLUMN :schema.locations.sort_order IS 'Display order among siblings at same parent level';
COMMENT ON COLUMN :schema.locations.version IS 'Optimistic locking version counter';

CREATE TABLE IF NOT EXISTS :schema.departments (
    id         UUID NOT NULL DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL
        CONSTRAINT chk_departments_name_len CHECK (char_length(name) <= 200),
    parent_id  UUID,
    path       TEXT NOT NULL DEFAULT ''
        CONSTRAINT chk_departments_path_len CHECK (char_length(path) <= 2000),
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    deleted_at TIMESTAMPTZ,
    version    INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_departments PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.departments IS 'Organizational department hierarchy using materialized path pattern';
COMMENT ON COLUMN :schema.departments.parent_id IS 'Self-reference to departments.id for tree structure — DAL enforces';
COMMENT ON COLUMN :schema.departments.path IS 'Materialized path: "root_id/parent_id/this_id"';
COMMENT ON COLUMN :schema.departments.sort_order IS 'Display order among siblings at same parent level';
COMMENT ON COLUMN :schema.departments.version IS 'Optimistic locking version counter';

CREATE TABLE IF NOT EXISTS :schema.account_settings (
    id                          UUID NOT NULL DEFAULT gen_random_uuid(),
    account_name                TEXT NOT NULL DEFAULT ''
        CONSTRAINT chk_account_settings_account_name_len CHECK (char_length(account_name) <= 200),
    logo_url                    TEXT
        CONSTRAINT chk_account_settings_logo_url_len CHECK (char_length(logo_url) <= 1024),
    primary_color               TEXT
        CONSTRAINT chk_account_settings_primary_color_len CHECK (char_length(primary_color) <= 20),
    timezone                    TEXT NOT NULL DEFAULT 'UTC'
        CONSTRAINT chk_account_settings_timezone_len CHECK (char_length(timezone) <= 100),
    date_format                 TEXT NOT NULL DEFAULT 'YYYY-MM-DD'
        CONSTRAINT chk_account_settings_date_format_len CHECK (char_length(date_format) <= 50),
    incident_category_required  BOOLEAN NOT NULL DEFAULT false,
    created_at                  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at                  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by                  UUID NOT NULL,
    updated_by                  UUID NOT NULL,
    is_deleted                  BOOLEAN NOT NULL DEFAULT false,
    deleted_at                  TIMESTAMPTZ,
    version                     INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_account_settings PRIMARY KEY (id)
);

COMMENT ON TABLE :schema.account_settings IS 'Tenant-level account branding and configuration. Exactly one row per tenant schema.';
COMMENT ON COLUMN :schema.account_settings.logo_url IS 'URL to uploaded logo file (served via API Gateway static handler)';
COMMENT ON COLUMN :schema.account_settings.primary_color IS 'Hex color code (e.g. #1a2b3c) for tenant branding';
COMMENT ON COLUMN :schema.account_settings.timezone IS 'IANA timezone identifier (e.g. America/New_York)';
COMMENT ON COLUMN :schema.account_settings.date_format IS 'Date format string (e.g. YYYY-MM-DD, DD/MM/YYYY)';
COMMENT ON COLUMN :schema.account_settings.incident_category_required IS 'If true, category is mandatory on incident create/update';
COMMENT ON COLUMN :schema.account_settings.version IS 'Optimistic locking version counter';
