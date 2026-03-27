-- [traces-to: migration]
-- =============================================================================
-- incident-core-service — Migration 000002: incidents table
-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb
--
-- Creates the central incidents aggregate and incident_number sequence.
-- Schema-per-tenant: all DDL uses :schema placeholder.
-- CONCURRENTLY indexes must run OUTSIDE transaction blocks.
-- golang-migrate tracking: x-migrations-table=schema_migrations_incident_core
-- =============================================================================

-- Per-tenant incident number sequence (human-readable INC-XXXXXXX)
CREATE SEQUENCE IF NOT EXISTS :schema.incident_number_seq START 1000 INCREMENT 1;

-- ---------------------------------------------------------------------------
-- incidents — central aggregate root
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.incidents (
    -- Standard mandatory columns
    id                      UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at              TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by              UUID            NOT NULL,
    updated_by              UUID            NOT NULL,
    is_deleted              BOOLEAN         NOT NULL DEFAULT false,
    deleted_at              TIMESTAMPTZ,
    version                 INTEGER         NOT NULL DEFAULT 1,

    -- Core incident fields
    incident_number         BIGINT          NOT NULL,
    title                   TEXT            NOT NULL
        CONSTRAINT chk_incidents_title_len CHECK (char_length(title) <= 500),
    description             TEXT            NOT NULL DEFAULT '',
    status                  TEXT            NOT NULL DEFAULT 'new',
    priority                TEXT            NOT NULL DEFAULT 'p3',

    -- Reference IDs (app-layer FK enforcement — no FOREIGN KEY constraints)
    category_id             UUID,
    assignee_id             UUID,
    group_id                UUID,
    requester_id            UUID,

    -- SLA snapshot (denormalized for performance — updated by incident-sla-service events)
    sla_response_due_at     TIMESTAMPTZ,
    sla_resolution_due_at   TIMESTAMPTZ,
    sla_response_status     TEXT            NOT NULL DEFAULT 'not_started',
    sla_resolution_status   TEXT            NOT NULL DEFAULT 'not_started',

    -- Custom fields (JSONB for flexible schema — keyed by custom_field_definitions.field_key)
    custom_field_values     JSONB           NOT NULL DEFAULT '{}'::jsonb,

    -- Metadata
    source                  TEXT            NOT NULL DEFAULT 'agent',
    tags                    TEXT[]          NOT NULL DEFAULT ARRAY[]::TEXT[],

    CONSTRAINT pk_incidents PRIMARY KEY (id),
    CONSTRAINT chk_incidents_status CHECK (
        status IN ('new', 'in_progress', 'pending', 'resolved', 'closed')
    ),
    CONSTRAINT chk_incidents_priority CHECK (priority IN ('p1', 'p2', 'p3', 'p4')),
    CONSTRAINT chk_incidents_sla_response_status CHECK (
        sla_response_status IN ('not_started', 'running', 'paused', 'met', 'breached')
    ),
    CONSTRAINT chk_incidents_sla_resolution_status CHECK (
        sla_resolution_status IN ('not_started', 'running', 'paused', 'met', 'breached')
    ),
    CONSTRAINT chk_incidents_source CHECK (source IN ('agent', 'portal', 'api'))
);

COMMENT ON TABLE :schema.incidents IS
    'Central incident aggregate root. custom_field_values stores all dynamic field data as JSONB.';
COMMENT ON COLUMN :schema.incidents.incident_number IS
    'Human-readable sequential number per tenant (e.g. INC-1042). Populated from incident_number_seq.';
COMMENT ON COLUMN :schema.incidents.custom_field_values IS
    'Map of custom_field_definitions.field_key -> typed value. GIN indexed for filtering.';
COMMENT ON COLUMN :schema.incidents.category_id IS
    'Ref to categories.id. App-layer FK enforcement. No FK constraint.';
COMMENT ON COLUMN :schema.incidents.assignee_id IS
    'Ref to identity-service user. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.incidents.group_id IS
    'Ref to identity-service group. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.incidents.requester_id IS
    'Ref to identity-service user (end-user/requester). App-layer FK enforcement.';
COMMENT ON COLUMN :schema.incidents.sla_response_status IS
    'Denormalized from incident-sla-service. Updated via domain event consumer.';
COMMENT ON COLUMN :schema.incidents.sla_resolution_status IS
    'Denormalized from incident-sla-service. Updated via domain event consumer.';
