-- Migration: 000006_create_sla_tables
-- Database: motadata_incident (tenant schema :schema)
-- Description: SLA tables: policies, targets, business hours, holidays, escalation rules, escalation levels, SLA timers
-- Migration tracking: x-migrations-table=schema_migrations_incident
-- NOTE: sla-service and incident-service share motadata_incident database

CREATE TABLE IF NOT EXISTS :schema.business_hours_schedules (
    id           UUID NOT NULL DEFAULT gen_random_uuid(),
    name         TEXT NOT NULL
        CONSTRAINT chk_bhs_name_len CHECK (char_length(name) <= 200),
    working_days JSONB NOT NULL DEFAULT '[]'::JSONB,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by   UUID NOT NULL,
    updated_by   UUID NOT NULL,
    is_deleted   BOOLEAN NOT NULL DEFAULT false,
    deleted_at   TIMESTAMPTZ,
    version      INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_business_hours_schedules PRIMARY KEY (id)
);

COMMENT ON TABLE :schema.business_hours_schedules IS 'Business hours schedules for SLA calculations. working_days is JSONB array of {day:int, start:string, end:string}.';
COMMENT ON COLUMN :schema.business_hours_schedules.working_days IS 'Array of {day: 0-6 (Sun-Sat), start: "HH:MM", end: "HH:MM"}';
COMMENT ON COLUMN :schema.business_hours_schedules.version IS 'Optimistic locking version counter';

