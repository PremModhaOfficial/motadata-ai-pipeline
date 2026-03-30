-- Migration: 000005_create_collab_tables
-- Database: motadata_incident (tenant schema :schema)
-- Description: Collaboration tables: conversations, worklogs, watchlists, tasks
-- Migration tracking: x-migrations-table=schema_migrations_incident

CREATE TABLE IF NOT EXISTS :schema.conversation_entries (
    id          UUID NOT NULL DEFAULT gen_random_uuid(),
    incident_id UUID NOT NULL,
    author_id   UUID NOT NULL,
    entry_type  TEXT NOT NULL
        CONSTRAINT chk_conv_entry_type CHECK (entry_type IN ('public_reply', 'internal_note')),
    content     TEXT NOT NULL
        CONSTRAINT chk_conv_content_len CHECK (char_length(content) <= 50000),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by  UUID NOT NULL,
    updated_by  UUID NOT NULL,
    is_deleted  BOOLEAN NOT NULL DEFAULT false,
    deleted_at  TIMESTAMPTZ,
    version     INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_conversation_entries PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.conversation_entries IS 'Incident conversation threads. public_reply visible to all; internal_note visible to agents/admins only.';
COMMENT ON COLUMN :schema.conversation_entries.incident_id IS 'References incidents.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.conversation_entries.author_id IS 'References identity.users.id — cross-database, DAL enforces via NATS RPC';
COMMENT ON COLUMN :schema.conversation_entries.entry_type IS 'public_reply | internal_note — enforced at query time by actor role';
COMMENT ON COLUMN :schema.conversation_entries.version IS 'Optimistic locking version counter';

CREATE TABLE IF NOT EXISTS :schema.worklog_entries (
    id            UUID NOT NULL DEFAULT gen_random_uuid(),
    incident_id   UUID NOT NULL,
    agent_id      UUID NOT NULL,
    minutes_spent INTEGER NOT NULL
        CONSTRAINT chk_worklog_minutes_spent CHECK (minutes_spent > 0),
    work_date     TIMESTAMPTZ NOT NULL,
    description   TEXT
        CONSTRAINT chk_worklog_description_len CHECK (char_length(description) <= 10000),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by    UUID NOT NULL,
    updated_by    UUID NOT NULL,
    is_deleted    BOOLEAN NOT NULL DEFAULT false,
    deleted_at    TIMESTAMPTZ,
    version       INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_worklog_entries PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.worklog_entries IS 'Time tracking entries per incident. GetTotalTime aggregates minutes_spent across active entries.';
COMMENT ON COLUMN :schema.worklog_entries.incident_id IS 'References incidents.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.worklog_entries.agent_id IS 'References identity.users.id (agent who logged time) — cross-database';
COMMENT ON COLUMN :schema.worklog_entries.minutes_spent IS 'Must be positive integer. GetTotalTime sums all non-deleted entries per incident.';
COMMENT ON COLUMN :schema.worklog_entries.work_date IS 'Date when the work was performed (stored as TIMESTAMPTZ, truncated to day at app layer)';
COMMENT ON COLUMN :schema.worklog_entries.version IS 'Optimistic locking version counter';

CREATE TABLE IF NOT EXISTS :schema.watchlist_entries (
    id          UUID NOT NULL DEFAULT gen_random_uuid(),
    incident_id UUID NOT NULL,
    user_id     UUID NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by  UUID NOT NULL,
    updated_by  UUID NOT NULL,
    is_deleted  BOOLEAN NOT NULL DEFAULT false,
    deleted_at  TIMESTAMPTZ,
    version     INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_watchlist_entries PRIMARY KEY (id),
    CONSTRAINT uq_watchlist_incident_user UNIQUE (incident_id, user_id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.watchlist_entries IS 'Incident watchers. Watcher notification flow: on status/comment change, publish notification_requested event.';
COMMENT ON COLUMN :schema.watchlist_entries.incident_id IS 'References incidents.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.watchlist_entries.user_id IS 'References identity.users.id — cross-database, DAL enforces via NATS RPC';
COMMENT ON COLUMN :schema.watchlist_entries.version IS 'Optimistic locking version counter (DD-DBA-001 fix)';

CREATE TABLE IF NOT EXISTS :schema.tasks (
    id          UUID NOT NULL DEFAULT gen_random_uuid(),
    incident_id UUID NOT NULL,
    title       TEXT NOT NULL
        CONSTRAINT chk_tasks_title_len CHECK (char_length(title) <= 500),
    assignee_id UUID,
    status      TEXT NOT NULL DEFAULT 'Open'
        CONSTRAINT chk_tasks_status CHECK (status IN ('Open', 'InProgress', 'Done')),
    due_date    TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by  UUID NOT NULL,
    updated_by  UUID NOT NULL,
    is_deleted  BOOLEAN NOT NULL DEFAULT false,
    deleted_at  TIMESTAMPTZ,
    version     INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_tasks PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.tasks IS 'Incident sub-tasks. Status: Open -> InProgress -> Done. Completion does NOT auto-resolve parent incident.';
COMMENT ON COLUMN :schema.tasks.incident_id IS 'References incidents.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.tasks.assignee_id IS 'References identity.users.id — cross-database, DAL enforces via NATS RPC';
COMMENT ON COLUMN :schema.tasks.status IS 'Open | InProgress | Done';
COMMENT ON COLUMN :schema.tasks.version IS 'Optimistic locking version counter';
