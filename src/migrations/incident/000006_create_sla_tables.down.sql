-- Reverse of 000006_create_sla_tables

DROP TABLE IF EXISTS :schema.sla_timers CASCADE;
DROP TABLE IF EXISTS :schema.escalation_levels CASCADE;
DROP TABLE IF EXISTS :schema.escalation_rules CASCADE;
DROP TABLE IF EXISTS :schema.sla_targets CASCADE;
DROP TABLE IF EXISTS :schema.sla_policies CASCADE;
DROP TABLE IF EXISTS :schema.holidays CASCADE;
DROP TABLE IF EXISTS :schema.business_hours_schedules CASCADE;
