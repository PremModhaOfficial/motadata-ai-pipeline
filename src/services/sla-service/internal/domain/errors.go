// Package domain provides domain-specific errors for the SLA service.
// [traces-to: US-INC-05.0.01, US-INC-05.0.05, US-INC-05.1.01, US-INC-05.3.01]
package domain

import "github.com/motadata/platform/pkg/errors"

// Domain-specific sentinel errors.
var (
	ErrPolicyNotFound        = errors.New("POLICY_NOT_FOUND", "SLA policy not found")
	ErrTargetNotFound        = errors.New("TARGET_NOT_FOUND", "SLA target not found")
	ErrBusinessHoursNotFound = errors.New("BUSINESS_HOURS_NOT_FOUND", "business hours schedule not found")
	ErrTimerNotFound         = errors.New("TIMER_NOT_FOUND", "SLA timer not found")
	ErrEscalationNotFound    = errors.New("ESCALATION_NOT_FOUND", "escalation rule not found")
	ErrTimerAlreadyRunning   = errors.New("TIMER_ALREADY_RUNNING", "SLA timer is already running")
	ErrTimerNotRunning       = errors.New("TIMER_NOT_RUNNING", "SLA timer is not running")
	ErrScheduleInUse         = errors.New("SCHEDULE_IN_USE", "business hours schedule is used by an SLA policy")
	ErrDuplicateName         = errors.New("DUPLICATE_NAME", "a resource with this name already exists")
	ErrDuplicateHoliday      = errors.New("DUPLICATE_HOLIDAY", "a holiday with this date already exists for this schedule")
	ErrRuleHasActiveTimer    = errors.New("RULE_HAS_ACTIVE_TIMER", "escalation rule cannot be deleted while timers are active")
	ErrDuplicateTarget       = errors.New("DUPLICATE_TARGET", "an SLA target for this priority already exists in this policy")
	ErrDefaultPolicyExists   = errors.New("DEFAULT_POLICY_EXISTS", "a default SLA policy already exists")
)
