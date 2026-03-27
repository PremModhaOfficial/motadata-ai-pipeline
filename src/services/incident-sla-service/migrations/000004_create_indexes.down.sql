-- [traces-to: migration]
-- =============================================================================
-- DOWN: incident-sla-service — Migration 000004: Indexes
-- =============================================================================

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_sla_outbox_published_at;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_sla_outbox_unpublished;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_escalation_executions_incident;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_escalation_actions_level_sort;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_escalation_levels_rule_level;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_escalation_rules_priority_type_active;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_sla_timers_schedule;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_sla_timers_breached;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_sla_timers_incident;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_sla_timers_running_due;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_sla_targets_config_schedule;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_sla_targets_config_active;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_holidays_date;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_holidays_schedule_date;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_bh_schedules_default;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_bh_schedules_deleted;
