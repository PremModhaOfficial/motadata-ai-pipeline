-- [traces-to: migration]
-- =============================================================================
-- incident-core-service — Migration 000004: Indexes
-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb
--
-- All indexes use CREATE INDEX CONCURRENTLY — MUST run OUTSIDE transaction blocks.
-- golang-migrate: set -x flag or use NO LOCK option. Runner must disable transactions
-- for this file via the golang-migrate "no transaction" directive.
-- All indexes include WHERE is_deleted = false partial filter where applicable.
-- golang-migrate tracking: x-migrations-table=schema_migrations_incident_core
-- =============================================================================

-- ---------------------------------------------------------------------------
-- incidents indexes
-- ---------------------------------------------------------------------------

-- Status + deleted (most common list filter)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_status_deleted
    ON :schema.incidents (status, created_at DESC)
    WHERE is_deleted = false;

-- Priority filter (Kanban view, SLA ordering)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_priority_deleted
    ON :schema.incidents (priority, created_at DESC)
    WHERE is_deleted = false;

-- Assignee filter (my incidents view)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_assignee_deleted
    ON :schema.incidents (assignee_id, created_at DESC)
    WHERE assignee_id IS NOT NULL AND is_deleted = false;

-- Group filter
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_group_deleted
    ON :schema.incidents (group_id, created_at DESC)
    WHERE group_id IS NOT NULL AND is_deleted = false;

-- Requester filter (portal view)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_requester_deleted
    ON :schema.incidents (requester_id, created_at DESC)
    WHERE requester_id IS NOT NULL AND is_deleted = false;

-- Category filter
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_category_deleted
    ON :schema.incidents (category_id, created_at DESC)
    WHERE category_id IS NOT NULL AND is_deleted = false;

-- SLA resolution due ordering (breach urgency list)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_sla_resolution_due
    ON :schema.incidents (sla_resolution_due_at ASC NULLS LAST)
    WHERE is_deleted = false;

-- Default list sort (created_at DESC)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_created_at_deleted
    ON :schema.incidents (created_at DESC)
    WHERE is_deleted = false;

-- Change-based sync (updated_at for WebSocket delta push)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_updated_at
    ON :schema.incidents (updated_at DESC);

-- GIN index for custom_field_values JSONB filtering
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_custom_fields_gin
    ON :schema.incidents USING GIN (custom_field_values)
    WHERE is_deleted = false;

-- GIN index for tags array filtering
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_tags_gin
    ON :schema.incidents USING GIN (tags)
    WHERE is_deleted = false;

-- Full-text search on title
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_title_fts
    ON :schema.incidents USING GIN (to_tsvector('english', title))
    WHERE is_deleted = false;

-- ---------------------------------------------------------------------------
-- audit_entries indexes
-- ---------------------------------------------------------------------------

-- Per-incident audit query (most common)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_audit_entries_incident_created
    ON :schema.audit_entries (incident_id, created_at DESC);

-- Event type filter (SLA events, status changes)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_audit_entries_event_type
    ON :schema.audit_entries (event_type, created_at DESC);

-- Actor lookup
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_audit_entries_actor
    ON :schema.audit_entries (actor_id, created_at DESC);

-- ---------------------------------------------------------------------------
-- incident_links indexes
-- ---------------------------------------------------------------------------

-- All links for an incident (source direction)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incident_links_source_deleted
    ON :schema.incident_links (source_id)
    WHERE is_deleted = false;

-- All links for an incident (target direction)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incident_links_target_deleted
    ON :schema.incident_links (target_id, target_type)
    WHERE is_deleted = false;

-- ---------------------------------------------------------------------------
-- saved_filter_presets indexes
-- ---------------------------------------------------------------------------

-- Agent's own presets
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_saved_filter_presets_owner_deleted
    ON :schema.saved_filter_presets (owner_id)
    WHERE is_deleted = false;

-- ---------------------------------------------------------------------------
-- core_outbox_events indexes
-- ---------------------------------------------------------------------------

-- Unpublished events polling (outbox publisher worker)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_core_outbox_unpublished
    ON :schema.core_outbox_events (created_at ASC)
    WHERE published = false AND is_deleted = false;

-- Published events cleanup
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_core_outbox_published_at
    ON :schema.core_outbox_events (published_at)
    WHERE published = true;
