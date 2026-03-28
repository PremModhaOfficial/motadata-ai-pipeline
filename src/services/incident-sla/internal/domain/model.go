// Package domain contains the core domain models for incident-sla.
// [traces-to: US-INC-05.0.01, US-INC-05.1.01, US-INC-05.2.01, US-INC-05.3.01, US-INC-05.4.01]
package domain

import (
	"fmt"
	"time"
)

// BusinessHoursSchedule defines working hours for SLA calculation.
// [traces-to: US-INC-05.0.01, US-INC-05.0.02, US-INC-05.0.03, US-INC-05.0.04, US-INC-05.0.05, US-INC-05.0.06]
type BusinessHoursSchedule struct {
	ID          string       `json:"id" msgpack:"id"`
	TenantID    string       `json:"tenant_id" msgpack:"tenant_id"`
	Name        string       `json:"name" msgpack:"name"`
	Timezone    string       `json:"timezone" msgpack:"timezone"`
	WorkingDays []WorkingDay `json:"working_days" msgpack:"working_days"`
	Version     int          `json:"version" msgpack:"version"`
	CreatedAt   time.Time    `json:"created_at" msgpack:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at" msgpack:"updated_at"`
	DeletedAt   *time.Time   `json:"deleted_at,omitempty" msgpack:"deleted_at"`
}

// Validate checks required fields.
func (s *BusinessHoursSchedule) Validate() error {
	if s.TenantID == "" {
		return &ValidationError{Field: "tenant_id", Reason: "is required"}
	}
	if s.Name == "" {
		return &ValidationError{Field: "name", Reason: "is required"}
	}
	if s.Timezone == "" {
		return &ValidationError{Field: "timezone", Reason: "is required"}
	}
	return nil
}

// WorkingDay defines hours for a single day of the week.
type WorkingDay struct {
	DayOfWeek int    `json:"day_of_week" msgpack:"day_of_week"` // 0=Sunday, 6=Saturday
	StartTime string `json:"start_time" msgpack:"start_time"`   // "09:00"
	EndTime   string `json:"end_time" msgpack:"end_time"`       // "17:00"
}

// Holiday is a non-working day exception within a schedule.
type Holiday struct {
	ID         string    `json:"id" msgpack:"id"`
	TenantID   string    `json:"tenant_id" msgpack:"tenant_id"`
	ScheduleID string    `json:"schedule_id" msgpack:"schedule_id"`
	Name       string    `json:"name" msgpack:"name"`
	Date       time.Time `json:"date" msgpack:"date"`
}

// Priority mirrors the incident priority for SLA target matching.
type Priority string

const (
	PriorityP1 Priority = "P1"
	PriorityP2 Priority = "P2"
	PriorityP3 Priority = "P3"
	PriorityP4 Priority = "P4"
)

// SLATarget defines response and resolution time targets per priority.
// [traces-to: US-INC-05.1.01, US-INC-05.1.02, US-INC-05.1.03, US-INC-05.1.04, US-INC-05.1.05, US-INC-05.1.06]
type SLATarget struct {
	ID                    string    `json:"id" msgpack:"id"`
	TenantID              string    `json:"tenant_id" msgpack:"tenant_id"`
	Priority              Priority  `json:"priority" msgpack:"priority"`
	ResponseTimeMinutes   int       `json:"response_time_minutes" msgpack:"response_time_minutes"`
	ResolutionTimeMinutes int       `json:"resolution_time_minutes" msgpack:"resolution_time_minutes"`
	CalculationMode       CalcMode  `json:"calculation_mode" msgpack:"calculation_mode"`
	ScheduleID            string    `json:"schedule_id,omitempty" msgpack:"schedule_id"`
	Version               int       `json:"version" msgpack:"version"`
	CreatedAt             time.Time `json:"created_at" msgpack:"created_at"`
	UpdatedAt             time.Time `json:"updated_at" msgpack:"updated_at"`
}

// Validate checks required fields.
func (t *SLATarget) Validate() error {
	if t.TenantID == "" {
		return &ValidationError{Field: "tenant_id", Reason: "is required"}
	}
	if t.ResponseTimeMinutes <= 0 {
		return &ValidationError{Field: "response_time_minutes", Reason: "must be positive"}
	}
	if t.ResolutionTimeMinutes <= 0 {
		return &ValidationError{Field: "resolution_time_minutes", Reason: "must be positive"}
	}
	return nil
}

// CalcMode determines how elapsed time is calculated.
type CalcMode string

