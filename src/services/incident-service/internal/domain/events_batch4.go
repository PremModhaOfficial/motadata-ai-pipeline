// Package domain provides domain event types for Batch 4 stories.
// [traces-to: US-INC-04.1.01, US-INC-04.2.01, US-INC-04.3.01, US-INC-04.3.04]
// [traces-to: US-INC-04.3.05, US-INC-04.3.06, US-INC-04.4.01, US-INC-04.4.04]
// [traces-to: US-INC-01.2.01, US-INC-01.2.04, US-INC-01.2.05]
// [traces-to: US-INC-01.5.01, US-INC-01.5.04]
package domain

// ConversationAddedEvent is emitted when a conversation entry is added.
type ConversationAddedEvent struct {
	EntryID    string `msgpack:"entry_id"`
	IncidentID string `msgpack:"incident_id"`
	TenantID   string `msgpack:"tenant_id"`
	AuthorID   string `msgpack:"author_id"`
	IsPrivate  bool   `msgpack:"is_private"`
}

// WorklogAddedEvent is emitted when a worklog entry is added.
type WorklogAddedEvent struct {
	EntryID      string `msgpack:"entry_id"`
	IncidentID   string `msgpack:"incident_id"`
	TenantID     string `msgpack:"tenant_id"`
	TechnicianID string `msgpack:"technician_id"`
	TimeSpent    int    `msgpack:"time_spent"`
}

// WatcherAddedEvent is emitted when a watcher is added to an incident.
type WatcherAddedEvent struct {
	IncidentID string `msgpack:"incident_id"`
	TenantID   string `msgpack:"tenant_id"`
	UserID     string `msgpack:"user_id"`
}

// WatcherRemovedEvent is emitted when a watcher is removed from an incident.
type WatcherRemovedEvent struct {
	IncidentID string `msgpack:"incident_id"`
	TenantID   string `msgpack:"tenant_id"`
	UserID     string `msgpack:"user_id"`
}

// TaskCreatedEvent is emitted when a task is created.
type TaskCreatedEvent struct {
	TaskID     string `msgpack:"task_id"`
	IncidentID string `msgpack:"incident_id"`
	TenantID   string `msgpack:"tenant_id"`
	Title      string `msgpack:"title"`
	AssigneeID string `msgpack:"assignee_id"`
}

// TaskStatusChangedEvent is emitted when a task status changes.
type TaskStatusChangedEvent struct {
	TaskID     string `msgpack:"task_id"`
	IncidentID string `msgpack:"incident_id"`
	TenantID   string `msgpack:"tenant_id"`
	OldStatus  string `msgpack:"old_status"`
	NewStatus  string `msgpack:"new_status"`
}

// LinkAddedEvent is emitted when an entity link is created.
type LinkAddedEvent struct {
	LinkID   string `msgpack:"link_id"`
	SourceID string `msgpack:"source_id"`
	TargetID string `msgpack:"target_id"`
	LinkType string `msgpack:"link_type"`
	TenantID string `msgpack:"tenant_id"`
}

// LinkRemovedEvent is emitted when an entity link is removed.
type LinkRemovedEvent struct {
	LinkID   string `msgpack:"link_id"`
	TenantID string `msgpack:"tenant_id"`
}

// AssignmentNotificationEvent is emitted for CSC-003 (assignment notifications).
type AssignmentNotificationEvent struct {
	IncidentID   string `msgpack:"incident_id"`
	TenantID     string `msgpack:"tenant_id"`
	AssigneeID   string `msgpack:"assignee_id"`
	AssigneeType string `msgpack:"assignee_type"`
	OldAssignee  string `msgpack:"old_assignee"`
	AssignedBy   string `msgpack:"assigned_by"`
}
