-- [traces-to: migration]
-- =============================================================================
-- incident-sla-service — Migration 000002: Schedule and policy tables
-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb
--
-- Creates: business_hours_schedules, holidays, sla_targets_config
-- Schema-per-tenant: all DDL uses :schema placeholder.
-- golang-migrate tracking: x-migrations-table=schema_migrations_incident_sla
-- =============================================================================

-- ---------------------------------------------------------------------------
-- business_hours_schedules — working-day/time schedules for SLA calculation
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.business_hours_schedules (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    name                TEXT            NOT NULL
        CONSTRAINT chk_bh_schedules_name_len CHECK (char_length(name) <= 200),
    description         TEXT            NOT NULL DEFAULT '',
    timezone            TEXT            NOT NULL DEFAULT 'UTC',
    working_hours       JSONB           NOT NULL DEFAULT '[]'::jsonb,
    is_default          BOOLEAN         NOT NULL DEFAULT false,

    CONSTRAINT pk_business_hours_schedules PRIMARY KEY (id),
    CONSTRAINT chk_bh_schedules_timezone_not_empty CHECK (timezone <> ''),
    CONSTRAINT chk_bh_schedules_timezone_len CHECK (char_length(timezone) <= 100)
);

COMMENT ON TABLE :schema.business_hours_schedules IS
    'Business hours schedules. working_hours JSONB: [{day:0-6, start:"HH:MM", end:"HH:MM"}].';
COMMENT ON COLUMN :schema.business_hours_schedules.timezone IS
    'IANA timezone name (e.g. Asia/Kolkata). SLA elapsed time calculated in this timezone.';
COMMENT ON COLUMN :schema.business_hours_schedules.working_hours IS
    'Array of {day: 0-6, start: "HH:MM", end: "HH:MM"}. day 0=Sunday, 6=Saturday.';

-- ---------------------------------------------------------------------------
-- holidays — holiday dates per business hours schedule
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.holidays (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    schedule_id         UUID            NOT NULL,
    name                TEXT            NOT NULL
        CONSTRAINT chk_holidays_name_len CHECK (char_length(name) <= 200),
    holiday_date        DATE            NOT NULL,
    is_recurring        BOOLEAN         NOT NULL DEFAULT false,

    CONSTRAINT pk_holidays PRIMARY KEY (id),
    CONSTRAINT holidays_schedule_date_unique UNIQUE (schedule_id, holiday_date)
);

COMMENT ON TABLE :schema.holidays IS
    'Holiday dates per schedule. is_recurring: annual holidays (match month+day, any year).';
COMMENT ON COLUMN :schema.holidays.schedule_id IS
    'Ref to business_hours_schedules.id. App-layer FK enforcement.';
COMMENT ON COLUMN :schema.holidays.is_recurring IS
    'If true, recurs annually on the same month+day. SLA calculator matches any year.';

-- ---------------------------------------------------------------------------
-- sla_targets_config — admin-configured SLA targets per priority (policy rows)
-- Changes apply to new incidents only (INV-13). Per-incident state in sla_timers.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS :schema.sla_targets_config (
    id                  UUID            NOT NULL DEFAULT gen_random_uuid(),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
    created_by          UUID            NOT NULL,
    updated_by          UUID            NOT NULL,
    is_deleted          BOOLEAN         NOT NULL DEFAULT false,
    deleted_at          TIMESTAMPTZ,
    version             INTEGER         NOT NULL DEFAULT 1,

    priority            TEXT            NOT NULL,
    sla_type            TEXT            NOT NULL,
    target_seconds      INTEGER         NOT NULL,
    schedule_id         UUID,
    is_active           BOOLEAN         NOT NULL DEFAULT true,

    CONSTRAINT pk_sla_targets_config PRIMARY KEY (id),
    CONSTRAINT sla_targets_config_priority_type_unique UNIQUE (priority, sla_type),
    CONSTRAINT chk_sla_targets_config_priority CHECK (priority IN ('p1', 'p2', 'p3', 'p4')),
    CONSTRAINT chk_sla_targets_config_type CHECK (sla_type IN ('response', 'resolution')),
    CONSTRAINT chk_sla_targets_config_target_positive CHECK (target_seconds > 0)
);

COMMENT ON TABLE :schema.sla_targets_config IS
    'Admin-configured SLA policies per priority. Changes apply to new incidents only (INV-13). See sla_timers for per-incident snapshots.';
COMMENT ON COLUMN :schema.sla_targets_config.schedule_id IS
    'Ref to business_hours_schedules.id. NULL = 24x7 (no business hours restriction). App-layer FK enforcement.';
COMMENT ON COLUMN :schema.sla_targets_config.target_seconds IS
    'Target duration in seconds. e.g. 3600 = 1 hour response target for P1.';
