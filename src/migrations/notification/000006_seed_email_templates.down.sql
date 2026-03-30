-- Reverse of 000006_seed_email_templates

DELETE FROM :schema.email_templates WHERE is_seed = true;
