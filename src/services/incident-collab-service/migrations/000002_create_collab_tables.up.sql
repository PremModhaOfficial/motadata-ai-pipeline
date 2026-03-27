-- [traces-to: migration]
-- =============================================================================
-- incident-collab-service — Migration 000002: Collaboration tables
-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb
--
-- Creates: conversation_entries, worklog_entries, watchers, incident_tasks,
--          collab_outbox_events
-- Schema-per-tenant: all DDL uses :schema placeholder.
-- golang-migrate tracking: x-migrations-table=schema_migrations_incident_collab
-- =============================================================================

-- ---------------------------------------------------------------------------
-- conversation_entries — public replies and internal notes per incident
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.conversation_entries (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    incident_id         UUID            NOT NULL,
    author_id           UUID            NOT NULL,
    body                TEXT            NOT NULL,
    visibility          TEXT            NOT NULL DEFAULT 'public',
    content_type        TEXT            NOT NULL DEFAULT 'text',
    edited_at           TIMESTAMPTZ,
    edited_by           UUID,
    attachments         JSONB           NOT NULL DEFAULT '[]'::jsonb,

    CONSTRAINT pk_conversation_entries PRIMARY KEY (id),
    CONSTRAINT chk_conversation_entries_visibility CHECK (
        visibility IN ('public', 'internal')
    ),
    CONSTRAINT chk_conversation_entries_content_type CHECK (
        content_type IN ('text', 'html', 'markdown')
    )
);

COMMENT ON TABLE :schema.conversation_entries IS
    'Public replies and internal notes per incident. visibility enforced at app layer.';
COMMENT ON COLUMN :schema.conversation_entries.incident_id IS
    'Ref to incidents.id in incident-core-service. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.conversation_entries.author_id IS
    'Ref to identity-service user. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.conversation_entries.visibility IS
    'public: visible to requester+agents; internal: agents only. Enforced at query layer.';
COMMENT ON COLUMN :schema.conversation_entries.edited_by IS
    'Set when body is edited post-creation. Ref to identity-service user.';

-- ---------------------------------------------------------------------------
-- worklog_entries — time entries per incident per agent
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.worklog_entries (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    incident_id         UUID            NOT NULL,
    agent_id            UUID            NOT NULL,
    logged_date         DATE            NOT NULL,
    time_spent_seconds  INTEGER         NOT NULL,
    description         TEXT            NOT NULL DEFAULT '',

    CONSTRAINT pk_worklog_entries PRIMARY KEY (id),
    CONSTRAINT chk_worklog_entries_time_spent_positive CHECK (time_spent_seconds > 0)
);

COMMENT ON TABLE :schema.worklog_entries IS
    'Time entries per incident. time_spent_seconds enables exact total calculation.';
COMMENT ON COLUMN :schema.worklog_entries.incident_id IS
    'Ref to incidents.id in incident-core-service. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.worklog_entries.agent_id IS
    'Ref to identity-service agent user. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.worklog_entries.time_spent_seconds IS
    'Stored as seconds. Display layer formats as HH:MM. Positive constraint enforced.';

-- ---------------------------------------------------------------------------
-- watchers — watcher subscriptions per incident
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.watchers (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    incident_id         UUID            NOT NULL,
    user_id             UUID            NOT NULL,
    notification_pref   TEXT            NOT NULL DEFAULT 'all',

    CONSTRAINT pk_watchers PRIMARY KEY (id),
    CONSTRAINT watchers_incident_user_unique UNIQUE (incident_id, user_id),
    CONSTRAINT chk_watchers_notif_pref CHECK (
        notification_pref IN ('all', 'status_changes', 'mentions')
    )
);

COMMENT ON TABLE :schema.watchers IS
    'Watcher subscriptions. incident_id+user_id unique enforces single watcher record per user per incident.';
COMMENT ON COLUMN :schema.watchers.incident_id IS
    'Ref to incidents.id in incident-core-service. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.watchers.user_id IS
    'Ref to identity-service user. App-layer FK enforcement.';

-- ---------------------------------------------------------------------------
-- incident_tasks — sub-tasks per incident
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.incident_tasks (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    incident_id         UUID            NOT NULL,
    title               TEXT            NOT NULL
        CONSTRAINT chk_incident_tasks_title_len CHECK (char_length(title) <= 500),
    description         TEXT            NOT NULL DEFAULT '',
    assignee_id         UUID,
    due_date            DATE,
    status              TEXT            NOT NULL DEFAULT 'open',

    CONSTRAINT pk_incident_tasks PRIMARY KEY (id),
    CONSTRAINT chk_incident_tasks_status CHECK (
        status IN ('open', 'in_progress', 'completed')
    )
);

COMMENT ON TABLE :schema.incident_tasks IS
    'Sub-tasks per incident. Task completion independent of incident resolution.';
COMMENT ON COLUMN :schema.incident_tasks.incident_id IS
    'Ref to incidents.id in incident-core-service. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.incident_tasks.assignee_id IS
    'Ref to identity-service user. App-layer FK enforcement. NULL = unassigned.';

-- ---------------------------------------------------------------------------
-- collab_outbox_events — reliable NATS event publishing via transactional outbox
-- Prefixed "collab_" to avoid collision in shared tenant schema (LP-1).
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.collab_outbox_events (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    updated_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    aggregate_type      TEXT            NOT NULL
        CONSTRAINT chk_collab_outbox_aggregate_type_len CHECK (char_length(aggregate_type) <= 100),
    aggregate_id        UUID            NOT NULL,
    event_type          TEXT            NOT NULL
        CONSTRAINT chk_collab_outbox_event_type_len CHECK (char_length(event_type) <= 200),
    nats_subject        TEXT            NOT NULL,
    payload             JSONB           NOT NULL,
    idempotency_key     TEXT            NOT NULL
        CONSTRAINT chk_collab_outbox_idempotency_key_len CHECK (char_length(idempotency_key) <= 255),
    published           BOOLEAN         NOT NULL DEFAULT false,
    published_at        TIMESTAMPTZ,
    attempt_count       INTEGER         NOT NULL DEFAULT 0,
    last_error          TEXT,

    CONSTRAINT pk_collab_outbox_events PRIMARY KEY (id),
    CONSTRAINT collab_outbox_events_idempotency_key_unique UNIQUE (idempotency_key)
);

COMMENT ON TABLE :schema.collab_outbox_events IS
    'Transactional outbox for incident-collab-service NATS publishing. Prefixed collab_ to prevent collisions.';
