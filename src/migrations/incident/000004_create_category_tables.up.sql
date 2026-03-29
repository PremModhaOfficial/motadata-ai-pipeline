-- Migration: 000004_create_category_tables
-- Database: motadata_incident (tenant schema :schema)
-- Description: Categories tree, custom field definitions, custom field values
-- Migration tracking: x-migrations-table=schema_migrations_incident

CREATE TABLE IF NOT EXISTS :schema.categories (
    id         UUID NOT NULL DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL
        CONSTRAINT chk_categories_name_len CHECK (char_length(name) <= 200),
    parent_id  UUID,
    path       TEXT NOT NULL DEFAULT ''
        CONSTRAINT chk_categories_path_len CHECK (char_length(path) <= 2000),
    node_type  TEXT NOT NULL DEFAULT 'leaf'
        CONSTRAINT chk_categories_node_type CHECK (node_type IN ('leaf', 'parent')),
    sort_order INTEGER NOT NULL DEFAULT 0,
    status     TEXT NOT NULL DEFAULT 'Active'
        CONSTRAINT chk_categories_status CHECK (status IN ('Active', 'Deleted')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    deleted_at TIMESTAMPTZ,
    version    INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_categories PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.categories IS 'Incident category tree using materialized path pattern. DeleteNode soft-deletes node AND all children.';
COMMENT ON COLUMN :schema.categories.parent_id IS 'Self-reference to categories.id — DAL enforces. NULL for root nodes.';
COMMENT ON COLUMN :schema.categories.path IS 'Materialized path: "root_id/parent_id/this_id" for efficient tree traversal';
COMMENT ON COLUMN :schema.categories.node_type IS 'leaf (can be assigned to incidents) | parent (container only)';
COMMENT ON COLUMN :schema.categories.sort_order IS 'Display order among siblings at same parent level';
COMMENT ON COLUMN :schema.categories.version IS 'Optimistic locking version counter';

CREATE TABLE IF NOT EXISTS :schema.custom_field_definitions (
    id               UUID NOT NULL DEFAULT gen_random_uuid(),
    name             TEXT NOT NULL
        CONSTRAINT chk_cfd_name_len CHECK (char_length(name) <= 200),
    field_type       TEXT NOT NULL
        CONSTRAINT chk_cfd_field_type CHECK (field_type IN ('text', 'number', 'date', 'dropdown', 'checkbox', 'multiline')),
    visibility       TEXT NOT NULL DEFAULT 'always'
        CONSTRAINT chk_cfd_visibility CHECK (visibility IN ('always', 'on_create', 'on_edit')),
    mandatory_rule   TEXT NOT NULL DEFAULT 'none'
        CONSTRAINT chk_cfd_mandatory_rule CHECK (mandatory_rule IN ('none', 'always', 'on_status', 'on_priority')),
    constraints_json JSONB NOT NULL DEFAULT '{}'::JSONB,
    sort_order       INTEGER NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by       UUID NOT NULL,
    updated_by       UUID NOT NULL,
    is_deleted       BOOLEAN NOT NULL DEFAULT false,
    deleted_at       TIMESTAMPTZ,
    version          INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_custom_field_definitions PRIMARY KEY (id)
);

COMMENT ON TABLE :schema.custom_field_definitions IS 'Custom field schema definitions. constraints_json holds type-specific rules: {min, max, hint_text, default_value, options[], mandatory_statuses[], mandatory_priorities[]}.';
COMMENT ON COLUMN :schema.custom_field_definitions.field_type IS 'text | number | date | dropdown | checkbox | multiline';
COMMENT ON COLUMN :schema.custom_field_definitions.visibility IS 'always | on_create | on_edit — when field is displayed';
COMMENT ON COLUMN :schema.custom_field_definitions.mandatory_rule IS 'none | always | on_status | on_priority — when field is required';
COMMENT ON COLUMN :schema.custom_field_definitions.constraints_json IS 'Type-specific constraints: {min, max, hint_text, default_value, options[], mandatory_statuses[], mandatory_priorities[]}';
COMMENT ON COLUMN :schema.custom_field_definitions.sort_order IS 'Display order on the incident form';
COMMENT ON COLUMN :schema.custom_field_definitions.version IS 'Optimistic locking version counter';

CREATE TABLE IF NOT EXISTS :schema.incident_custom_field_values (
    id          UUID NOT NULL DEFAULT gen_random_uuid(),
    incident_id UUID NOT NULL,
    field_id    UUID NOT NULL,
    value       TEXT
        CONSTRAINT chk_icfv_value_len CHECK (char_length(value) <= 10000),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by  UUID NOT NULL,
    updated_by  UUID NOT NULL,
    is_deleted  BOOLEAN NOT NULL DEFAULT false,
    deleted_at  TIMESTAMPTZ,
    version     INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_incident_custom_field_values PRIMARY KEY (id),
    CONSTRAINT uq_icfv_incident_field UNIQUE (incident_id, field_id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.incident_custom_field_values IS 'Custom field values for incidents. One row per incident+field combination.';
COMMENT ON COLUMN :schema.incident_custom_field_values.incident_id IS 'References incidents.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.incident_custom_field_values.field_id IS 'References custom_field_definitions.id — DAL enforces';
COMMENT ON COLUMN :schema.incident_custom_field_values.value IS 'Stored as TEXT; validated at application layer based on field_type and constraints_json';
COMMENT ON COLUMN :schema.incident_custom_field_values.version IS 'Optimistic locking version counter';
