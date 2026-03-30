// Package domain provides extended domain models for Batch 4 stories.
// [traces-to: US-INC-03.2.01, US-INC-03.2.02, US-INC-03.2.03, US-INC-03.2.04]
// [traces-to: US-INC-03.2.05, US-INC-03.2.06, US-INC-03.2.07]
// [traces-to: US-INC-03.3.01, US-INC-03.3.02, US-INC-03.3.03, US-INC-03.3.04, US-INC-03.3.05]
// [traces-to: US-INC-01.2.01, US-INC-01.2.02, US-INC-01.2.03, US-INC-01.2.04, US-INC-01.2.05]
// [traces-to: US-INC-04.1.01, US-INC-04.1.02, US-INC-04.1.03, US-INC-04.1.04]
// [traces-to: US-INC-04.1.05, US-INC-04.1.06, US-INC-04.1.07, US-INC-04.1.08]
// [traces-to: US-INC-04.2.01, US-INC-04.2.02, US-INC-04.2.03, US-INC-04.2.04, US-INC-04.2.05, US-INC-04.2.06]
// [traces-to: US-INC-04.3.01, US-INC-04.3.02, US-INC-04.3.03, US-INC-04.3.04, US-INC-04.3.05, US-INC-04.3.06]
// [traces-to: US-INC-04.4.01, US-INC-04.4.02, US-INC-04.4.03, US-INC-04.4.04]
// [traces-to: US-INC-04.4.05, US-INC-04.4.06, US-INC-04.4.07]
// [traces-to: US-INC-01.4.01, US-INC-01.4.02, US-INC-01.4.03, US-INC-01.4.04, US-INC-01.4.05]
// [traces-to: US-INC-01.5.01, US-INC-01.5.02, US-INC-01.5.03, US-INC-01.5.04, US-INC-01.5.05, US-INC-01.5.06]
package domain

import "fmt"

// Task status constants for the 3-state machine.
const (
	TaskStatusOpen       = "open"
	TaskStatusInProgress = "in_progress"
	TaskStatusCompleted  = "completed"
)

// ValidTaskStatuses is the set of allowed task status values.
var ValidTaskStatuses = map[string]bool{
	TaskStatusOpen:       true,
	TaskStatusInProgress: true,
	TaskStatusCompleted:  true,
}

// validTaskTransitions defines the task status state machine.
var validTaskTransitions = map[string]map[string]bool{
	TaskStatusOpen: {
		TaskStatusInProgress: true,
		TaskStatusCompleted:  true,
	},
	TaskStatusInProgress: {
		TaskStatusOpen:      true,
		TaskStatusCompleted: true,
	},
	TaskStatusCompleted: {
		TaskStatusOpen:       true,
		TaskStatusInProgress: true,
	},
}

// IsValidTaskTransition checks whether a task status transition is allowed.
func IsValidTaskTransition(from, to string) bool {
	targets, ok := validTaskTransitions[from]
	if !ok {
		return false
	}
	return targets[to]
}

// IsValidTaskStatus checks whether a task status value is valid.
func IsValidTaskStatus(s string) bool {
	return ValidTaskStatuses[s]
}

// Conversation visibility constants.
const (
	VisibilityPublic   = "public"
	VisibilityInternal = "internal"
)

// Link type constants.
const (
	LinkTypeRelated     = "related"
	LinkTypeDuplicate   = "duplicate"
	LinkTypeParentChild = "parent_child"
)

// ValidLinkTypes is the set of allowed link types.
var ValidLinkTypes = map[string]bool{
	LinkTypeRelated:     true,
	LinkTypeDuplicate:   true,
	LinkTypeParentChild: true,
}

// IsValidLinkType checks whether a link type value is valid.
func IsValidLinkType(lt string) bool {
	return ValidLinkTypes[lt]
}

// Assignment type constants.
const (
	AssigneeTypeUser  = "user"
	AssigneeTypeGroup = "group"
)

// ValidAssigneeTypes is the set of allowed assignee types.
var ValidAssigneeTypes = map[string]bool{
	AssigneeTypeUser:  true,
	AssigneeTypeGroup: true,
}

// IsValidAssigneeType checks whether an assignee type is valid.
func IsValidAssigneeType(at string) bool {
	return ValidAssigneeTypes[at]
}

