// Package domain provides domain event types for the SLA service.
// [traces-to: US-INC-05.0.01, US-INC-05.1.01, US-INC-05.3.01]
// [traces-to: US-INC-05.2.01, US-INC-05.2.07, US-INC-05.2.08]
// [traces-to: US-INC-05.4.01, US-INC-05.4.02, US-INC-05.4.03]
package domain

// BusinessHoursCreatedEvent is emitted when a business hours schedule is created.
type BusinessHoursCreatedEvent struct {
	ScheduleID string `msgpack:"schedule_id"`
	TenantID   string `msgpack:"tenant_id"`
	Name       string `msgpack:"name"`
}

// BusinessHoursUpdatedEvent is emitted when a business hours schedule is updated.
type BusinessHoursUpdatedEvent struct {
	ScheduleID string `msgpack:"schedule_id"`
	TenantID   string `msgpack:"tenant_id"`
}

// BusinessHoursDeletedEvent is emitted when a business hours schedule is deleted.
type BusinessHoursDeletedEvent struct {
	ScheduleID string `msgpack:"schedule_id"`
	TenantID   string `msgpack:"tenant_id"`
}

// HolidayAddedEvent is emitted when a holiday is added to a schedule.
type HolidayAddedEvent struct {
	HolidayID  string `msgpack:"holiday_id"`
	ScheduleID string `msgpack:"schedule_id"`
	TenantID   string `msgpack:"tenant_id"`
}

// SLAPolicyCreatedEvent is emitted when an SLA policy is created.
type SLAPolicyCreatedEvent struct {
	PolicyID string `msgpack:"policy_id"`
	TenantID string `msgpack:"tenant_id"`
	Name     string `msgpack:"name"`
}

// SLAPolicyUpdatedEvent is emitted when an SLA policy is updated.
type SLAPolicyUpdatedEvent struct {
	PolicyID string `msgpack:"policy_id"`
	TenantID string `msgpack:"tenant_id"`
}

// SLATargetSetEvent is emitted when an SLA target is created or updated.
type SLATargetSetEvent struct {
	TargetID string `msgpack:"target_id"`
	PolicyID string `msgpack:"policy_id"`
	Priority string `msgpack:"priority"`
	TenantID string `msgpack:"tenant_id"`
}

// EscalationRuleCreatedEvent is emitted when an escalation rule is created.
type EscalationRuleCreatedEvent struct {
	RuleID   string `msgpack:"rule_id"`
	PolicyID string `msgpack:"policy_id"`
	TenantID string `msgpack:"tenant_id"`
}

// EscalationRuleUpdatedEvent is emitted when an escalation rule is updated.
type EscalationRuleUpdatedEvent struct {
	RuleID   string `msgpack:"rule_id"`
	TenantID string `msgpack:"tenant_id"`
}

// EscalationRuleDeletedEvent is emitted when an escalation rule is deleted.
type EscalationRuleDeletedEvent struct {
	RuleID   string `msgpack:"rule_id"`
	TenantID string `msgpack:"tenant_id"`
}

// TimerStartedEvent is emitted when an SLA timer starts.
type TimerStartedEvent struct {
	TimerID    string `msgpack:"timer_id"`
	IncidentID string `msgpack:"incident_id"`
	TimerType  string `msgpack:"timer_type"`
	TenantID   string `msgpack:"tenant_id"`
}

// TimerPausedEvent is emitted when an SLA timer is paused.
type TimerPausedEvent struct {
	TimerID    string `msgpack:"timer_id"`
	IncidentID string `msgpack:"incident_id"`
	TenantID   string `msgpack:"tenant_id"`
}

// TimerResumedEvent is emitted when an SLA timer is resumed.
type TimerResumedEvent struct {
	TimerID    string `msgpack:"timer_id"`
	IncidentID string `msgpack:"incident_id"`
	TenantID   string `msgpack:"tenant_id"`
}

// TimerBreachedEvent is emitted when an SLA timer breaches.
type TimerBreachedEvent struct {
	TimerID    string `msgpack:"timer_id"`
	IncidentID string `msgpack:"incident_id"`
	TimerType  string `msgpack:"timer_type"`
	TenantID   string `msgpack:"tenant_id"`
}

// TimerWarningEvent is emitted when an SLA timer reaches warning threshold.
type TimerWarningEvent struct {
	TimerID        string `msgpack:"timer_id"`
	IncidentID     string `msgpack:"incident_id"`
	TimerType      string `msgpack:"timer_type"`
	ElapsedMinutes int    `msgpack:"elapsed_minutes"`
	TargetMinutes  int    `msgpack:"target_minutes"`
	ThresholdPct   int    `msgpack:"threshold_pct"`
	TenantID       string `msgpack:"tenant_id"`
}

// TimerCompletedEvent is emitted when an SLA timer completes.
type TimerCompletedEvent struct {
	TimerID    string `msgpack:"timer_id"`
	IncidentID string `msgpack:"incident_id"`
	TenantID   string `msgpack:"tenant_id"`
}

// EscalationTriggeredEvent is emitted when an escalation fires.
type EscalationTriggeredEvent struct {
	RuleID       string `msgpack:"rule_id"`
	IncidentID   string `msgpack:"incident_id"`
	TenantID     string `msgpack:"tenant_id"`
	LevelOrder   int    `msgpack:"level_order"`
	ActionType   string `msgpack:"action_type"`
	ActionTarget string `msgpack:"action_target"`
}

// IncidentCreatedEvent is received from incident-service (CSC-002).
type IncidentCreatedEvent struct {
	IncidentID string `msgpack:"incident_id"`
	Priority   string `msgpack:"priority"`
	Status     string `msgpack:"status"`
	CategoryID string `msgpack:"category_id"`
	CreatedAt  string `msgpack:"created_at"`
	TenantID   string `msgpack:"tenant_id"`
}

// IncidentStatusChangedEvent is received from incident-service (CSC-004).
type IncidentStatusChangedEvent struct {
	IncidentID string   `msgpack:"incident_id"`
	OldStatus  string   `msgpack:"old_status"`
	NewStatus  string   `msgpack:"new_status"`
	ChangedBy  string   `msgpack:"changed_by"`
	WatcherIDs []string `msgpack:"watcher_ids"`
	TenantID   string   `msgpack:"tenant_id"`
}

// IncidentAssignedEvent is received from incident-service (CSC-003).
type IncidentAssignedEvent struct {
	IncidentID string `msgpack:"incident_id"`
	AssigneeID string `msgpack:"assignee_id"`
	GroupID    string `msgpack:"group_id"`
	AssignedBy string `msgpack:"assigned_by"`
	TenantID   string `msgpack:"tenant_id"`
}

// IncidentResolvedEvent is received from incident-service (CSC-007).
type IncidentResolvedEvent struct {
	IncidentID string `msgpack:"incident_id"`
	ResolvedAt string `msgpack:"resolved_at"`
	ResolvedBy string `msgpack:"resolved_by"`
	TenantID   string `msgpack:"tenant_id"`
}
