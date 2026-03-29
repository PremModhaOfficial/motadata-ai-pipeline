-- Migration: 000005_create_indexes
-- Database: motadata_notification (tenant schema :schema)
-- Description: All B-tree indexes for notification tables
-- Migration tracking: x-migrations-table=schema_migrations_notification
-- NOTE: All indexes use CONCURRENTLY — must run OUTSIDE transaction block

-- email_templates indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_email_templates_category
    ON :schema.email_templates (category) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_email_templates_event_type
    ON :schema.email_templates (event_type) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_email_templates_status
    ON :schema.email_templates (status) WHERE is_deleted = false;

-- email_deliveries indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_email_deliveries_status_created_at
    ON :schema.email_deliveries (status, created_at ASC) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_email_deliveries_template_id
    ON :schema.email_deliveries (template_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_email_deliveries_recipient
    ON :schema.email_deliveries (recipient_address) WHERE is_deleted = false;

-- notif_outbox_events indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_notif_outbox_unpublished
    ON :schema.notif_outbox_events (created_at ASC) WHERE published_at IS NULL AND is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_notif_outbox_aggregate_id
    ON :schema.notif_outbox_events (aggregate_id) WHERE is_deleted = false;
