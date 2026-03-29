// Package domain provides escalation rule domain types.
// [traces-to: US-INC-05.3.01, US-INC-05.3.02, US-INC-05.3.03, US-INC-05.3.04]
// [traces-to: US-INC-05.3.05, US-INC-05.3.06, US-INC-05.3.07, US-INC-05.3.08]
// [traces-to: US-INC-05.3.09]
package domain

import (
	"fmt"
	"time"
)

// ActionType defines escalation action types.
const (
	ActionTypeNotify        = "notify"
	ActionTypeReassign      = "reassign"
	ActionTypeNotifyManager = "notify_manager"
	ActionTypeChangeField   = "change_field"
)

// ValidActionTypes lists all supported action types.
var ValidActionTypes = []string{
	ActionTypeNotify, ActionTypeReassign,
	ActionTypeNotifyManager, ActionTypeChangeField,
}

// IsValidActionType checks if the action type is supported.
func IsValidActionType(a string) bool {
	for _, v := range ValidActionTypes {
		if a == v {
			return true
		}
	}
	return false
}

// ThresholdType defines when the escalation triggers.
const (
	ThresholdTypePercentage   = "percentage"
	ThresholdTypeOnBreach     = "on_breach"
	ThresholdTypePostBreach   = "post_breach"
)

// EscalationRule defines when and how to escalate.
type EscalationRule struct {
	ID        string            `msgpack:"id"`
	TenantID  string            `msgpack:"tenant_id"`
	PolicyID  string            `msgpack:"policy_id"`
	Priority  string            `msgpack:"priority"`
	Name      string            `msgpack:"name"`
	Levels    []EscalationLevel `msgpack:"levels"`
	SortOrder int               `msgpack:"sort_order"`
	IsActive  bool              `msgpack:"is_active"`
	Version   int               `msgpack:"version"`
	IsDeleted bool              `msgpack:"is_deleted"`
	CreatedAt time.Time         `msgpack:"created_at"`
	UpdatedAt time.Time         `msgpack:"updated_at"`
}

// Validate checks the escalation rule fields.
func (r *EscalationRule) Validate() error {
	if r.Name == "" {
		return fmt.Errorf("escalation rule name is required")
	}
	if r.PolicyID == "" {
		return fmt.Errorf("policy_id is required")
	}
	if !IsValidPriority(r.Priority) {
		return fmt.Errorf("invalid priority %q", r.Priority)
	}
	if len(r.Levels) == 0 {
		return fmt.Errorf("at least one escalation level is required")
	}
	for i, lvl := range r.Levels {
		if err := lvl.Validate(); err != nil {
			return fmt.Errorf("level[%d]: %w", i, err)
		}
	}
	// Validate level ordering
	for i := 1; i < len(r.Levels); i++ {
		if r.Levels[i].LevelOrder <= r.Levels[i-1].LevelOrder {
			return fmt.Errorf("level orders must be strictly increasing")
		}
	}
	return nil
}

// EscalationLevel defines a level within an escalation rule.
type EscalationLevel struct {
	ID            string   `msgpack:"id"`
	RuleID        string   `msgpack:"rule_id"`
	LevelOrder    int      `msgpack:"level_order"`
	ThresholdType string   `msgpack:"threshold_type"`
	ThresholdPct  int      `msgpack:"threshold_pct"`
	ActionType    string   `msgpack:"action_type"`
	ActionTarget  string   `msgpack:"action_target"`
	RecipientIDs  []string `msgpack:"recipient_ids"`
}

// Validate checks the escalation level fields.
func (l *EscalationLevel) Validate() error {
	if l.LevelOrder < 1 || l.LevelOrder > 10 {
		return fmt.Errorf("level_order must be 1-10")
	}
	if l.ThresholdType == "" {
		return fmt.Errorf("threshold_type is required")
	}
	if l.ThresholdType == ThresholdTypePercentage && (l.ThresholdPct < 1 || l.ThresholdPct > 200) {
		return fmt.Errorf("threshold_pct must be 1-200 for percentage type")
	}
	if !IsValidActionType(l.ActionType) {
		return fmt.Errorf("invalid action_type %q", l.ActionType)
	}
	return nil
}

// TimerState represents the state of an SLA timer.
const (
	TimerRunning   = "running"
	TimerPaused    = "paused"
	TimerBreached  = "breached"
	TimerCompleted = "completed"
)

// TimerType represents the type of SLA timer.
const (
	TimerTypeResponse   = "response"
	TimerTypeResolution = "resolution"
)

// SLATimer tracks elapsed time for an incident's SLA target.
type SLATimer struct {
	ID              string    `msgpack:"id"`
	TenantID        string    `msgpack:"tenant_id"`
	IncidentID      string    `msgpack:"incident_id"`
	TargetID        string    `msgpack:"target_id"`
	TimerType       string    `msgpack:"timer_type"`
	State           string    `msgpack:"state"`
	ElapsedMinutes  int       `msgpack:"elapsed_minutes"`
	TargetMinutes   int       `msgpack:"target_minutes"`
	WarningPct      int       `msgpack:"warning_pct"`
	WarningNotified bool      `msgpack:"warning_notified"`
	StartedAt       time.Time `msgpack:"started_at"`
	PausedAt        time.Time `msgpack:"paused_at"`
	BreachedAt      time.Time `msgpack:"breached_at"`
	CompletedAt     time.Time `msgpack:"completed_at"`
	Version         int       `msgpack:"version"`
}

// RemainingMinutes returns minutes remaining before breach.
func (t *SLATimer) RemainingMinutes() int {
	remaining := t.TargetMinutes - t.ElapsedMinutes
	if remaining < 0 {
		return 0
	}
	return remaining
}

// PercentElapsed returns the percentage of target time consumed.
func (t *SLATimer) PercentElapsed() int {
	if t.TargetMinutes <= 0 {
		return 100
	}
	return (t.ElapsedMinutes * 100) / t.TargetMinutes
}

// IsWarningThresholdReached checks if warning threshold is reached.
func (t *SLATimer) IsWarningThresholdReached() bool {
	if t.WarningPct <= 0 {
		return false
	}
	return t.PercentElapsed() >= t.WarningPct
}
