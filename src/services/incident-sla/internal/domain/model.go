// Package domain contains the core business entities for the incident-sla-service.
// [traces-to: scaffold]
package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// SLA type constants.
const (
	SLATypeResponse   = "response"
	SLATypeResolution = "resolution"
)

// Timer status constants.
const (
	TimerStatusNotStarted = "not_started"
	TimerStatusRunning    = "running"
	TimerStatusPaused     = "paused"
	TimerStatusMet        = "met"
	TimerStatusBreached   = "breached"
)

// Priority constants.
const (
	PriorityP1 = "p1"
	PriorityP2 = "p2"
	PriorityP3 = "p3"
	PriorityP4 = "p4"
)

// Threshold type constants.
const (
	ThresholdPercentElapsed    = "percent_elapsed"
	ThresholdMinutesAfterBreach = "minutes_after_breach"
)

// Action type constants for escalation actions.
const (
	ActionNotifyUser   = "notify_user"
	ActionNotifyGroup  = "notify_group"
	ActionReassignAgent = "reassign_agent"
	ActionReassignGroup = "reassign_group"
	ActionChangeField  = "change_field"
	ActionChangeStatus = "change_status"
)

// BusinessHours represents a working-day/time schedule for SLA calculation.
type BusinessHours struct {
	ID           uuid.UUID       `json:"id" db:"id"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at" db:"updated_at"`
	CreatedBy    uuid.UUID       `json:"created_by" db:"created_by"`
	UpdatedBy    uuid.UUID       `json:"updated_by" db:"updated_by"`
	IsDeleted    bool            `json:"is_deleted" db:"is_deleted"`
	DeletedAt    *time.Time      `json:"deleted_at,omitempty" db:"deleted_at"`
	Version      int             `json:"version" db:"version"`
	Name         string          `json:"name" db:"name"`
	Description  string          `json:"description" db:"description"`
	Timezone     string          `json:"timezone" db:"timezone"`
	WorkingHours json.RawMessage `json:"working_hours" db:"working_hours"`
	IsDefault    bool            `json:"is_default" db:"is_default"`
}

// NewBusinessHours creates a new BusinessHours schedule.
func NewBusinessHours(name, timezone string, createdBy uuid.UUID) *BusinessHours {
	now := time.Now().UTC()
	return &BusinessHours{
		ID:           uuid.New(),
		CreatedAt:    now,
		UpdatedAt:    now,
		CreatedBy:    createdBy,
		UpdatedBy:    createdBy,
		Version:      1,
		Name:         name,
		Timezone:     timezone,
		WorkingHours: json.RawMessage("[]"),
	}
}

// Holiday represents a holiday date associated with a business hours schedule.
type Holiday struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	CreatedBy   uuid.UUID  `json:"created_by" db:"created_by"`
	UpdatedBy   uuid.UUID  `json:"updated_by" db:"updated_by"`
	IsDeleted   bool       `json:"is_deleted" db:"is_deleted"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	Version     int        `json:"version" db:"version"`
	ScheduleID  uuid.UUID  `json:"schedule_id" db:"schedule_id"`
	Name        string     `json:"name" db:"name"`
	HolidayDate time.Time  `json:"holiday_date" db:"holiday_date"`
	IsRecurring bool       `json:"is_recurring" db:"is_recurring"`
}

// NewHoliday creates a new Holiday.
func NewHoliday(scheduleID uuid.UUID, name string, date time.Time, createdBy uuid.UUID) *Holiday {
	now := time.Now().UTC()
	return &Holiday{
		ID:          uuid.New(),
		CreatedAt:   now,
		UpdatedAt:   now,
		CreatedBy:   createdBy,
		UpdatedBy:   createdBy,
		Version:     1,
		ScheduleID:  scheduleID,
		Name:        name,
		HolidayDate: date,
	}
}

// SLATarget represents an admin-configured SLA target per priority and type.
type SLATarget struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
	CreatedBy     uuid.UUID  `json:"created_by" db:"created_by"`
	UpdatedBy     uuid.UUID  `json:"updated_by" db:"updated_by"`
	IsDeleted     bool       `json:"is_deleted" db:"is_deleted"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	Version       int        `json:"version" db:"version"`
	Priority      string     `json:"priority" db:"priority"`
	SLAType       string     `json:"sla_type" db:"sla_type"`
	TargetSeconds int        `json:"target_seconds" db:"target_seconds"`
	ScheduleID    *uuid.UUID `json:"schedule_id,omitempty" db:"schedule_id"`
	IsActive      bool       `json:"is_active" db:"is_active"`
}

// NewSLATarget creates a new SLATarget.
func NewSLATarget(priority, slaType string, targetSeconds int, createdBy uuid.UUID) *SLATarget {
	now := time.Now().UTC()
	return &SLATarget{
		ID:            uuid.New(),
		CreatedAt:     now,
		UpdatedAt:     now,
		CreatedBy:     createdBy,
		UpdatedBy:     createdBy,
		Version:       1,
		Priority:      priority,
		SLAType:       slaType,
		TargetSeconds: targetSeconds,
		IsActive:      true,
	}
}

