// Package domain contains the core business entities and rules for the incident-core-service.
// [traces-to: scaffold]
package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Status constants for incident lifecycle.
const (
	StatusNew        = "new"
	StatusInProgress = "in_progress"
	StatusPending    = "pending"
	StatusResolved   = "resolved"
	StatusClosed     = "closed"
)

// Priority constants.
const (
	PriorityP1 = "p1"
	PriorityP2 = "p2"
	PriorityP3 = "p3"
	PriorityP4 = "p4"
)

// SLA status constants.
const (
	SLAStatusNotStarted = "not_started"
	SLAStatusRunning    = "running"
	SLAStatusPaused     = "paused"
	SLAStatusMet        = "met"
	SLAStatusBreached   = "breached"
)

// Source constants.
const (
	SourceAgent  = "agent"
	SourcePortal = "portal"
	SourceAPI    = "api"
)

// ValidTransitions defines the allowed status transitions for incidents.
var ValidTransitions = map[string][]string{
	StatusNew:        {StatusInProgress},
	StatusInProgress: {StatusPending, StatusResolved},
	StatusPending:    {StatusInProgress},
	StatusResolved:   {StatusClosed, StatusInProgress},
	StatusClosed:     {StatusInProgress},
}

// Incident is the central aggregate root for the incident management domain.
type Incident struct {
	ID                  uuid.UUID       `json:"id" db:"id"`
	CreatedAt           time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at" db:"updated_at"`
	CreatedBy           uuid.UUID       `json:"created_by" db:"created_by"`
	UpdatedBy           uuid.UUID       `json:"updated_by" db:"updated_by"`
	IsDeleted           bool            `json:"is_deleted" db:"is_deleted"`
	DeletedAt           *time.Time      `json:"deleted_at,omitempty" db:"deleted_at"`
	Version             int             `json:"version" db:"version"`
	IncidentNumber      int64           `json:"incident_number" db:"incident_number"`
	Title               string          `json:"title" db:"title"`
	Description         string          `json:"description" db:"description"`
	Status              string          `json:"status" db:"status"`
	Priority            string          `json:"priority" db:"priority"`
	CategoryID          *uuid.UUID      `json:"category_id,omitempty" db:"category_id"`
	AssigneeID          *uuid.UUID      `json:"assignee_id,omitempty" db:"assignee_id"`
	GroupID             *uuid.UUID      `json:"group_id,omitempty" db:"group_id"`
	RequesterID         *uuid.UUID      `json:"requester_id,omitempty" db:"requester_id"`
	SLAResponseDueAt    *time.Time      `json:"sla_response_due_at,omitempty" db:"sla_response_due_at"`
	SLAResolutionDueAt  *time.Time      `json:"sla_resolution_due_at,omitempty" db:"sla_resolution_due_at"`
	SLAResponseStatus   string          `json:"sla_response_status" db:"sla_response_status"`
	SLAResolutionStatus string          `json:"sla_resolution_status" db:"sla_resolution_status"`
	CustomFieldValues   json.RawMessage `json:"custom_field_values" db:"custom_field_values"`
	Source              string          `json:"source" db:"source"`
	Tags                []string        `json:"tags" db:"tags"`
}

// NewIncident creates a new Incident with sensible defaults.
func NewIncident(title string, createdBy uuid.UUID) *Incident {
	now := time.Now().UTC()
	return &Incident{
		ID:                  uuid.New(),
		CreatedAt:           now,
		UpdatedAt:           now,
		CreatedBy:           createdBy,
		UpdatedBy:           createdBy,
		Version:             1,
		Title:               title,
		Status:              StatusNew,
		Priority:            PriorityP3,
		SLAResponseStatus:   SLAStatusNotStarted,
		SLAResolutionStatus: SLAStatusNotStarted,
		CustomFieldValues:   json.RawMessage("{}"),
		Source:              SourceAgent,
		Tags:                []string{},
	}
}

