-- Migration: 000006_seed_email_templates
-- Database: motadata_notification (tenant schema :schema)
-- Description: Seed default system email templates
-- Migration tracking: x-migrations-table=schema_migrations_notification

DO $$
DECLARE
    v_system_id UUID := '00000000-0000-0000-0000-000000000001'::UUID;
BEGIN
    INSERT INTO :schema.email_templates (name, category, event_type, subject_template, body_template, status, is_seed, created_by, updated_by)
    VALUES
    (
        'Password Reset',
        'password_reset',
        'tenant.{tid}.identity.user.event.password_reset_requested',
        'Reset your password',
        'Hello {{.FirstName}},

You requested a password reset. Click the link below to reset your password:

{{.ResetURL}}

This link expires in 24 hours. If you did not request this reset, you can safely ignore this email.

Regards,
{{.AccountName}} Support Team',
        'Active',
        true,
        v_system_id,
        v_system_id
    ),
    (
        'Incident Status Changed - Watcher Notification',
        'watcher',
        'tenant.{tid}.incident.watcher.event.notification_requested',
        'Incident #{{.IncidentID}} status changed: {{.NewStatus}}',
        'Hello {{.FirstName}},

An incident you are watching has been updated.

Incident: #{{.IncidentID}} - {{.IncidentTitle}}
Status: {{.OldStatus}} → {{.NewStatus}}
Updated by: {{.ActorName}}

View incident: {{.IncidentURL}}

Regards,
{{.AccountName}} Support Team',
        'Active',
        true,
        v_system_id,
        v_system_id
    ),
    (
        'SLA Escalation Triggered',
        'escalation',
        'tenant.{tid}.sla.timer.event.escalation_triggered',
        'SLA Escalation: Incident #{{.IncidentID}} requires attention',
        'Hello {{.FirstName}},

An incident has triggered an SLA escalation rule.

Incident: #{{.IncidentID}} - {{.IncidentTitle}}
Priority: {{.Priority}}
SLA Status: {{.SLAStatus}}
Escalation Level: {{.EscalationLevel}}

View incident: {{.IncidentURL}}

Regards,
{{.AccountName}} Support Team',
        'Active',
        true,
        v_system_id,
        v_system_id
    )
    ON CONFLICT DO NOTHING;
END $$;
