-- [traces-to: migration]
-- =============================================================================
-- incident-config-service — Migration 000002: Configuration tables
-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb
--
-- Creates: categories, custom_field_definitions, dropdown_options,
--          category_settings, config_outbox_events
-- Schema-per-tenant: all DDL uses :schema placeholder.
-- golang-migrate tracking: x-migrations-table=schema_migrations_incident_config
-- =============================================================================

-- ---------------------------------------------------------------------------
-- categories — hierarchical category tree using materialized path
--
-- DESIGN: Materialized path (path TEXT) over ltree or adjacency list.
--   path: '/<root_id>/<parent_id>/<self_id>' — full ancestor chain including self.
--   Subtree: WHERE path LIKE '/<prefix>/%'
--   Depth: computed from path separator count
--   Move subtree: UPDATE SET path = REPLACE(path, old_prefix, new_prefix)
--   No extension dependency; O(1) ancestor check; O(n_subtree) subtree query.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.categories (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    name                TEXT            NOT NULL
        CONSTRAINT chk_categories_name_len CHECK (char_length(name) <= 200),
    description         TEXT            NOT NULL DEFAULT '',
    parent_id           UUID,
    path                TEXT            NOT NULL,
    depth               INTEGER         NOT NULL DEFAULT 0,
    is_selectable       BOOLEAN         NOT NULL DEFAULT true,
    is_archived         BOOLEAN         NOT NULL DEFAULT false,
    archived_at         TIMESTAMPTZ,
    sort_order          INTEGER         NOT NULL DEFAULT 0,

    CONSTRAINT pk_categories PRIMARY KEY (id),
    CONSTRAINT chk_categories_path_not_empty CHECK (path <> ''),
    CONSTRAINT chk_categories_depth_non_negative CHECK (depth >= 0)
);

COMMENT ON TABLE :schema.categories IS
    'Hierarchical category tree. Materialized path enables O(1) ancestor lookup and efficient subtree queries.';
COMMENT ON COLUMN :schema.categories.parent_id IS
    'NULL = root node. Ref to categories.id. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.categories.path IS
    'Full ancestor path including self: /<root_id>/.../<self_id>. Used for subtree queries via LIKE.';
COMMENT ON COLUMN :schema.categories.is_selectable IS
    'If false, category is a grouping node only — cannot be assigned to incidents.';

-- ---------------------------------------------------------------------------
-- custom_field_definitions — custom field schema definitions
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.custom_field_definitions (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    field_key           TEXT            NOT NULL
        CONSTRAINT chk_custom_field_defs_field_key_len CHECK (char_length(field_key) <= 100),
    label               TEXT            NOT NULL
        CONSTRAINT chk_custom_field_defs_label_len CHECK (char_length(label) <= 200),
    field_type          TEXT            NOT NULL,
    hint_text           TEXT            NOT NULL DEFAULT '',
    default_value       TEXT,
    sort_order          INTEGER         NOT NULL DEFAULT 0,

    is_required         BOOLEAN         NOT NULL DEFAULT false,
    required_on_status  TEXT[],
    required_on_priority TEXT[],
    min_value           NUMERIC,
    max_value           NUMERIC,
    max_length          INTEGER,

    visibility          TEXT            NOT NULL DEFAULT 'both',

    CONSTRAINT pk_custom_field_definitions PRIMARY KEY (id),
    CONSTRAINT custom_field_definitions_field_key_unique UNIQUE (field_key),
    CONSTRAINT chk_custom_field_defs_field_type CHECK (
        field_type IN ('text', 'number', 'dropdown', 'date', 'checkbox', 'textarea')
    ),
    CONSTRAINT chk_custom_field_defs_visibility CHECK (
        visibility IN ('agent', 'end_user', 'both')
    )
);

COMMENT ON TABLE :schema.custom_field_definitions IS
    'Custom field schema. field_key is used as the JSONB key in incidents.custom_field_values.';
