// Package domain provides domain event types for the incident service.
// [traces-to: US-INC-01.1.01, US-INC-01.1.03, US-INC-01.1.04, US-INC-01.1.07]
// [traces-to: US-INC-02.1.01, US-INC-02.1.02, US-INC-02.1.03]
// [traces-to: US-INC-02.2.01, US-INC-02.2.02, US-INC-02.2.03]
// [traces-to: US-INC-03.1.01, US-INC-03.1.02, US-INC-03.1.03]
package domain

// IncidentCreatedEvent is emitted when an incident is created.
type IncidentCreatedEvent struct {
	IncidentID  string `msgpack:"incident_id"`
	TenantID    string `msgpack:"tenant_id"`
	Subject     string `msgpack:"subject"`
	Priority    string `msgpack:"priority"`
	CategoryID  string `msgpack:"category_id"`
	RequesterID string `msgpack:"requester_id"`
	AssigneeID  string `msgpack:"assignee_id"`
}

// IncidentUpdatedEvent is emitted when an incident is updated.
type IncidentUpdatedEvent struct {
	IncidentID    string   `msgpack:"incident_id"`
	TenantID      string   `msgpack:"tenant_id"`
	ChangedFields []string `msgpack:"changed_fields"`
}

// IncidentStatusChangedEvent is emitted when incident status changes.
type IncidentStatusChangedEvent struct {
	IncidentID string `msgpack:"incident_id"`
	TenantID   string `msgpack:"tenant_id"`
	OldStatus  string `msgpack:"old_status"`
	NewStatus  string `msgpack:"new_status"`
	Priority   string `msgpack:"priority"`
}

// IncidentAssignedEvent is emitted when an incident is assigned.
type IncidentAssignedEvent struct {
	IncidentID   string `msgpack:"incident_id"`
	TenantID     string `msgpack:"tenant_id"`
	AssigneeID   string `msgpack:"assignee_id"`
	AssigneeType string `msgpack:"assignee_type"`
	OldAssignee  string `msgpack:"old_assignee"`
}

// IncidentResolvedEvent is emitted when an incident is resolved.
type IncidentResolvedEvent struct {
	IncidentID string `msgpack:"incident_id"`
	TenantID   string `msgpack:"tenant_id"`
	Priority   string `msgpack:"priority"`
}

// CategoryCreatedEvent is emitted when a category is created.
type CategoryCreatedEvent struct {
	CategoryID string `msgpack:"category_id"`
	TenantID   string `msgpack:"tenant_id"`
	Name       string `msgpack:"name"`
	ParentID   string `msgpack:"parent_id"`
}

// CategoryUpdatedEvent is emitted when a category is updated.
type CategoryUpdatedEvent struct {
	CategoryID string `msgpack:"category_id"`
	TenantID   string `msgpack:"tenant_id"`
}

// CategoryDeletedEvent is emitted when a category is deleted.
type CategoryDeletedEvent struct {
	CategoryID string `msgpack:"category_id"`
	TenantID   string `msgpack:"tenant_id"`
}

// CustomFieldCreatedEvent is emitted when a custom field is created.
type CustomFieldCreatedEvent struct {
	FieldID   string `msgpack:"field_id"`
	TenantID  string `msgpack:"tenant_id"`
	Name      string `msgpack:"name"`
	FieldType string `msgpack:"field_type"`
}

// CustomFieldUpdatedEvent is emitted when a custom field is updated.
type CustomFieldUpdatedEvent struct {
	FieldID  string `msgpack:"field_id"`
	TenantID string `msgpack:"tenant_id"`
}

// CustomFieldDeletedEvent is emitted when a custom field is soft-deleted.
type CustomFieldDeletedEvent struct {
	FieldID  string `msgpack:"field_id"`
	TenantID string `msgpack:"tenant_id"`
}

// WatcherNotificationRequestedEvent is emitted to notify watchers.
type WatcherNotificationRequestedEvent struct {
	IncidentID string   `msgpack:"incident_id"`
	TenantID   string   `msgpack:"tenant_id"`
	WatcherIDs []string `msgpack:"watcher_ids"`
	Action     string   `msgpack:"action"`
}
