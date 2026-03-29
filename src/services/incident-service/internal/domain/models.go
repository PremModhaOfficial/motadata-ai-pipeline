// Package domain provides domain entity types for the incident service.
// [traces-to: US-INC-01.1.01, US-INC-01.1.02, US-INC-01.1.03, US-INC-01.1.04, US-INC-01.1.05]
// [traces-to: US-INC-02.1.01, US-INC-02.1.02, US-INC-02.1.03, US-INC-02.1.04, US-INC-02.1.05, US-INC-02.1.06]
// [traces-to: US-INC-02.2.01, US-INC-02.2.02, US-INC-02.2.03, US-INC-02.2.04, US-INC-02.2.05]
// [traces-to: US-INC-03.1.01, US-INC-03.1.02, US-INC-03.1.03, US-INC-03.1.04, US-INC-03.1.05, US-INC-03.1.06]
package domain

import (
	"fmt"
	"time"
)

// Incident status constants for the FSM.
const (
	StatusOpen       = "open"
	StatusInProgress = "in_progress"
	StatusOnHold     = "on_hold"
	StatusResolved   = "resolved"
	StatusClosed     = "closed"
)

// Priority level constants.
const (
	PriorityCritical = "critical"
	PriorityHigh     = "high"
	PriorityMedium   = "medium"
	PriorityLow      = "low"
)

// ValidPriorities is the set of allowed priority values.
var ValidPriorities = map[string]bool{
	PriorityCritical: true,
	PriorityHigh:     true,
	PriorityMedium:   true,
	PriorityLow:      true,
}

// ValidStatuses is the set of allowed status values.
var ValidStatuses = map[string]bool{
	StatusOpen:       true,
	StatusInProgress: true,
	StatusOnHold:     true,
	StatusResolved:   true,
	StatusClosed:     true,
}

// validTransitions defines the status state machine.
// Key is the current status, value is the set of allowed target statuses.
var validTransitions = map[string]map[string]bool{
	StatusOpen: {
		StatusInProgress: true,
		StatusOnHold:     true,
		StatusResolved:   true,
		StatusClosed:     true,
	},
	StatusInProgress: {
		StatusOpen:     true,
		StatusOnHold:   true,
		StatusResolved: true,
		StatusClosed:   true,
	},
	StatusOnHold: {
		StatusOpen:       true,
		StatusInProgress: true,
		StatusResolved:   true,
		StatusClosed:     true,
	},
	StatusResolved: {
		StatusOpen:       true,
		StatusInProgress: true,
		StatusClosed:     true,
	},
	StatusClosed: {
		StatusOpen: true,
	},
}

// IsValidTransition checks whether a status transition is allowed.
func IsValidTransition(from, to string) bool {
	targets, ok := validTransitions[from]
	if !ok {
		return false
	}
	return targets[to]
}

// IsValidPriority checks whether a priority value is valid.
func IsValidPriority(p string) bool {
	return ValidPriorities[p]
}

// IsValidStatus checks whether a status value is valid.
func IsValidStatus(s string) bool {
	return ValidStatuses[s]
}

// Incident represents a support incident ticket.
type Incident struct {
	ID           string    `msgpack:"id"`
	TenantID     string    `msgpack:"tenant_id"`
	Subject      string    `msgpack:"subject"`
	Description  string    `msgpack:"description"`
	Status       string    `msgpack:"status"`
	Priority     string    `msgpack:"priority"`
	Urgency      string    `msgpack:"urgency"`
	Impact       string    `msgpack:"impact"`
	CategoryID   string    `msgpack:"category_id"`
	AssigneeID   string    `msgpack:"assignee_id"`
	AssigneeType string    `msgpack:"assignee_type"`
	RequesterID  string    `msgpack:"requester_id"`
	Source       string    `msgpack:"source"`
	DueDate      time.Time `msgpack:"due_date"`
	ResolvedAt   time.Time `msgpack:"resolved_at"`
	ClosedAt     time.Time `msgpack:"closed_at"`
	Version      int       `msgpack:"version"`
	IsDeleted    bool      `msgpack:"is_deleted"`
	DeletedAt    time.Time `msgpack:"deleted_at"`
	CreatedAt    time.Time `msgpack:"created_at"`
	UpdatedAt    time.Time `msgpack:"updated_at"`
	CreatedBy    string    `msgpack:"created_by"`
	UpdatedBy    string    `msgpack:"updated_by"`
}

