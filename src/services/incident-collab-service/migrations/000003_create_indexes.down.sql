-- [traces-to: migration]
-- =============================================================================
-- DOWN: incident-collab-service — Migration 000003: Indexes
-- =============================================================================

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_collab_outbox_published_at;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_collab_outbox_unpublished;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incident_tasks_due_date_status;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incident_tasks_assignee_status;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incident_tasks_incident_deleted;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_watchers_user_deleted;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_watchers_incident_deleted;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_worklog_entries_agent_date;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_worklog_entries_incident_deleted;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_conversation_entries_incident_visibility;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_conversation_entries_author;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_conversation_entries_incident_created;