// AuditEntry is an immutable audit log entry for an incident.
type AuditEntry struct {
	ID         uuid.UUID       `json:"id" db:"id"`
	CreatedAt  time.Time       `json:"created_at" db:"created_at"`
	CreatedBy  uuid.UUID       `json:"created_by" db:"created_by"`
	UpdatedAt  time.Time       `json:"updated_at" db:"updated_at"`
	UpdatedBy  uuid.UUID       `json:"updated_by" db:"updated_by"`
	IsDeleted  bool            `json:"is_deleted" db:"is_deleted"`
	DeletedAt  *time.Time      `json:"deleted_at,omitempty" db:"deleted_at"`
	Version    int             `json:"version" db:"version"`
	IncidentID uuid.UUID       `json:"incident_id" db:"incident_id"`
	EventType  string          `json:"event_type" db:"event_type"`
	ActorID    uuid.UUID       `json:"actor_id" db:"actor_id"`
	ActorType  string          `json:"actor_type" db:"actor_type"`
	FieldName  *string         `json:"field_name,omitempty" db:"field_name"`
	OldValue   *string         `json:"old_value,omitempty" db:"old_value"`
	NewValue   *string         `json:"new_value,omitempty" db:"new_value"`
	Metadata   json.RawMessage `json:"metadata" db:"metadata"`
}

// NewAuditEntry creates a new AuditEntry.
func NewAuditEntry(incidentID, actorID uuid.UUID, eventType string) *AuditEntry {
	now := time.Now().UTC()
	return &AuditEntry{
		ID:         uuid.New(),
		CreatedAt:  now,
		CreatedBy:  actorID,
		UpdatedAt:  now,
		UpdatedBy:  actorID,
		Version:    1,
		IncidentID: incidentID,
		EventType:  eventType,
		ActorID:    actorID,
		ActorType:  "user",
		Metadata:   json.RawMessage("{}"),
	}
}

// IncidentLink represents a relationship between incidents or between an incident and an asset.
type IncidentLink struct {
	ID         uuid.UUID  `json:"id" db:"id"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
	CreatedBy  uuid.UUID  `json:"created_by" db:"created_by"`
	UpdatedBy  uuid.UUID  `json:"updated_by" db:"updated_by"`
	IsDeleted  bool       `json:"is_deleted" db:"is_deleted"`
	DeletedAt  *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	Version    int        `json:"version" db:"version"`
	SourceID   uuid.UUID  `json:"source_id" db:"source_id"`
	TargetID   uuid.UUID  `json:"target_id" db:"target_id"`
	TargetType string     `json:"target_type" db:"target_type"`
	LinkType   string     `json:"link_type" db:"link_type"`
}

// NewIncidentLink creates a new IncidentLink.
func NewIncidentLink(sourceID, targetID, createdBy uuid.UUID, linkType, targetType string) *IncidentLink {
	now := time.Now().UTC()
	return &IncidentLink{
		ID:         uuid.New(),
		CreatedAt:  now,
		UpdatedAt:  now,
		CreatedBy:  createdBy,
		UpdatedBy:  createdBy,
		Version:    1,
		SourceID:   sourceID,
		TargetID:   targetID,
		TargetType: targetType,
		LinkType:   linkType,
	}
}

// SavedFilterPreset stores personal filter configurations per agent.
type SavedFilterPreset struct {
	ID           uuid.UUID       `json:"id" db:"id"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at" db:"updated_at"`
	CreatedBy    uuid.UUID       `json:"created_by" db:"created_by"`
	UpdatedBy    uuid.UUID       `json:"updated_by" db:"updated_by"`
	IsDeleted    bool            `json:"is_deleted" db:"is_deleted"`
	DeletedAt    *time.Time      `json:"deleted_at,omitempty" db:"deleted_at"`
	Version      int             `json:"version" db:"version"`
	OwnerID      uuid.UUID       `json:"owner_id" db:"owner_id"`
	Name         string          `json:"name" db:"name"`
	FilterConfig json.RawMessage `json:"filter_config" db:"filter_config"`
	IsDefault    bool            `json:"is_default" db:"is_default"`
	ViewType     string          `json:"view_type" db:"view_type"`
}

// NewSavedFilterPreset creates a new SavedFilterPreset.
func NewSavedFilterPreset(ownerID uuid.UUID, name string, filterConfig json.RawMessage) *SavedFilterPreset {
	now := time.Now().UTC()
	return &SavedFilterPreset{
		ID:           uuid.New(),
		CreatedAt:    now,
		UpdatedAt:    now,
		CreatedBy:    ownerID,
		UpdatedBy:    ownerID,
		Version:      1,
		OwnerID:      ownerID,
		Name:         name,
		FilterConfig: filterConfig,
		ViewType:     "list",
	}
}
