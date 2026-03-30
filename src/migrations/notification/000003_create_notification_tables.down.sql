-- Reverse of 000003_create_notification_tables

DROP TABLE IF EXISTS :schema.email_deliveries CASCADE;
DROP TABLE IF EXISTS :schema.email_templates CASCADE;
DROP TABLE IF EXISTS :schema.smtp_configurations CASCADE;
