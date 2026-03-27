-- [traces-to: migration]
-- =============================================================================
-- incident-config-service — Migration 000003: Indexes
-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb
--
-- All indexes use CREATE INDEX CONCURRENTLY — MUST run OUTSIDE transaction blocks.
-- All indexes include WHERE is_deleted = false partial filter where applicable.
-- golang-migrate tracking: x-migrations-table=schema_migrations_incident_config
-- =============================================================================

-- ---------------------------------------------------------------------------
-- categories indexes
-- ---------------------------------------------------------------------------

-- Root nodes and top-level navigation (sibling ordering)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_categories_parent_deleted
    ON :schema.categories (parent_id, sort_order)
    WHERE is_deleted = false AND is_archived = false;

-- Subtree queries by path prefix (LIKE query support)
-- text_pattern_ops enables LIKE prefix scans efficiently
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_categories_path
    ON :schema.categories (path text_pattern_ops)
    WHERE is_deleted = false;

-- Archived categories (Admin management view)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_categories_archived
    ON :schema.categories (is_archived, created_at DESC)
    WHERE is_deleted = false;

-- parent_id reference index (no FK = no auto-index)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_categories_parent_id
    ON :schema.categories (parent_id)
    WHERE is_deleted = false;

-- ---------------------------------------------------------------------------
-- custom_field_definitions indexes
-- ---------------------------------------------------------------------------

-- Active fields for form rendering (sort_order ASC for ordered display)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_custom_field_defs_deleted_sort
    ON :schema.custom_field_definitions (sort_order ASC)
    WHERE is_deleted = false;

-- Visibility filter (agent-only vs. requester-visible)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_custom_field_defs_visibility
    ON :schema.custom_field_definitions (visibility)
    WHERE is_deleted = false;

-- ---------------------------------------------------------------------------
-- dropdown_options indexes
-- ---------------------------------------------------------------------------

-- All active options for a field (form rendering, sorted)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dropdown_options_field_deleted
    ON :schema.dropdown_options (field_id, sort_order ASC)
    WHERE is_deleted = false;

-- ---------------------------------------------------------------------------
-- config_outbox_events indexes
-- ---------------------------------------------------------------------------

-- Unpublished events polling
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_config_outbox_unpublished
    ON :schema.config_outbox_events (created_at ASC)
    WHERE published = false AND is_deleted = false;

-- Published events cleanup
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_config_outbox_published_at
    ON :schema.config_outbox_events (published_at)
    WHERE published = true;