// NewConversationEntry creates and validates a new ConversationEntry.
func NewConversationEntry(id, tenantID, incidentID, authorID, body string, isPrivate bool) (*ConversationEntry, error) {
	if id == "" {
		return nil, fmt.Errorf("conversation entry id is required")
	}
	if tenantID == "" {
		return nil, fmt.Errorf("tenant_id is required")
	}
	if incidentID == "" {
		return nil, fmt.Errorf("incident_id is required")
	}
	if authorID == "" {
		return nil, fmt.Errorf("author_id is required")
	}
	if body == "" {
		return nil, fmt.Errorf("conversation body is required")
	}
	return &ConversationEntry{
		ID:         id,
		TenantID:   tenantID,
		IncidentID: incidentID,
		AuthorID:   authorID,
		Body:       body,
		IsPrivate:  isPrivate,
	}, nil
}

// NewWorklogEntry creates and validates a new WorklogEntry.
func NewWorklogEntry(id, tenantID, incidentID, technicianID, description string, timeSpent int) (*WorklogEntry, error) {
	if id == "" {
		return nil, fmt.Errorf("worklog entry id is required")
	}
	if tenantID == "" {
		return nil, fmt.Errorf("tenant_id is required")
	}
	if incidentID == "" {
		return nil, fmt.Errorf("incident_id is required")
	}
	if technicianID == "" {
		return nil, fmt.Errorf("technician_id is required")
	}
	if timeSpent <= 0 {
		return nil, fmt.Errorf("time_spent must be positive")
	}
	return &WorklogEntry{
		ID:           id,
		TenantID:     tenantID,
		IncidentID:   incidentID,
		TechnicianID: technicianID,
		Description:  description,
		TimeSpent:    timeSpent,
	}, nil
}

// NewTask creates and validates a new Task.
func NewTask(id, tenantID, incidentID, title string) (*Task, error) {
	if id == "" {
		return nil, fmt.Errorf("task id is required")
	}
	if tenantID == "" {
		return nil, fmt.Errorf("tenant_id is required")
	}
	if incidentID == "" {
		return nil, fmt.Errorf("incident_id is required")
	}
	if title == "" {
		return nil, fmt.Errorf("task title is required")
	}
	return &Task{
		ID:         id,
		TenantID:   tenantID,
		IncidentID: incidentID,
		Title:      title,
		Status:     TaskStatusOpen,
	}, nil
}

// NewEntityLink creates and validates a new EntityLink.
func NewEntityLink(id, tenantID, sourceID, targetID, linkType, createdBy string) (*EntityLink, error) {
	if id == "" {
		return nil, fmt.Errorf("link id is required")
	}
	if tenantID == "" {
		return nil, fmt.Errorf("tenant_id is required")
	}
	if sourceID == "" {
		return nil, fmt.Errorf("source_id is required")
	}
	if targetID == "" {
		return nil, fmt.Errorf("target_id is required")
	}
	if sourceID == targetID {
		return nil, fmt.Errorf("cannot link an entity to itself")
	}
	if !IsValidLinkType(linkType) {
		return nil, fmt.Errorf("invalid link type: %s", linkType)
	}
	return &EntityLink{
		ID:        id,
		TenantID:  tenantID,
		SourceID:  sourceID,
		TargetID:  targetID,
		LinkType:  linkType,
		CreatedBy: createdBy,
	}, nil
}

// DisplayRule defines conditional visibility and behavior for custom fields.
type DisplayRule struct {
	ID                string `msgpack:"id"`
	TenantID          string `msgpack:"tenant_id"`
	FieldID           string `msgpack:"field_id"`
	ConditionFieldID  string `msgpack:"condition_field_id"`
	ConditionOperator string `msgpack:"condition_operator"`
	ConditionValue    string `msgpack:"condition_value"`
	Action            string `msgpack:"action"`
	IsActive          bool   `msgpack:"is_active"`
}

// FieldTemplatePreset represents a reusable template of custom field values.
type FieldTemplatePreset struct {
	ID       string            `msgpack:"id"`
	TenantID string            `msgpack:"tenant_id"`
	Name     string            `msgpack:"name"`
	Fields   map[string]string `msgpack:"fields"`
}

// Audit action constants for Batch 4 entities.
const (
	AuditActionConversationAdded   = "conversation_added"
	AuditActionConversationEdited  = "conversation_edited"
	AuditActionConversationDeleted = "conversation_deleted"
	AuditActionWorklogAdded        = "worklog_added"
	AuditActionWorklogEdited       = "worklog_edited"
	AuditActionWorklogDeleted      = "worklog_deleted"
	AuditActionWatcherAdded        = "watcher_added"
	AuditActionWatcherRemoved      = "watcher_removed"
	AuditActionTaskCreated         = "task_created"
	AuditActionTaskUpdated         = "task_updated"
	AuditActionTaskDeleted         = "task_deleted"
	AuditActionTaskTransitioned    = "task_transitioned"
	AuditActionLinkAdded           = "link_added"
	AuditActionLinkRemoved         = "link_removed"
)
