-- [traces-to: migration]
-- =============================================================================
-- incident-core-service — Migration 000003: Supporting tables
-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb
--
-- Creates: audit_entries (partitioned), incident_links, saved_filter_presets
-- Schema-per-tenant: all DDL uses :schema placeholder.
-- golang-migrate tracking: x-migrations-table=schema_migrations_incident_core
-- =============================================================================

-- ---------------------------------------------------------------------------
-- audit_entries — immutable append-only audit log (partitioned by month)
-- Partition parent table; partition children created by the migration runner.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.audit_entries (
    -- Standard columns present for consistency; audit rows are never soft-deleted
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    -- Audit-specific fields
    incident_id         UUID            NOT NULL,
    event_type          TEXT            NOT NULL
        CONSTRAINT chk_audit_entries_event_type_len CHECK (char_length(event_type) <= 100),
    actor_id            UUID            NOT NULL,
    actor_type          TEXT            NOT NULL DEFAULT 'user',
    field_name          TEXT,
    old_value           TEXT,
    new_value           TEXT,
    metadata            JSONB           NOT NULL DEFAULT '{}'::jsonb,

    CONSTRAINT pk_audit_entries PRIMARY KEY (id, created_at),
    CONSTRAINT chk_audit_entries_actor_type CHECK (actor_type IN ('user', 'system'))
) PARTITION BY RANGE (created_at);

COMMENT ON TABLE :schema.audit_entries IS
    'Immutable audit log partitioned by month. Never soft-deleted. Partition children created at runtime.';
COMMENT ON COLUMN :schema.audit_entries.incident_id IS
    'Ref to incidents.id. App-layer FK enforcement. No FK constraint.';
COMMENT ON COLUMN :schema.audit_entries.actor_id IS
    'User or system actor UUID. Matches actor_type.';

-- ---------------------------------------------------------------------------
-- incident_links — incident-to-incident and incident-to-asset links
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.incident_links (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    source_id           UUID            NOT NULL,
    target_id           UUID            NOT NULL,
    target_type         TEXT            NOT NULL DEFAULT 'incident',
    link_type           TEXT            NOT NULL,

    CONSTRAINT pk_incident_links PRIMARY KEY (id),
    CONSTRAINT chk_incident_links_target_type CHECK (target_type IN ('incident', 'asset')),
    CONSTRAINT chk_incident_links_link_type CHECK (
        link_type IN ('related', 'parent', 'child', 'affected_asset')
    ),
    CONSTRAINT incident_links_source_target_type_unique
        UNIQUE (source_id, target_id, link_type, target_type)
);

COMMENT ON TABLE :schema.incident_links IS
    'Incident-to-incident and incident-to-asset links. Bidirectional display from single record.';
COMMENT ON COLUMN :schema.incident_links.source_id IS
    'Source incident UUID. Ref to incidents.id. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.incident_links.target_id IS
    'Target incident or asset UUID. Type indicated by target_type.';

-- ---------------------------------------------------------------------------
-- saved_filter_presets — personal saved filter configs per agent
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.saved_filter_presets (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    owner_id            UUID            NOT NULL,
    name                TEXT            NOT NULL
        CONSTRAINT chk_saved_filter_presets_name_len CHECK (char_length(name) <= 200),
    filter_config       JSONB           NOT NULL DEFAULT '{}'::jsonb,
    is_default          BOOLEAN         NOT NULL DEFAULT false,
    view_type           TEXT            NOT NULL DEFAULT 'list',

    CONSTRAINT pk_saved_filter_presets PRIMARY KEY (id),
    CONSTRAINT chk_saved_filter_presets_view_type CHECK (view_type IN ('list', 'kanban'))
);

COMMENT ON TABLE :schema.saved_filter_presets IS
    'Personal saved filter configs per agent. filter_config stores QueryStruct DSL JSON.';
COMMENT ON COLUMN :schema.saved_filter_presets.owner_id IS
    'Agent user UUID. Ref to identity-service. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.saved_filter_presets.filter_config IS
    'QueryStruct-compatible filter config JSON for the incident list/kanban views.';

-- ---------------------------------------------------------------------------
-- core_outbox_events — reliable NATS event publishing via transactional outbox
-- Prefixed "core_" to avoid collision with other services in shared tenant schema.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.core_outbox_events (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    updated_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    aggregate_type      TEXT            NOT NULL
        CONSTRAINT chk_core_outbox_aggregate_type_len CHECK (char_length(aggregate_type) <= 100),
    aggregate_id        UUID            NOT NULL,
    event_type          TEXT            NOT NULL
        CONSTRAINT chk_core_outbox_event_type_len CHECK (char_length(event_type) <= 200),
    nats_subject        TEXT            NOT NULL,
    payload             JSONB           NOT NULL,
    idempotency_key     TEXT            NOT NULL
        CONSTRAINT chk_core_outbox_idempotency_key_len CHECK (char_length(idempotency_key) <= 255),
    published           BOOLEAN         NOT NULL DEFAULT false,
    published_at        TIMESTAMPTZ,
    attempt_count       INTEGER         NOT NULL DEFAULT 0,
    last_error          TEXT,

    CONSTRAINT pk_core_outbox_events PRIMARY KEY (id),
    CONSTRAINT core_outbox_events_idempotency_key_unique UNIQUE (idempotency_key)
);

COMMENT ON TABLE :schema.core_outbox_events IS
    'Transactional outbox for incident-core-service reliable NATS publishing. Prefixed core_ to prevent collisions in shared tenant schema.';
