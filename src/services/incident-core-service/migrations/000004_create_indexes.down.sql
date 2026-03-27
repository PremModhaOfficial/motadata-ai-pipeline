-- [traces-to: migration]
-- =============================================================================
-- DOWN: incident-core-service — Migration 000004: Indexes
-- =============================================================================

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_core_outbox_published_at;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_core_outbox_unpublished;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_saved_filter_presets_owner_deleted;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incident_links_target_deleted;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incident_links_source_deleted;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_audit_entries_actor;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_audit_entries_event_type;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_audit_entries_incident_created;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incidents_title_fts;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incidents_tags_gin;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incidents_custom_fields_gin;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incidents_updated_at;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incidents_created_at_deleted;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incidents_sla_resolution_due;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incidents_category_deleted;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incidents_requester_deleted;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incidents_group_deleted;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incidents_assignee_deleted;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incidents_priority_deleted;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_incidents_status_deleted;
