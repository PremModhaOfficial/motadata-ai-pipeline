-- [traces-to: migration]
-- =============================================================================
-- DOWN: incident-sla-service — Migration 000003: Timer and escalation tables
-- =============================================================================

DROP TABLE IF EXISTS :schema.sla_outbox_events CASCADE;
DROP TABLE IF EXISTS :schema.escalation_executions CASCADE;
DROP TABLE IF EXISTS :schema.escalation_actions CASCADE;
DROP TABLE IF EXISTS :schema.escalation_levels CASCADE;
DROP TABLE IF EXISTS :schema.escalation_rules CASCADE;
DROP TABLE IF EXISTS :schema.sla_timers CASCADE;
