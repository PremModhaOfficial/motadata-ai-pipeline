-- [traces-to: migration]
-- =============================================================================
-- incident-sla-service — Migration 000003: Timer and escalation tables
-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb
--
-- Creates: sla_timers, escalation_rules, escalation_levels,
--          escalation_actions, escalation_executions, sla_outbox_events
-- Schema-per-tenant: all DDL uses :schema placeholder.
-- golang-migrate tracking: x-migrations-table=schema_migrations_incident_sla
-- =============================================================================

-- ---------------------------------------------------------------------------
-- sla_timers — per-incident per-type SLA timer state
-- Snapshot of target + real-time elapsed tracking.
-- Design: elapsed_seconds + last_started_at enables accurate pause/resume.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.sla_timers (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    updated_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    incident_id         UUID            NOT NULL,
    sla_type            TEXT            NOT NULL,

    -- Snapshot of policy at time of incident creation (INV-13)
    target_seconds      INTEGER         NOT NULL,
    schedule_id         UUID,
    priority            TEXT            NOT NULL,

    -- Timer state machine
    timer_status        TEXT            NOT NULL DEFAULT 'not_started',

    -- Elapsed time tracking (pause/resume model)
    -- Total elapsed = elapsed_seconds + (now() - last_started_at) when running
    elapsed_seconds     INTEGER         NOT NULL DEFAULT 0,
    last_started_at     TIMESTAMPTZ,
    started_at          TIMESTAMPTZ,
    paused_at           TIMESTAMPTZ,
    met_at              TIMESTAMPTZ,
    breached_at         TIMESTAMPTZ,

    -- Computed absolute deadline (accounting for business hours)
    due_at              TIMESTAMPTZ,

    -- Escalation tracking
    last_escalation_level INTEGER        NOT NULL DEFAULT 0,
    last_escalated_at   TIMESTAMPTZ,

    CONSTRAINT pk_sla_timers PRIMARY KEY (id),
    CONSTRAINT sla_timers_incident_type_unique UNIQUE (incident_id, sla_type),
    CONSTRAINT chk_sla_timers_type CHECK (sla_type IN ('response', 'resolution')),
    CONSTRAINT chk_sla_timers_status CHECK (
        timer_status IN ('not_started', 'running', 'paused', 'met', 'breached')
    ),
    CONSTRAINT chk_sla_timers_priority CHECK (priority IN ('p1', 'p2', 'p3', 'p4')),
    CONSTRAINT chk_sla_timers_elapsed_non_negative CHECK (elapsed_seconds >= 0)
);

COMMENT ON TABLE :schema.sla_timers IS
    'Per-incident SLA timer. elapsed_seconds + last_started_at for accurate pause/resume. due_at stored for efficient ordering.';
COMMENT ON COLUMN :schema.sla_timers.incident_id IS
    'Ref to incidents.id in incident-core-service. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.sla_timers.elapsed_seconds IS
    'Cumulative elapsed seconds (not including current running interval). Add (now()-last_started_at) to get total when running.';
COMMENT ON COLUMN :schema.sla_timers.due_at IS
    'Absolute deadline (business-hours-adjusted). Computed on start/resume. Used for SLA breach ordering.';
COMMENT ON COLUMN :schema.sla_timers.schedule_id IS
    'Snapshotted schedule at timer creation. Ref to business_hours_schedules.id. NULL = 24x7.';

-- ---------------------------------------------------------------------------
-- escalation_rules — per-priority escalation rule sets
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.escalation_rules (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    name                TEXT            NOT NULL
        CONSTRAINT chk_escalation_rules_name_len CHECK (char_length(name) <= 200),
    priority            TEXT            NOT NULL,
    sla_type            TEXT            NOT NULL,
    is_active           BOOLEAN         NOT NULL DEFAULT true,
    description         TEXT            NOT NULL DEFAULT '',

    CONSTRAINT pk_escalation_rules PRIMARY KEY (id),
    CONSTRAINT chk_escalation_rules_priority CHECK (priority IN ('p1', 'p2', 'p3', 'p4')),
    CONSTRAINT chk_escalation_rules_sla_type CHECK (sla_type IN ('response', 'resolution'))
);

COMMENT ON TABLE :schema.escalation_rules IS
    'Escalation rule sets per priority and SLA type. Each rule has multiple escalation levels.';

