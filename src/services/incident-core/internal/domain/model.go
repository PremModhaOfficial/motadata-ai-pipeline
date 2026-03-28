// Package domain contains the core domain models for incident-core.
// [traces-to: US-INC-01.1.01]
package domain

import (
	"time"
)

// IncidentStatus represents the lifecycle state of an incident.
type IncidentStatus string

const (
	StatusOpen       IncidentStatus = "open"
	StatusInProgress IncidentStatus = "in_progress"
	StatusPending    IncidentStatus = "pending"
	StatusResolved   IncidentStatus = "resolved"
	StatusClosed     IncidentStatus = "closed"
)

// IncidentPriority represents the urgency level.
type IncidentPriority string

const (
	PriorityLow      IncidentPriority = "low"
	PriorityMedium   IncidentPriority = "medium"
	PriorityHigh     IncidentPriority = "high"
	PriorityCritical IncidentPriority = "critical"
)

// Incident is the core domain entity.
type Incident struct {
	ID               string                 `json:"id" msgpack:"id"`
	TenantID         string                 `json:"tenant_id" msgpack:"tenant_id"`
	Title            string                 `json:"title" msgpack:"title"`
	Description      string                 `json:"description" msgpack:"description"`
	Status           IncidentStatus         `json:"status" msgpack:"status"`
	Priority         IncidentPriority       `json:"priority" msgpack:"priority"`
	CategoryID       string                 `json:"category_id,omitempty" msgpack:"category_id"`
	AssigneeID       string                 `json:"assignee_id,omitempty" msgpack:"assignee_id"`
	ReporterID       string                 `json:"reporter_id" msgpack:"reporter_id"`
	CustomFields     map[string]interface{} `json:"custom_fields,omitempty" msgpack:"custom_fields"`
	Tags             []string               `json:"tags,omitempty" msgpack:"tags"`
	DueDate          *time.Time             `json:"due_date,omitempty" msgpack:"due_date"`
	ResolvedAt       *time.Time             `json:"resolved_at,omitempty" msgpack:"resolved_at"`
	ClosedAt         *time.Time             `json:"closed_at,omitempty" msgpack:"closed_at"`
	Version          int                    `json:"version" msgpack:"version"`
	CreatedAt        time.Time              `json:"created_at" msgpack:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at" msgpack:"updated_at"`
	DeletedAt        *time.Time             `json:"deleted_at,omitempty" msgpack:"deleted_at"`
}

// AuditEntry records a change to an incident.
// [traces-to: US-INC-01.4.01]
type AuditEntry struct {
	ID         string                 `json:"id" msgpack:"id"`
	TenantID   string                 `json:"tenant_id" msgpack:"tenant_id"`
	IncidentID string                 `json:"incident_id" msgpack:"incident_id"`
	ActorID    string                 `json:"actor_id" msgpack:"actor_id"`
	Action     string                 `json:"action" msgpack:"action"`
	Changes    map[string]interface{} `json:"changes,omitempty" msgpack:"changes"`
	CreatedAt  time.Time              `json:"created_at" msgpack:"created_at"`
}

// Link represents a relationship between two incidents.
// [traces-to: US-INC-01.5.01]
type Link struct {
	ID              string    `json:"id" msgpack:"id"`
	TenantID        string    `json:"tenant_id" msgpack:"tenant_id"`
	SourceIncidentID string   `json:"source_incident_id" msgpack:"source_incident_id"`
	TargetIncidentID string   `json:"target_incident_id" msgpack:"target_incident_id"`
	LinkType        string    `json:"link_type" msgpack:"link_type"`
	CreatedBy       string    `json:"created_by" msgpack:"created_by"`
	CreatedAt       time.Time `json:"created_at" msgpack:"created_at"`
}

// Preset represents a saved filter configuration.
// [traces-to: US-INC-01.3.08]
type Preset struct {
	ID        string                 `json:"id" msgpack:"id"`
	TenantID  string                 `json:"tenant_id" msgpack:"tenant_id"`
	Name      string                 `json:"name" msgpack:"name"`
	Filters   map[string]interface{} `json:"filters" msgpack:"filters"`
	OwnerID   string                 `json:"owner_id" msgpack:"owner_id"`
	IsDefault bool                   `json:"is_default" msgpack:"is_default"`
	CreatedAt time.Time              `json:"created_at" msgpack:"created_at"`
	UpdatedAt time.Time              `json:"updated_at" msgpack:"updated_at"`
}

// ValidStatusTransitions defines allowed state machine transitions.
var ValidStatusTransitions = map[IncidentStatus][]IncidentStatus{
	StatusOpen:       {StatusInProgress, StatusPending, StatusResolved, StatusClosed},
	StatusInProgress: {StatusPending, StatusResolved, StatusClosed},
	StatusPending:    {StatusInProgress, StatusResolved, StatusClosed},
	StatusResolved:   {StatusClosed, StatusOpen},
	StatusClosed:     {StatusOpen},
}

// CanTransitionTo checks if a status transition is valid.
func (s IncidentStatus) CanTransitionTo(target IncidentStatus) bool {
	allowed, ok := ValidStatusTransitions[s]
	if !ok {
		return false
	}
	for _, a := range allowed {
		if a == target {
			return true
		}
	}
	return false
}

// Validate checks that an incident has required fields.
func (i *Incident) Validate() error {
	if i.Title == "" {
		return &ValidationError{Field: "title", Reason: "is required"}
	}
	if i.TenantID == "" {
		return &ValidationError{Field: "tenant_id", Reason: "is required"}
	}
	if i.ReporterID == "" {
		return &ValidationError{Field: "reporter_id", Reason: "is required"}
	}
	return nil
}

// ValidationError represents a domain validation failure.
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return "validation: " + e.Field + " " + e.Reason
}
