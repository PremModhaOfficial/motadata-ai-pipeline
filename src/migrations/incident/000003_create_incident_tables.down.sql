-- Reverse of 000003_create_incident_tables

DROP TABLE IF EXISTS :schema.entity_links CASCADE;
DROP TABLE IF EXISTS :schema.audit_entries CASCADE;
DROP TABLE IF EXISTS :schema.incidents CASCADE;
