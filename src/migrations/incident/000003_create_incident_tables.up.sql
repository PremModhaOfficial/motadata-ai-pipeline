-- Migration: 000003_create_incident_tables
-- Database: motadata_incident (tenant schema :schema)
-- Description: Core incident tables, categories, custom field definitions
-- Migration tracking: x-migrations-table=schema_migrations_incident

CREATE TABLE IF NOT EXISTS :schema.incidents (
    id           UUID NOT NULL DEFAULT gen_random_uuid(),
    title        TEXT NOT NULL
        CONSTRAINT chk_incidents_title_len CHECK (char_length(title) <= 500),
    description  TEXT
        CONSTRAINT chk_incidents_description_len CHECK (char_length(description) <= 50000),
    status       TEXT NOT NULL DEFAULT 'New'
        CONSTRAINT chk_incidents_status CHECK (status IN ('New', 'InProgress', 'Pending', 'Resolved', 'Closed')),
    priority     TEXT NOT NULL DEFAULT 'P3'
        CONSTRAINT chk_incidents_priority CHECK (priority IN ('P1', 'P2', 'P3', 'P4')),
    category_id  UUID,
    assignee_id  UUID,
    group_id     UUID,
    requester_id UUID NOT NULL,
    resolved_at  TIMESTAMPTZ,
    closed_at    TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by   UUID NOT NULL,
    updated_by   UUID NOT NULL,
    is_deleted   BOOLEAN NOT NULL DEFAULT false,
    deleted_at   TIMESTAMPTZ,
    version      INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_incidents PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints — DAL enforces referential integrity
);

COMMENT ON TABLE :schema.incidents IS 'Core incident records. Status workflow: New -> InProgress -> Pending -> Resolved -> Closed (with backward transitions).';
COMMENT ON COLUMN :schema.incidents.status IS 'New | InProgress | Pending | Resolved | Closed';
COMMENT ON COLUMN :schema.incidents.priority IS 'P1 (Critical) | P2 (High) | P3 (Medium) | P4 (Low)';
COMMENT ON COLUMN :schema.incidents.category_id IS 'References categories.id — DAL enforces. May be required per account_settings.incident_category_required';
COMMENT ON COLUMN :schema.incidents.assignee_id IS 'References identity.users.id — DAL enforces cross-database via NATS RPC';
COMMENT ON COLUMN :schema.incidents.group_id IS 'References identity.groups.id — DAL enforces cross-database via NATS RPC';
COMMENT ON COLUMN :schema.incidents.requester_id IS 'References identity.users.id — DAL enforces cross-database via NATS RPC';
COMMENT ON COLUMN :schema.incidents.version IS 'Optimistic locking version counter';

CREATE TABLE IF NOT EXISTS :schema.audit_entries (
    id          UUID NOT NULL DEFAULT gen_random_uuid(),
    incident_id UUID NOT NULL,
    actor_id    UUID NOT NULL,
    entry_type  TEXT NOT NULL
        CONSTRAINT chk_audit_entries_entry_type CHECK (entry_type IN ('field_change', 'status_change', 'assignment', 'comment_added', 'comment_edited', 'comment_deleted', 'worklog_added', 'worklog_edited', 'worklog_deleted', 'task_change', 'watcher_added', 'watcher_removed', 'link_added', 'link_removed')),
    field_name  TEXT
        CONSTRAINT chk_audit_entries_field_name_len CHECK (char_length(field_name) <= 100),
    old_value   TEXT
        CONSTRAINT chk_audit_entries_old_value_len CHECK (char_length(old_value) <= 10000),
    new_value   TEXT
        CONSTRAINT chk_audit_entries_new_value_len CHECK (char_length(new_value) <= 10000),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by  UUID NOT NULL,
    updated_by  UUID NOT NULL,
    is_deleted  BOOLEAN NOT NULL DEFAULT false,
    deleted_at  TIMESTAMPTZ,
    version     INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_audit_entries PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints. Append-only: no UPDATE or DELETE in application logic.
);

COMMENT ON TABLE :schema.audit_entries IS 'Append-only audit trail for all incident state changes. Application MUST NOT UPDATE or DELETE rows.';
COMMENT ON COLUMN :schema.audit_entries.incident_id IS 'References incidents.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.audit_entries.actor_id IS 'References identity.users.id who performed the action — cross-database';
COMMENT ON COLUMN :schema.audit_entries.entry_type IS 'Type of change recorded in this entry';
COMMENT ON COLUMN :schema.audit_entries.field_name IS 'Field that changed (for field_change entries). NULL for other types.';

CREATE TABLE IF NOT EXISTS :schema.entity_links (
    id          UUID NOT NULL DEFAULT gen_random_uuid(),
    source_type TEXT NOT NULL
        CONSTRAINT chk_entity_links_source_type_len CHECK (char_length(source_type) <= 50),
    source_id   UUID NOT NULL,
    target_type TEXT NOT NULL
        CONSTRAINT chk_entity_links_target_type_len CHECK (char_length(target_type) <= 50),
    target_id   UUID NOT NULL,
    link_type   TEXT NOT NULL
        CONSTRAINT chk_entity_links_link_type CHECK (link_type IN ('related', 'parent', 'child', 'duplicate')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by  UUID NOT NULL,
    updated_by  UUID NOT NULL,
    is_deleted  BOOLEAN NOT NULL DEFAULT false,
    deleted_at  TIMESTAMPTZ,
    version     INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_entity_links PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.entity_links IS 'Cross-entity links (e.g. incident-to-incident, incident-to-asset)';
COMMENT ON COLUMN :schema.entity_links.source_type IS 'Entity type of the source (e.g. incident, asset)';
COMMENT ON COLUMN :schema.entity_links.target_type IS 'Entity type of the target (e.g. incident, asset)';
COMMENT ON COLUMN :schema.entity_links.link_type IS 'related | parent | child | duplicate';