COMMENT ON COLUMN :schema.custom_field_definitions.field_key IS
    'Machine-readable key used in incidents.custom_field_values JSONB map. Must be unique per tenant.';
COMMENT ON COLUMN :schema.custom_field_definitions.required_on_status IS
    'Conditionally required when incident status is in this list. NULL = not conditional.';

-- ---------------------------------------------------------------------------
-- dropdown_options — options for dropdown-type custom fields
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.dropdown_options (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    field_id            UUID            NOT NULL,
    value               TEXT            NOT NULL
        CONSTRAINT chk_dropdown_options_value_len CHECK (char_length(value) <= 200),
    label               TEXT            NOT NULL
        CONSTRAINT chk_dropdown_options_label_len CHECK (char_length(label) <= 200),
    sort_order          INTEGER         NOT NULL DEFAULT 0,
    is_default          BOOLEAN         NOT NULL DEFAULT false,

    CONSTRAINT pk_dropdown_options PRIMARY KEY (id),
    CONSTRAINT dropdown_options_field_value_unique UNIQUE (field_id, value)
);

COMMENT ON TABLE :schema.dropdown_options IS
    'Options for dropdown-type custom fields. Historical values preserved when soft-deleted.';
COMMENT ON COLUMN :schema.dropdown_options.field_id IS
    'Ref to custom_field_definitions.id. App-layer FK enforcement.';

-- ---------------------------------------------------------------------------
-- category_settings — singleton per tenant (global category requirement config)
-- INV-14: Category requirement is global, not per-category.
-- App layer enforces single active row (no DB-level singleton constraint).
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.category_settings (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    category_required   TEXT            NOT NULL DEFAULT 'optional',
    require_leaf_only   BOOLEAN         NOT NULL DEFAULT true,

    CONSTRAINT pk_category_settings PRIMARY KEY (id),
    CONSTRAINT chk_category_settings_required CHECK (
        category_required IN ('required_on_create', 'optional', 'required_before_close')
    )
);

COMMENT ON TABLE :schema.category_settings IS
    'Singleton config per tenant. App enforces single active row. INV-14: global category requirement.';
COMMENT ON COLUMN :schema.category_settings.category_required IS
    'required_on_create | optional | required_before_close. Controls category assignment enforcement.';
COMMENT ON COLUMN :schema.category_settings.require_leaf_only IS
    'If true, only leaf (is_selectable=true) categories can be assigned to incidents.';

-- ---------------------------------------------------------------------------
-- config_outbox_events — reliable NATS event publishing via transactional outbox
-- Prefixed "config_" to avoid collision in shared tenant schema (LP-1).
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.config_outbox_events (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    updated_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    aggregate_type      TEXT            NOT NULL
        CONSTRAINT chk_config_outbox_aggregate_type_len CHECK (char_length(aggregate_type) <= 100),
    aggregate_id        UUID            NOT NULL,
    event_type          TEXT            NOT NULL
        CONSTRAINT chk_config_outbox_event_type_len CHECK (char_length(event_type) <= 200),
    nats_subject        TEXT            NOT NULL,
    payload             JSONB           NOT NULL,
    idempotency_key     TEXT            NOT NULL
        CONSTRAINT chk_config_outbox_idempotency_key_len CHECK (char_length(idempotency_key) <= 255),
    published           BOOLEAN         NOT NULL DEFAULT false,
    published_at        TIMESTAMPTZ,
    attempt_count       INTEGER         NOT NULL DEFAULT 0,
    last_error          TEXT,

    CONSTRAINT pk_config_outbox_events PRIMARY KEY (id),
    CONSTRAINT config_outbox_events_idempotency_key_unique UNIQUE (idempotency_key)
);

COMMENT ON TABLE :schema.config_outbox_events IS
    'Transactional outbox for incident-config-service NATS publishing (cache invalidation events). Prefixed config_ to prevent collisions.';
