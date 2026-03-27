// Package domain contains domain-specific error definitions for incident-sla-service.
// [traces-to: US-INC-05.0.01]
// [traces-to: US-INC-05.0.02]
// [traces-to: US-INC-05.0.03]
// [traces-to: US-INC-05.1.01]
// [traces-to: US-INC-05.3.01]
package domain

import (
	sdkerrors "github.com/motadata/platform/pkg/sdk/errors"
)

// Domain-specific sentinel errors.
var (
	ErrBusinessHoursNotFound  = sdkerrors.New("BUSINESS_HOURS_NOT_FOUND", "business hours schedule not found", 404)
	ErrHolidayNotFound        = sdkerrors.New("HOLIDAY_NOT_FOUND", "holiday not found", 404)
	ErrSLATargetNotFound      = sdkerrors.New("SLA_TARGET_NOT_FOUND", "SLA target not found", 404)
	ErrSLATimerNotFound       = sdkerrors.New("SLA_TIMER_NOT_FOUND", "SLA timer not found", 404)
	ErrEscalationRuleNotFound = sdkerrors.New("ESCALATION_RULE_NOT_FOUND", "escalation rule not found", 404)
	ErrDuplicateSLATarget     = sdkerrors.New("DUPLICATE_SLA_TARGET", "SLA target for this priority+type already exists", 409)
	ErrDuplicateHoliday       = sdkerrors.New("DUPLICATE_HOLIDAY", "holiday on this date already exists in the schedule", 409)
	ErrInvalidTimerTransition = sdkerrors.New("INVALID_TIMER_TRANSITION", "invalid timer status transition", 400)
	ErrOptimisticLockConflict = sdkerrors.New("OPTIMISTIC_LOCK_CONFLICT", "resource was modified by another request", 409)
	ErrNameRequired           = sdkerrors.New("NAME_REQUIRED", "name is required", 400)
	ErrInvalidTargetSeconds   = sdkerrors.New("INVALID_TARGET_SECONDS", "target seconds must be positive", 400)
	ErrInvalidPriority        = sdkerrors.New("INVALID_PRIORITY", "priority must be one of: p1, p2, p3, p4", 400)
	ErrInvalidSLAType         = sdkerrors.New("INVALID_SLA_TYPE", "sla_type must be one of: response, resolution", 400)
	ErrInvalidTimezone        = sdkerrors.New("INVALID_TIMEZONE", "timezone must be a valid IANA timezone", 400)
	ErrScheduleIDRequired     = sdkerrors.New("SCHEDULE_ID_REQUIRED", "schedule_id is required", 400)
	ErrHolidayDateRequired    = sdkerrors.New("HOLIDAY_DATE_REQUIRED", "holiday_date is required", 400)
	ErrNoEscalationLevels     = sdkerrors.New("NO_ESCALATION_LEVELS", "at least one escalation level is required", 400)
	ErrNoEscalationActions    = sdkerrors.New("NO_ESCALATION_ACTIONS", "at least one action is required per escalation level", 400)
	ErrInvalidThresholdType   = sdkerrors.New("INVALID_THRESHOLD_TYPE", "threshold_type must be percent_elapsed or minutes_after_breach", 400)
	ErrInvalidThresholdValue  = sdkerrors.New("INVALID_THRESHOLD_VALUE", "threshold_value must be positive", 400)
	ErrInvalidActionType      = sdkerrors.New("INVALID_ACTION_TYPE", "invalid escalation action type", 400)
	ErrInvalidWorkingHours    = sdkerrors.New("INVALID_WORKING_HOURS", "working_hours must be a valid JSON array of day/start/end entries", 400)
	ErrNotImplemented         = sdkerrors.New("NOT_IMPLEMENTED", "not implemented", 501)
)
