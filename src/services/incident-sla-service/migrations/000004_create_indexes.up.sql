-- [traces-to: migration]
-- =============================================================================
-- incident-sla-service — Migration 000004: Indexes
-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb
--
-- All indexes use CREATE INDEX CONCURRENTLY — MUST run OUTSIDE transaction blocks.
-- All indexes include WHERE is_deleted = false partial filter where applicable.
-- golang-migrate tracking: x-migrations-table=schema_migrations_incident_sla
-- =============================================================================

-- ---------------------------------------------------------------------------
-- business_hours_schedules indexes
-- ---------------------------------------------------------------------------

-- Active schedules lookup
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_bh_schedules_deleted
    ON :schema.business_hours_schedules (is_deleted)
    WHERE is_deleted = false;

-- Default schedule lookup
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_bh_schedules_default
    ON :schema.business_hours_schedules (is_default)
    WHERE is_default = true AND is_deleted = false;

-- ---------------------------------------------------------------------------
-- holidays indexes
-- ---------------------------------------------------------------------------

-- All holidays for a schedule (SLA calculation)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_holidays_schedule_date
    ON :schema.holidays (schedule_id, holiday_date ASC)
    WHERE is_deleted = false;

-- Future holidays query
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_holidays_date
    ON :schema.holidays (holiday_date ASC)
    WHERE is_deleted = false;

-- ---------------------------------------------------------------------------
-- sla_targets_config indexes
-- ---------------------------------------------------------------------------

-- Active config lookup (for new incident creation)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sla_targets_config_active
    ON :schema.sla_targets_config (priority, sla_type)
    WHERE is_deleted = false AND is_active = true;

-- schedule_id reference index (no FK = no auto-index)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sla_targets_config_schedule
    ON :schema.sla_targets_config (schedule_id)
    WHERE schedule_id IS NOT NULL AND is_deleted = false;

-- ---------------------------------------------------------------------------
-- sla_timers indexes
-- ---------------------------------------------------------------------------

-- Active running timers (tick processor — most performance-critical query)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sla_timers_running_due
    ON :schema.sla_timers (due_at ASC)
    WHERE timer_status = 'running';

-- Per-incident SLA lookup (2 rows per incident max)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sla_timers_incident
    ON :schema.sla_timers (incident_id, sla_type)
    WHERE is_deleted = false;

-- Breached timers needing escalation
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sla_timers_breached
    ON :schema.sla_timers (breached_at DESC)
    WHERE timer_status = 'breached' AND is_deleted = false;

-- schedule_id reference index
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sla_timers_schedule
    ON :schema.sla_timers (schedule_id)
    WHERE schedule_id IS NOT NULL AND is_deleted = false;

-- ---------------------------------------------------------------------------
-- escalation_rules indexes
-- ---------------------------------------------------------------------------

-- Active rules for a priority + type (escalation evaluator query)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_escalation_rules_priority_type_active
    ON :schema.escalation_rules (priority, sla_type)
    WHERE is_deleted = false AND is_active = true;

-- ---------------------------------------------------------------------------
-- escalation_levels indexes
-- ---------------------------------------------------------------------------

-- All levels for a rule (ordered evaluation)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_escalation_levels_rule_level
    ON :schema.escalation_levels (rule_id, level_number ASC)
    WHERE is_deleted = false;

-- ---------------------------------------------------------------------------
-- escalation_actions indexes
-- ---------------------------------------------------------------------------

-- All actions for a level (sorted by sort_order)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_escalation_actions_level_sort
    ON :schema.escalation_actions (level_id, sort_order ASC)
    WHERE is_deleted = false;

-- ---------------------------------------------------------------------------
-- escalation_executions indexes
-- ---------------------------------------------------------------------------

-- Lookup by incident (show escalation history)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_escalation_executions_incident
    ON :schema.escalation_executions (incident_id, executed_at DESC)
    WHERE is_deleted = false;

-- ---------------------------------------------------------------------------
-- sla_outbox_events indexes
-- ---------------------------------------------------------------------------

-- Unpublished events polling
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sla_outbox_unpublished
    ON :schema.sla_outbox_events (created_at ASC)
    WHERE published = false AND is_deleted = false;

-- Published events cleanup
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sla_outbox_published_at
    ON :schema.sla_outbox_events (published_at)
    WHERE published = true;
