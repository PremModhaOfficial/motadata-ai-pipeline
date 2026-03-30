-- Migration: 000008_create_indexes
-- Database: motadata_incident (tenant schema :schema)
-- Description: All B-tree and GIN indexes for incident and SLA tables
-- Migration tracking: x-migrations-table=schema_migrations_incident
-- NOTE: All indexes use CONCURRENTLY — must run OUTSIDE transaction block

-- incidents indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_status_created_at
    ON :schema.incidents (status, created_at DESC) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_priority
    ON :schema.incidents (priority) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_category_id
    ON :schema.incidents (category_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_assignee_id
    ON :schema.incidents (assignee_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_group_id
    ON :schema.incidents (group_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_requester_id
    ON :schema.incidents (requester_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incidents_created_at
    ON :schema.incidents (created_at DESC) WHERE is_deleted = false;

-- audit_entries indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_audit_entries_incident_id
    ON :schema.audit_entries (incident_id, created_at DESC) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_audit_entries_entry_type
    ON :schema.audit_entries (entry_type) WHERE is_deleted = false;

-- entity_links indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_entity_links_source
    ON :schema.entity_links (source_type, source_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_entity_links_target
    ON :schema.entity_links (target_type, target_id) WHERE is_deleted = false;

-- categories indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_categories_parent_id
    ON :schema.categories (parent_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_categories_path
    ON :schema.categories (path text_pattern_ops) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_categories_status
    ON :schema.categories (status) WHERE is_deleted = false;

-- custom_field_definitions indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_cfd_sort_order
    ON :schema.custom_field_definitions (sort_order) WHERE is_deleted = false;

-- incident_custom_field_values indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_icfv_incident_id
    ON :schema.incident_custom_field_values (incident_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_icfv_field_id
    ON :schema.incident_custom_field_values (field_id) WHERE is_deleted = false;

-- conversation_entries indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_conv_incident_id_created_at
    ON :schema.conversation_entries (incident_id, created_at ASC) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_conv_entry_type
    ON :schema.conversation_entries (incident_id, entry_type) WHERE is_deleted = false;

-- worklog_entries indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_worklog_incident_id
    ON :schema.worklog_entries (incident_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_worklog_agent_id
    ON :schema.worklog_entries (agent_id) WHERE is_deleted = false;

-- watchlist_entries indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_watchlist_incident_id
    ON :schema.watchlist_entries (incident_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_watchlist_user_id
    ON :schema.watchlist_entries (user_id) WHERE is_deleted = false;

-- tasks indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tasks_incident_id
    ON :schema.tasks (incident_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tasks_assignee_id
    ON :schema.tasks (assignee_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tasks_status
    ON :schema.tasks (incident_id, status) WHERE is_deleted = false;

-- business_hours_schedules indexes (GIN on JSONB)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_bhs_working_days
    ON :schema.business_hours_schedules USING GIN (working_days) WHERE is_deleted = false;

-- holidays indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_holidays_schedule_id
    ON :schema.holidays (schedule_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_holidays_date
    ON :schema.holidays (date) WHERE is_deleted = false;

-- sla_targets indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sla_targets_policy_id
    ON :schema.sla_targets (policy_id) WHERE is_deleted = false;

-- escalation_levels indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_escalation_levels_rule_id
    ON :schema.escalation_levels (rule_id, level_order ASC) WHERE is_deleted = false;

-- sla_timers indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sla_timers_incident_id
    ON :schema.sla_timers (incident_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sla_timers_status_due
    ON :schema.sla_timers (status, resolution_due_at ASC) WHERE is_deleted = false;

-- outbox indexes
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incident_outbox_unpublished
    ON :schema.incident_outbox_events (created_at ASC) WHERE published_at IS NULL AND is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_incident_outbox_aggregate_id
    ON :schema.incident_outbox_events (aggregate_id) WHERE is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sla_outbox_unpublished
    ON :schema.sla_outbox_events (created_at ASC) WHERE published_at IS NULL AND is_deleted = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sla_outbox_aggregate_id
    ON :schema.sla_outbox_events (aggregate_id) WHERE is_deleted = false;