// SLATimer represents a per-incident per-type SLA timer.
type SLATimer struct {
	ID                  uuid.UUID  `json:"id" db:"id"`
	CreatedAt           time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at" db:"updated_at"`
	CreatedBy           uuid.UUID  `json:"created_by" db:"created_by"`
	UpdatedBy           uuid.UUID  `json:"updated_by" db:"updated_by"`
	IsDeleted           bool       `json:"is_deleted" db:"is_deleted"`
	DeletedAt           *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	Version             int        `json:"version" db:"version"`
	IncidentID          uuid.UUID  `json:"incident_id" db:"incident_id"`
	SLAType             string     `json:"sla_type" db:"sla_type"`
	TargetSeconds       int        `json:"target_seconds" db:"target_seconds"`
	ScheduleID          *uuid.UUID `json:"schedule_id,omitempty" db:"schedule_id"`
	Priority            string     `json:"priority" db:"priority"`
	TimerStatus         string     `json:"timer_status" db:"timer_status"`
	ElapsedSeconds      int        `json:"elapsed_seconds" db:"elapsed_seconds"`
	LastStartedAt       *time.Time `json:"last_started_at,omitempty" db:"last_started_at"`
	StartedAt           *time.Time `json:"started_at,omitempty" db:"started_at"`
	PausedAt            *time.Time `json:"paused_at,omitempty" db:"paused_at"`
	MetAt               *time.Time `json:"met_at,omitempty" db:"met_at"`
	BreachedAt          *time.Time `json:"breached_at,omitempty" db:"breached_at"`
	DueAt               *time.Time `json:"due_at,omitempty" db:"due_at"`
	LastEscalationLevel int        `json:"last_escalation_level" db:"last_escalation_level"`
	LastEscalatedAt     *time.Time `json:"last_escalated_at,omitempty" db:"last_escalated_at"`
}

// EscalationRule represents an escalation rule set per priority and SLA type.
type EscalationRule struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	CreatedBy   uuid.UUID  `json:"created_by" db:"created_by"`
	UpdatedBy   uuid.UUID  `json:"updated_by" db:"updated_by"`
	IsDeleted   bool       `json:"is_deleted" db:"is_deleted"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	Version     int        `json:"version" db:"version"`
	Name        string     `json:"name" db:"name"`
	Priority    string     `json:"priority" db:"priority"`
	SLAType     string     `json:"sla_type" db:"sla_type"`
	IsActive    bool       `json:"is_active" db:"is_active"`
	Description string     `json:"description" db:"description"`
}

// NewEscalationRule creates a new EscalationRule.
func NewEscalationRule(name, priority, slaType string, createdBy uuid.UUID) *EscalationRule {
	now := time.Now().UTC()
	return &EscalationRule{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		CreatedBy: createdBy,
		UpdatedBy: createdBy,
		Version:   1,
		Name:      name,
		Priority:  priority,
		SLAType:   slaType,
		IsActive:  true,
	}
}

// EscalationLevel defines a threshold at which escalation actions fire.
type EscalationLevel struct {
	ID             uuid.UUID  `json:"id" db:"id"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
	CreatedBy      uuid.UUID  `json:"created_by" db:"created_by"`
	UpdatedBy      uuid.UUID  `json:"updated_by" db:"updated_by"`
	IsDeleted      bool       `json:"is_deleted" db:"is_deleted"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	Version        int        `json:"version" db:"version"`
	RuleID         uuid.UUID  `json:"rule_id" db:"rule_id"`
	LevelNumber    int        `json:"level_number" db:"level_number"`
	ThresholdType  string     `json:"threshold_type" db:"threshold_type"`
	ThresholdValue int        `json:"threshold_value" db:"threshold_value"`
	Description    string     `json:"description" db:"description"`
}

// EscalationAction defines an action to execute for an escalation level.
type EscalationAction struct {
	ID           uuid.UUID       `json:"id" db:"id"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at" db:"updated_at"`
	CreatedBy    uuid.UUID       `json:"created_by" db:"created_by"`
	UpdatedBy    uuid.UUID       `json:"updated_by" db:"updated_by"`
	IsDeleted    bool            `json:"is_deleted" db:"is_deleted"`
	DeletedAt    *time.Time      `json:"deleted_at,omitempty" db:"deleted_at"`
	Version      int             `json:"version" db:"version"`
	LevelID      uuid.UUID       `json:"level_id" db:"level_id"`
	ActionType   string          `json:"action_type" db:"action_type"`
	ActionConfig json.RawMessage `json:"action_config" db:"action_config"`
	SortOrder    int             `json:"sort_order" db:"sort_order"`
}