const (
	CalcTwentyFourSeven CalcMode = "TwentyFourSeven"
	CalcBusinessHours   CalcMode = "BusinessHours"
)

// SLATimer tracks the real-time progress of an SLA for an incident.
// [traces-to: US-INC-05.2.01, US-INC-05.2.02, US-INC-05.2.03, US-INC-05.2.04, US-INC-05.2.05, US-INC-05.2.06, US-INC-05.2.07, US-INC-05.2.08, US-INC-05.2.09, US-INC-05.2.10]
type SLATimer struct {
	ID              string     `json:"id" msgpack:"id"`
	TenantID        string     `json:"tenant_id" msgpack:"tenant_id"`
	IncidentID      string     `json:"incident_id" msgpack:"incident_id"`
	TimerType       TimerType  `json:"timer_type" msgpack:"timer_type"`
	TargetMinutes   int        `json:"target_minutes" msgpack:"target_minutes"`
	CalculationMode CalcMode   `json:"calculation_mode" msgpack:"calculation_mode"`
	ScheduleID      string     `json:"schedule_id,omitempty" msgpack:"schedule_id"`
	State           TimerState `json:"state" msgpack:"state"`
	ElapsedMinutes  int        `json:"elapsed_minutes" msgpack:"elapsed_minutes"`
	StartedAt       time.Time  `json:"started_at" msgpack:"started_at"`
	PausedAt        *time.Time `json:"paused_at,omitempty" msgpack:"paused_at"`
	BreachedAt      *time.Time `json:"breached_at,omitempty" msgpack:"breached_at"`
	MetAt           *time.Time `json:"met_at,omitempty" msgpack:"met_at"`
	LastTickAt      time.Time  `json:"last_tick_at" msgpack:"last_tick_at"`
	Version         int        `json:"version" msgpack:"version"`
	CreatedAt       time.Time  `json:"created_at" msgpack:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" msgpack:"updated_at"`
}

// TimerType distinguishes response from resolution timers.
type TimerType string

const (
	TimerResponse   TimerType = "Response"
	TimerResolution TimerType = "Resolution"
)

// TimerState represents the lifecycle state of an SLA timer.
type TimerState string

const (
	TimerRunning  TimerState = "Running"
	TimerPaused   TimerState = "Paused"
	TimerMet      TimerState = "Met"
	TimerBreached TimerState = "Breached"
)

// TimerStatus is a read-only view of timer state for API responses.
type TimerStatus struct {
	TimerType       TimerType  `json:"timer_type"`
	State           TimerState `json:"state"`
	TargetMinutes   int        `json:"target_minutes"`
	ElapsedMinutes  int        `json:"elapsed_minutes"`
	RemainingMinutes int       `json:"remaining_minutes"`
	PercentElapsed  float64    `json:"percent_elapsed"`
	BreachedAt      *time.Time `json:"breached_at,omitempty"`
	MetAt           *time.Time `json:"met_at,omitempty"`
}

// EscalationRule defines when and how to escalate an incident.
// [traces-to: US-INC-05.3.01, US-INC-05.3.02, US-INC-05.3.03, US-INC-05.3.04, US-INC-05.3.05, US-INC-05.3.06, US-INC-05.3.07, US-INC-05.3.08, US-INC-05.3.09]
type EscalationRule struct {
	ID        string    `json:"id" msgpack:"id"`
	TenantID  string    `json:"tenant_id" msgpack:"tenant_id"`
	Priority  Priority  `json:"priority" msgpack:"priority"`
	Name      string    `json:"name" msgpack:"name"`
	IsActive  bool      `json:"is_active" msgpack:"is_active"`
	Version   int       `json:"version" msgpack:"version"`
	CreatedAt time.Time `json:"created_at" msgpack:"created_at"`
	UpdatedAt time.Time `json:"updated_at" msgpack:"updated_at"`
}

// Validate checks required fields.
func (r *EscalationRule) Validate() error {
	if r.TenantID == "" {
		return &ValidationError{Field: "tenant_id", Reason: "is required"}
	}
	if r.Name == "" {
		return &ValidationError{Field: "name", Reason: "is required"}
	}
	return nil
}

// EscalationLevel defines a single level in an escalation rule.
type EscalationLevel struct {
	ID             string             `json:"id" msgpack:"id"`
	RuleID         string             `json:"rule_id" msgpack:"rule_id"`
	LevelNumber    int                `json:"level_number" msgpack:"level_number"`
	ThresholdType  ThresholdType      `json:"threshold_type" msgpack:"threshold_type"`
	ThresholdValue int                `json:"threshold_value" msgpack:"threshold_value"`
	Actions        []EscalationAction `json:"actions" msgpack:"actions"`
}