// NewIncident creates a new Incident with required fields and validates them.
func NewIncident(id, tenantID, subject, requesterID string) (*Incident, error) {
	if id == "" {
		return nil, fmt.Errorf("incident id is required")
	}
	if tenantID == "" {
		return nil, fmt.Errorf("tenant_id is required")
	}
	if subject == "" {
		return nil, fmt.Errorf("subject is required")
	}
	if requesterID == "" {
		return nil, fmt.Errorf("requester_id is required")
	}
	now := time.Now().UTC()
	return &Incident{
		ID:          id,
		TenantID:    tenantID,
		Subject:     subject,
		Status:      StatusOpen,
		Priority:    PriorityMedium,
		RequesterID: requesterID,
		Source:      "portal",
		Version:     1,
		CreatedAt:   now,
		UpdatedAt:   now,
		CreatedBy:   requesterID,
	}, nil
}

// ValidateTransition checks if the transition to newStatus is valid.
func (i *Incident) ValidateTransition(newStatus string) error {
	if !IsValidStatus(newStatus) {
		return fmt.Errorf("invalid status: %s", newStatus)
	}
	if !IsValidTransition(i.Status, newStatus) {
		return fmt.Errorf("transition from %s to %s is not allowed", i.Status, newStatus)
	}
	return nil
}

// Category represents an incident category in a hierarchy.
type Category struct {
	ID          string    `msgpack:"id"`
	TenantID    string    `msgpack:"tenant_id"`
	Name        string    `msgpack:"name"`
	Description string    `msgpack:"description"`
	ParentID    string    `msgpack:"parent_id"`
	IsActive    bool      `msgpack:"is_active"`
	IsDefault   bool      `msgpack:"is_default"`
	SortOrder   int       `msgpack:"sort_order"`
	Version     int       `msgpack:"version"`
	IsDeleted   bool      `msgpack:"is_deleted"`
	CreatedAt   time.Time `msgpack:"created_at"`
	UpdatedAt   time.Time `msgpack:"updated_at"`
}