-- ---------------------------------------------------------------------------
-- escalation_levels — threshold definitions per rule
-- Multiple levels per rule (e.g. 80%, 100%, +30min post-breach).
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.escalation_levels (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    rule_id             UUID            NOT NULL,
    level_number        INTEGER         NOT NULL,
    threshold_type      TEXT            NOT NULL,
    threshold_value     INTEGER         NOT NULL,
    description         TEXT            NOT NULL DEFAULT '',

    CONSTRAINT pk_escalation_levels PRIMARY KEY (id),
    CONSTRAINT escalation_levels_rule_level_unique UNIQUE (rule_id, level_number),
    CONSTRAINT chk_escalation_levels_threshold_type CHECK (
        threshold_type IN ('percent_elapsed', 'minutes_after_breach')
    ),
    CONSTRAINT chk_escalation_levels_threshold_value_positive CHECK (threshold_value > 0)
);

COMMENT ON TABLE :schema.escalation_levels IS
    'Threshold definitions per escalation rule. Multiple levels per rule (e.g. 80%, 100%, +30min post-breach).';
COMMENT ON COLUMN :schema.escalation_levels.rule_id IS
    'Ref to escalation_rules.id. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.escalation_levels.threshold_type IS
    'percent_elapsed: % of target elapsed. minutes_after_breach: minutes after SLA breach.';

-- ---------------------------------------------------------------------------
-- escalation_actions — actions to execute per escalation level
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.escalation_actions (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    level_id            UUID            NOT NULL,
    action_type         TEXT            NOT NULL,
    action_config       JSONB           NOT NULL DEFAULT '{}'::jsonb,
    sort_order          INTEGER         NOT NULL DEFAULT 0,

    CONSTRAINT pk_escalation_actions PRIMARY KEY (id),
    CONSTRAINT chk_escalation_actions_action_type CHECK (
        action_type IN (
            'notify_user', 'notify_group',
            'reassign_agent', 'reassign_group',
            'change_field', 'change_status'
        )
    )
);

COMMENT ON TABLE :schema.escalation_actions IS
    'Actions per escalation level. action_config JSONB holds type-specific parameters.';
COMMENT ON COLUMN :schema.escalation_actions.level_id IS
    'Ref to escalation_levels.id. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.escalation_actions.action_config IS
    'Type-specific: {user_id}, {group_id}, {assignee_id}, {field_key, value}, {status}.';

-- ---------------------------------------------------------------------------
-- escalation_executions — idempotent tracking of executed escalation actions
-- Prevents duplicate execution on consecutive timer ticks.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.escalation_executions (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    updated_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    incident_id         UUID            NOT NULL,
    rule_id             UUID            NOT NULL,
    level_id            UUID            NOT NULL,
    executed_at         TIMESTAMPTZ     NOT NULL DEFAULT now(),
    action_results      JSONB           NOT NULL DEFAULT '[]'::jsonb,

    CONSTRAINT pk_escalation_executions PRIMARY KEY (id),
    CONSTRAINT escalation_executions_incident_rule_level_unique
        UNIQUE (incident_id, rule_id, level_id)
);

COMMENT ON TABLE :schema.escalation_executions IS
    'Tracks executed escalation actions per incident/rule/level for idempotency. Prevents re-execution on consecutive timer ticks.';
COMMENT ON COLUMN :schema.escalation_executions.incident_id IS
    'Ref to incidents.id in incident-core-service. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.escalation_executions.action_results IS
    'Array of {action_type, success, error} per executed action. For audit display.';

-- ---------------------------------------------------------------------------
-- sla_outbox_events — reliable NATS event publishing via transactional outbox
-- Prefixed "sla_" to avoid collision in shared tenant schema (LP-1).
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.sla_outbox_events (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    updated_by          UUID            NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    aggregate_type      TEXT            NOT NULL
        CONSTRAINT chk_sla_outbox_aggregate_type_len CHECK (char_length(aggregate_type) <= 100),
    aggregate_id        UUID            NOT NULL,
    event_type          TEXT            NOT NULL
        CONSTRAINT chk_sla_outbox_event_type_len CHECK (char_length(event_type) <= 200),
    nats_subject        TEXT            NOT NULL,
    payload             JSONB           NOT NULL,
    idempotency_key     TEXT            NOT NULL
        CONSTRAINT chk_sla_outbox_idempotency_key_len CHECK (char_length(idempotency_key) <= 255),
    published           BOOLEAN         NOT NULL DEFAULT false,
    published_at        TIMESTAMPTZ,
    attempt_count       INTEGER         NOT NULL DEFAULT 0,
    last_error          TEXT,

    CONSTRAINT pk_sla_outbox_events PRIMARY KEY (id),
    CONSTRAINT sla_outbox_events_idempotency_key_unique UNIQUE (idempotency_key)
);

COMMENT ON TABLE :schema.sla_outbox_events IS
    'Transactional outbox for incident-sla-service NATS publishing (SLA/escalation events). Prefixed sla_ to prevent collisions.';