CREATE TABLE IF NOT EXISTS :schema.holidays (
    id          UUID NOT NULL DEFAULT gen_random_uuid(),
    schedule_id UUID NOT NULL,
    date        TIMESTAMPTZ NOT NULL,
    name        TEXT NOT NULL
        CONSTRAINT chk_holidays_name_len CHECK (char_length(name) <= 200),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by  UUID NOT NULL,
    updated_by  UUID NOT NULL,
    is_deleted  BOOLEAN NOT NULL DEFAULT false,
    deleted_at  TIMESTAMPTZ,
    version     INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_holidays PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.holidays IS 'Holiday dates for business hours schedules. Dates excluded from SLA business hour calculations.';
COMMENT ON COLUMN :schema.holidays.schedule_id IS 'References business_hours_schedules.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.holidays.date IS 'Holiday date stored as TIMESTAMPTZ (truncated to day at app layer)';
COMMENT ON COLUMN :schema.holidays.version IS 'Optimistic locking version counter (DD-DBA-001 fix)';

CREATE TABLE IF NOT EXISTS :schema.sla_policies (
    id            UUID NOT NULL DEFAULT gen_random_uuid(),
    schedule_type TEXT NOT NULL DEFAULT '24x7'
        CONSTRAINT chk_sla_policies_schedule_type CHECK (schedule_type IN ('24x7', 'BusinessHours')),
    schedule_id   UUID,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by    UUID NOT NULL,
    updated_by    UUID NOT NULL,
    is_deleted    BOOLEAN NOT NULL DEFAULT false,
    deleted_at    TIMESTAMPTZ,
    version       INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_sla_policies PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.sla_policies IS 'Tenant SLA policy. One row per tenant schema. schedule_id references business_hours_schedules when schedule_type=BusinessHours.';
COMMENT ON COLUMN :schema.sla_policies.schedule_type IS '24x7 (always open) | BusinessHours (uses schedule_id)';
COMMENT ON COLUMN :schema.sla_policies.schedule_id IS 'References business_hours_schedules.id. NULL when schedule_type=24x7 — DAL enforces';
COMMENT ON COLUMN :schema.sla_policies.version IS 'Optimistic locking version counter';

CREATE TABLE IF NOT EXISTS :schema.sla_targets (
    id                 UUID NOT NULL DEFAULT gen_random_uuid(),
    policy_id          UUID NOT NULL,
    priority           TEXT NOT NULL
        CONSTRAINT chk_sla_targets_priority CHECK (priority IN ('P1', 'P2', 'P3', 'P4')),
    response_minutes   INTEGER NOT NULL
        CONSTRAINT chk_sla_targets_response_minutes CHECK (response_minutes > 0),
    resolution_minutes INTEGER NOT NULL
        CONSTRAINT chk_sla_targets_resolution_minutes CHECK (resolution_minutes > 0),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by         UUID NOT NULL,
    updated_by         UUID NOT NULL,
    is_deleted         BOOLEAN NOT NULL DEFAULT false,
    deleted_at         TIMESTAMPTZ,
    version            INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_sla_targets PRIMARY KEY (id),
    CONSTRAINT uq_sla_targets_policy_priority UNIQUE (policy_id, priority)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.sla_targets IS 'SLA targets per priority level. Applied to NEW incidents only — existing incidents keep original targets.';
COMMENT ON COLUMN :schema.sla_targets.policy_id IS 'References sla_policies.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.sla_targets.priority IS 'P1 | P2 | P3 | P4 — must match incidents.priority values';
COMMENT ON COLUMN :schema.sla_targets.response_minutes IS 'Minutes until first response (business hours if schedule_type=BusinessHours)';
COMMENT ON COLUMN :schema.sla_targets.resolution_minutes IS 'Minutes until resolution (business hours if schedule_type=BusinessHours)';

CREATE TABLE IF NOT EXISTS :schema.escalation_rules (
    id         UUID NOT NULL DEFAULT gen_random_uuid(),
    priority   TEXT NOT NULL
        CONSTRAINT chk_escalation_rules_priority CHECK (priority IN ('P1', 'P2', 'P3', 'P4')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    deleted_at TIMESTAMPTZ,
    version    INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_escalation_rules PRIMARY KEY (id)
);

COMMENT ON TABLE :schema.escalation_rules IS 'Escalation rule set per priority. Levels define threshold-based actions (notify, reassign, change_field).';
COMMENT ON COLUMN :schema.escalation_rules.priority IS 'P1 | P2 | P3 | P4 — one rule per priority level';
COMMENT ON COLUMN :schema.escalation_rules.version IS 'Optimistic locking version counter';

CREATE TABLE IF NOT EXISTS :schema.escalation_levels (
    id             UUID NOT NULL DEFAULT gen_random_uuid(),
    rule_id        UUID NOT NULL,
    level_order    INTEGER NOT NULL
        CONSTRAINT chk_escalation_levels_level_order CHECK (level_order > 0),
    threshold_type TEXT NOT NULL
        CONSTRAINT chk_escalation_levels_threshold_type_len CHECK (char_length(threshold_type) <= 50),
    action_type    TEXT NOT NULL
        CONSTRAINT chk_escalation_levels_action_type CHECK (action_type IN ('notify', 'reassign', 'change_field')),
    action_target  TEXT NOT NULL
        CONSTRAINT chk_escalation_levels_action_target_len CHECK (char_length(action_target) <= 1000),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by     UUID NOT NULL,
    updated_by     UUID NOT NULL,
    is_deleted     BOOLEAN NOT NULL DEFAULT false,
    deleted_at     TIMESTAMPTZ,
    version        INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_escalation_levels PRIMARY KEY (id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.escalation_levels IS 'Individual escalation levels within a rule. Ordered by level_order ascending.';
COMMENT ON COLUMN :schema.escalation_levels.rule_id IS 'References escalation_rules.id — DAL enforces referential integrity';
COMMENT ON COLUMN :schema.escalation_levels.threshold_type IS 'Percentage threshold (e.g. "75%", "100%") of SLA time elapsed';
COMMENT ON COLUMN :schema.escalation_levels.action_type IS 'notify | reassign | change_field';
COMMENT ON COLUMN :schema.escalation_levels.action_target IS 'user_id, group_id, or JSON for field change action';

CREATE TABLE IF NOT EXISTS :schema.sla_timers (
    id                   UUID NOT NULL DEFAULT gen_random_uuid(),
    incident_id          UUID NOT NULL,
    policy_id            UUID NOT NULL,
    target_id            UUID NOT NULL,
    response_due_at      TIMESTAMPTZ NOT NULL,
    resolution_due_at    TIMESTAMPTZ NOT NULL,
    responded_at         TIMESTAMPTZ,
    paused_at            TIMESTAMPTZ,
    resumed_at           TIMESTAMPTZ,
    elapsed_seconds      INTEGER NOT NULL DEFAULT 0,
    status               TEXT NOT NULL DEFAULT 'running'
        CONSTRAINT chk_sla_timers_status CHECK (status IN ('running', 'paused', 'breached', 'met')),
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by           UUID NOT NULL,
    updated_by           UUID NOT NULL,
    is_deleted           BOOLEAN NOT NULL DEFAULT false,
    deleted_at           TIMESTAMPTZ,
    version              INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT pk_sla_timers PRIMARY KEY (id),
    CONSTRAINT uq_sla_timers_incident UNIQUE (incident_id)
    -- NO FOREIGN KEY constraints
);

COMMENT ON TABLE :schema.sla_timers IS 'Active SLA timer per incident. Created on incident.created event with snapshot of current SLA targets (US-INC-05.1.06).';
COMMENT ON COLUMN :schema.sla_timers.incident_id IS 'References incidents.id. One timer per incident — DAL enforces';
COMMENT ON COLUMN :schema.sla_timers.policy_id IS 'Snapshot of sla_policies.id at incident creation time — immutable';
COMMENT ON COLUMN :schema.sla_timers.target_id IS 'Snapshot of sla_targets.id at incident creation time — immutable';
COMMENT ON COLUMN :schema.sla_timers.elapsed_seconds IS 'Cumulative elapsed seconds during paused periods for accurate remaining time';
COMMENT ON COLUMN :schema.sla_timers.status IS 'running | paused | breached | met';
COMMENT ON COLUMN :schema.sla_timers.version IS 'Optimistic locking version counter';