// NewCategory creates a new Category with required fields.
func NewCategory(id, tenantID, name string) (*Category, error) {
	if id == "" {
		return nil, fmt.Errorf("category id is required")
	}
	if tenantID == "" {
		return nil, fmt.Errorf("tenant_id is required")
	}
	if name == "" {
		return nil, fmt.Errorf("category name is required")
	}
	now := time.Now().UTC()
	return &Category{
		ID:        id,
		TenantID:  tenantID,
		Name:      name,
		IsActive:  true,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// CustomFieldDefinition defines a custom field for incidents.
type CustomFieldDefinition struct {
	ID           string   `msgpack:"id"`
	TenantID     string   `msgpack:"tenant_id"`
	Name         string   `msgpack:"name"`
	FieldType    string   `msgpack:"field_type"`
	IsRequired   bool     `msgpack:"is_required"`
	IsActive     bool     `msgpack:"is_active"`
	DefaultValue string   `msgpack:"default_value"`
	Options      []string `msgpack:"options"`
	MinValue     *float64 `msgpack:"min_value"`
	MaxValue     *float64 `msgpack:"max_value"`
	Regex        string   `msgpack:"regex"`
	SortOrder    int      `msgpack:"sort_order"`
	GroupName    string   `msgpack:"group_name"`
	Version      int      `msgpack:"version"`
	IsDeleted    bool     `msgpack:"is_deleted"`
	CreatedAt    time.Time `msgpack:"created_at"`
	UpdatedAt    time.Time `msgpack:"updated_at"`
}

// Valid custom field types.
const (
	FieldTypeText     = "text"
	FieldTypeNumber   = "number"
	FieldTypeDropdown = "dropdown"
	FieldTypeDate     = "date"
	FieldTypeCheckbox = "checkbox"
)

// ValidFieldTypes is the set of allowed field types.
var ValidFieldTypes = map[string]bool{
	FieldTypeText:     true,
	FieldTypeNumber:   true,
	FieldTypeDropdown: true,
	FieldTypeDate:     true,
	FieldTypeCheckbox: true,
}

// NewCustomFieldDefinition creates a new CustomFieldDefinition.
func NewCustomFieldDefinition(id, tenantID, name, fieldType string) (*CustomFieldDefinition, error) {
	if id == "" {
		return nil, fmt.Errorf("field id is required")
	}
	if tenantID == "" {
		return nil, fmt.Errorf("tenant_id is required")
	}
	if name == "" {
		return nil, fmt.Errorf("field name is required")
	}
	if !ValidFieldTypes[fieldType] {
		return nil, fmt.Errorf("invalid field type: %s", fieldType)
	}
	now := time.Now().UTC()
	return &CustomFieldDefinition{
		ID:        id,
		TenantID:  tenantID,
		Name:      name,
		FieldType: fieldType,
		IsActive:  true,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// IncidentCustomFieldValue stores a custom field value for an incident.
type IncidentCustomFieldValue struct {
	ID         string `msgpack:"id"`
	TenantID   string `msgpack:"tenant_id"`
	IncidentID string `msgpack:"incident_id"`
	FieldID    string `msgpack:"field_id"`
	Value      string `msgpack:"value"`
}

// AuditEntry records an action taken on an incident.
type AuditEntry struct {
	ID         string    `msgpack:"id"`
	TenantID   string    `msgpack:"tenant_id"`
	IncidentID string    `msgpack:"incident_id"`
	ActorID    string    `msgpack:"actor_id"`
	Action     string    `msgpack:"action"`
	FieldName  string    `msgpack:"field_name"`
	OldValue   string    `msgpack:"old_value"`
	NewValue   string    `msgpack:"new_value"`
	ChangeType string    `msgpack:"change_type"`
	CreatedAt  time.Time `msgpack:"created_at"`
}

// Audit action constants.
const (
	AuditActionCreated          = "created"
	AuditActionUpdated          = "updated"
	AuditActionStatusChanged    = "status_changed"
	AuditActionAssigned         = "assigned"
	AuditActionFieldChanged     = "field_changed"
	AuditActionCustomFieldSet   = "custom_field_set"
)

// NewAuditEntry creates a new AuditEntry.
func NewAuditEntry(id, tenantID, incidentID, actorID, action, fieldName, oldVal, newVal string) *AuditEntry {
	return &AuditEntry{
		ID:         id,
		TenantID:   tenantID,
		IncidentID: incidentID,
		ActorID:    actorID,
		Action:     action,
		FieldName:  fieldName,
		OldValue:   oldVal,
		NewValue:   newVal,
		ChangeType: action,
		CreatedAt:  time.Now().UTC(),
	}
}

// ConversationEntry represents a comment or reply on an incident.
type ConversationEntry struct {
	ID         string    `msgpack:"id"`
	TenantID   string    `msgpack:"tenant_id"`
	IncidentID string    `msgpack:"incident_id"`
	AuthorID   string    `msgpack:"author_id"`
	Body       string    `msgpack:"body"`
	IsPrivate  bool      `msgpack:"is_private"`
	IsDeleted  bool      `msgpack:"is_deleted"`
	CreatedAt  time.Time `msgpack:"created_at"`
	UpdatedAt  time.Time `msgpack:"updated_at"`
}

// WorklogEntry represents a time log entry on an incident.
type WorklogEntry struct {
	ID           string    `msgpack:"id"`
	TenantID     string    `msgpack:"tenant_id"`
	IncidentID   string    `msgpack:"incident_id"`
	TechnicianID string    `msgpack:"technician_id"`
	Description  string    `msgpack:"description"`
	TimeSpent    int       `msgpack:"time_spent"`
	IsDeleted    bool      `msgpack:"is_deleted"`
	CreatedAt    time.Time `msgpack:"created_at"`
	UpdatedAt    time.Time `msgpack:"updated_at"`
}

// WatchlistEntry represents a user watching an incident.
type WatchlistEntry struct {
	ID         string    `msgpack:"id"`
	TenantID   string    `msgpack:"tenant_id"`
	IncidentID string    `msgpack:"incident_id"`
	UserID     string    `msgpack:"user_id"`
	CreatedAt  time.Time `msgpack:"created_at"`
}

// Task represents a sub-task associated with an incident.
type Task struct {
	ID         string    `msgpack:"id"`
	TenantID   string    `msgpack:"tenant_id"`
	IncidentID string    `msgpack:"incident_id"`
	Title      string    `msgpack:"title"`
	Status     string    `msgpack:"status"`
	AssigneeID string    `msgpack:"assignee_id"`
	DueDate    time.Time `msgpack:"due_date"`
	IsDeleted  bool      `msgpack:"is_deleted"`
	CreatedAt  time.Time `msgpack:"created_at"`
	UpdatedAt  time.Time `msgpack:"updated_at"`
}

// EntityLink represents a cross-reference between two incidents.
type EntityLink struct {
	ID        string    `msgpack:"id"`
	TenantID  string    `msgpack:"tenant_id"`
	SourceID  string    `msgpack:"source_id"`
	TargetID  string    `msgpack:"target_id"`
	LinkType  string    `msgpack:"link_type"`
	CreatedAt time.Time `msgpack:"created_at"`
	CreatedBy string    `msgpack:"created_by"`
}

// FilterPreset stores a saved incident list filter.
type FilterPreset struct {
	ID        string    `msgpack:"id"`
	TenantID  string    `msgpack:"tenant_id"`
	UserID    string    `msgpack:"user_id"`
	Name      string    `msgpack:"name"`
	Filters   string    `msgpack:"filters"`
	IsDefault bool      `msgpack:"is_default"`
	CreatedAt time.Time `msgpack:"created_at"`
	UpdatedAt time.Time `msgpack:"updated_at"`
}
