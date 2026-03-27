-- [traces-to: migration]
-- =============================================================================
-- DOWN: incident-collab-service — Migration 000002: Collaboration tables
-- =============================================================================

DROP TABLE IF EXISTS :schema.collab_outbox_events CASCADE;
DROP TABLE IF EXISTS :schema.incident_tasks CASCADE;
DROP TABLE IF EXISTS :schema.watchers CASCADE;
DROP TABLE IF EXISTS :schema.worklog_entries CASCADE;
DROP TABLE IF EXISTS :schema.conversation_entries CASCADE;
