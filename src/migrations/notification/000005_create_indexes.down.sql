-- Reverse of 000005_create_indexes

DROP INDEX IF EXISTS :schema.idx_notif_outbox_aggregate_id;
DROP INDEX IF EXISTS :schema.idx_notif_outbox_unpublished;
DROP INDEX IF EXISTS :schema.idx_email_deliveries_recipient;
DROP INDEX IF EXISTS :schema.idx_email_deliveries_template_id;
DROP INDEX IF EXISTS :schema.idx_email_deliveries_status_created_at;
DROP INDEX IF EXISTS :schema.idx_email_templates_status;
DROP INDEX IF EXISTS :schema.idx_email_templates_event_type;
DROP INDEX IF EXISTS :schema.idx_email_templates_category;