// ThresholdType specifies when the escalation level triggers.
type ThresholdType string

const (
	ThresholdPercentage ThresholdType = "PercentageElapsed"
	ThresholdOnBreach   ThresholdType = "OnBreach"
	ThresholdPostBreach ThresholdType = "PostBreachMinutes"
)

// EscalationAction defines what happens when an escalation level triggers.
type EscalationAction struct {
	ID         string     `json:"id" msgpack:"id"`
	LevelID    string     `json:"level_id" msgpack:"level_id"`
	ActionType ActionType `json:"action_type" msgpack:"action_type"`
	TargetID   string     `json:"target_id,omitempty" msgpack:"target_id"`
	FieldName  string     `json:"field_name,omitempty" msgpack:"field_name"`
	FieldValue string     `json:"field_value,omitempty" msgpack:"field_value"`
}

// ActionType enumerates escalation action types.
type ActionType string

const (
	ActionNotifyUser   ActionType = "NotifyUser"
	ActionNotifyGroup  ActionType = "NotifyGroup"
	ActionReassign     ActionType = "Reassign"
	ActionChangeField  ActionType = "ChangeField"
	ActionChangeStatus ActionType = "ChangeStatus"
)

// EscalationExecution records a triggered escalation action.
type EscalationExecution struct {
	ID         string    `json:"id" msgpack:"id"`
	TenantID   string    `json:"tenant_id" msgpack:"tenant_id"`
	RuleID     string    `json:"rule_id" msgpack:"rule_id"`
	LevelID    string    `json:"level_id" msgpack:"level_id"`
	IncidentID string    `json:"incident_id" msgpack:"incident_id"`
	ExecutedAt time.Time `json:"executed_at" msgpack:"executed_at"`
}

// BusinessHoursCalculator computes business-hours-aware elapsed time.
// [traces-to: US-INC-05.2.05]
type BusinessHoursCalculator struct{}

// CalculateElapsed computes elapsed minutes considering business hours and holidays.
func (c *BusinessHoursCalculator) CalculateElapsed(
	startedAt time.Time,
	now time.Time,
	mode CalcMode,
	schedule *BusinessHoursSchedule,
	holidays []Holiday,
) (elapsedMinutes int, err error) {
	if mode == CalcTwentyFourSeven || schedule == nil {
		diff := now.Sub(startedAt)
		return int(diff.Minutes()), nil
	}

	loc, err := time.LoadLocation(schedule.Timezone)
	if err != nil {
		return 0, fmt.Errorf("load timezone %s: %w", schedule.Timezone, err)
	}

	holidayMap := make(map[string]bool)
	for _, h := range holidays {
		holidayMap[h.Date.In(loc).Format("2006-01-02")] = true
	}

	dayMap := make(map[int]WorkingDay)
	for _, wd := range schedule.WorkingDays {
		dayMap[wd.DayOfWeek] = wd
	}

	current := startedAt.In(loc)
	end := now.In(loc)
	total := 0

	for current.Before(end) {
		dateStr := current.Format("2006-01-02")
		if holidayMap[dateStr] {
			current = time.Date(current.Year(), current.Month(), current.Day()+1, 0, 0, 0, 0, loc)
			continue
		}

		wd, ok := dayMap[int(current.Weekday())]
		if !ok {
			current = time.Date(current.Year(), current.Month(), current.Day()+1, 0, 0, 0, 0, loc)
			continue
		}

		dayStart, _ := time.Parse("15:04", wd.StartTime)
		dayEnd, _ := time.Parse("15:04", wd.EndTime)

		workStart := time.Date(current.Year(), current.Month(), current.Day(),
			dayStart.Hour(), dayStart.Minute(), 0, 0, loc)
		workEnd := time.Date(current.Year(), current.Month(), current.Day(),
			dayEnd.Hour(), dayEnd.Minute(), 0, 0, loc)

		effectiveStart := current
		if effectiveStart.Before(workStart) {
			effectiveStart = workStart
		}

		effectiveEnd := end
		if effectiveEnd.After(workEnd) {
			effectiveEnd = workEnd
		}

		if effectiveStart.Before(effectiveEnd) {
			total += int(effectiveEnd.Sub(effectiveStart).Minutes())
		}

		current = time.Date(current.Year(), current.Month(), current.Day()+1, 0, 0, 0, 0, loc)
	}

	return total, nil
}

// ValidationError represents a domain validation failure.
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return "validation: " + e.Field + " " + e.Reason
}
