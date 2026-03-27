-- [traces-to: migration]
-- =============================================================================
-- incident-collab-service — Migration 000003: Indexes
-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb
--
-- All indexes use CREATE INDEX CONCURRENTLY — MUST run OUTSIDE transaction blocks.
-- All indexes include WHERE is_deleted = false partial filter where applicable.
-- golang-migrate tracking: x-migrations-table=schema_migrations_incident_collab
-- =============================================================================

-- ---------------------------------------------------------------------------
-- conversation_entries indexes
-- ---------------------------------------------------------------------------

-- Primary access: all entries for an incident in chronological order
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_conversation_entries_incident_created
    ON :schema.conversation_entries (incident_id, created_at ASC)
    WHERE is_deleted = false;

-- Agent-authored entries filter
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_conversation_entries_author
    ON :schema.conversation_entries (author_id, created_at DESC)
    WHERE is_deleted = false;

-- Visibility filter (requester-visible: public only)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_conversation_entries_incident_visibility
    ON :schema.conversation_entries (incident_id, visibility)
    WHERE is_deleted = false;

-- ---------------------------------------------------------------------------
-- worklog_entries indexes
-- ---------------------------------------------------------------------------

-- All worklogs for an incident (total calculation via SUM)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_worklog_entries_incident_deleted
    ON :schema.worklog_entries (incident_id)
    WHERE is_deleted = false;

-- Agent's worklog history
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_worklog_entries_agent_date
    ON :schema.worklog_entries (agent_id, logged_date DESC)
    WHERE is_deleted = false;

-- ---------------------------------------------------------------------------
-- watchers indexes
-- ---------------------------------------------------------------------------

-- All watchers for an incident (notification fan-out)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_watchers_incident_deleted
    ON :schema.watchers (incident_id)
    WHERE is_deleted = false;

-- User's watched incidents (self-watch list)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_watchers_user_deleted
    ON :schema.watchers (user_id)
    WHERE is_deleted = false;

-- ---------------------------------------------------------------------------
-- incident_tasks indexes
-- ---------------------------------------------------------------------------

-- All tasks for an incident
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incident_tasks_incident_deleted
    ON :schema.incident_tasks (incident_id)
    WHERE is_deleted = false;

-- Assignee task list
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incident_tasks_assignee_status
    ON :schema.incident_tasks (assignee_id, status)
    WHERE assignee_id IS NOT NULL AND is_deleted = false;

-- Overdue tasks (due_date < now and not completed)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incident_tasks_due_date_status
    ON :schema.incident_tasks (due_date ASC, status)
    WHERE due_date IS NOT NULL AND status != 'completed' AND is_deleted = false;

-- ---------------------------------------------------------------------------
-- collab_outbox_events indexes
-- ---------------------------------------------------------------------------

-- Unpublished events polling
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_collab_outbox_unpublished
    ON :schema.collab_outbox_events (created_at ASC)
    WHERE published = false AND is_deleted = false;

-- Published events cleanup
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_collab_outbox_published_at
    ON :schema.collab_outbox_events (published_at)
    WHERE published = true;
