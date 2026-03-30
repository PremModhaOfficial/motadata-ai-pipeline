-- Reverse of 000007_create_outbox_tables

DROP TABLE IF EXISTS :schema.sla_outbox_events CASCADE;
DROP TABLE IF EXISTS :schema.incident_outbox_events CASCADE;
