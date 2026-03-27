-- [traces-to: migration]
-- =============================================================================
-- DOWN: incident-config-service — Migration 000003: Indexes
-- =============================================================================

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_config_outbox_published_at;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_config_outbox_unpublished;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_dropdown_options_field_deleted;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_custom_field_defs_visibility;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_custom_field_defs_deleted_sort;

DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_categories_parent_id;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_categories_archived;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_categories_path;
DROP INDEX CONCURRENTLY IF EXISTS :schema.idx_categories_parent_deleted;
