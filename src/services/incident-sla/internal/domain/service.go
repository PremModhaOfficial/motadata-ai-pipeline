// Package domain provides domain-level validation for incident-sla-service.
// [traces-to: US-INC-05.0.01]
// [traces-to: US-INC-05.0.02]
// [traces-to: US-INC-05.0.03]
// [traces-to: US-INC-05.1.01]
// [traces-to: US-INC-05.3.01]
package domain

import (
	"encoding/json"
	"time"
)

// Service provides domain-level business rule validation.
type Service struct{}

// NewService creates a new domain Service.
func NewService() *Service {
	return &Service{}
}

// ValidatePriority checks whether a priority value is valid.
func (s *Service) ValidatePriority(priority string) bool {
	switch priority {
	case PriorityP1, PriorityP2, PriorityP3, PriorityP4:
		return true
	}
	return false
}

// ValidateSLAType checks whether an SLA type is valid.
func (s *Service) ValidateSLAType(slaType string) bool {
	return slaType == SLATypeResponse || slaType == SLATypeResolution
}

// ValidateTimezone checks whether a timezone string is a valid IANA timezone.
func (s *Service) ValidateTimezone(tz string) bool {
	if tz == "" {
		return false
	}
	_, err := time.LoadLocation(tz)
	return err == nil
}

// ValidateThresholdType checks whether a threshold type is valid.
func (s *Service) ValidateThresholdType(t string) bool {
	return t == ThresholdPercentElapsed || t == ThresholdMinutesAfterBreach
}

// ValidateActionType checks whether an escalation action type is valid.
func (s *Service) ValidateActionType(t string) bool {
	switch t {
	case ActionNotifyUser, ActionNotifyGroup, ActionReassignAgent,
		ActionReassignGroup, ActionChangeField, ActionChangeStatus:
		return true
	}
	return false
}

// WorkingHoursEntry represents a single working period within a day.
type WorkingHoursEntry struct {
	Day   int    `json:"day"`
	Start string `json:"start"`
	End   string `json:"end"`
}

// ValidateWorkingHours parses and validates working hours JSON.
func (s *Service) ValidateWorkingHours(raw json.RawMessage) ([]WorkingHoursEntry, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}

	var entries []WorkingHoursEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, ErrInvalidWorkingHours
	}

	for _, e := range entries {
		if e.Day < 0 || e.Day > 6 {
			return nil, ErrInvalidWorkingHours
		}
		if !isValidTimeStr(e.Start) || !isValidTimeStr(e.End) {
			return nil, ErrInvalidWorkingHours
		}
	}
	return entries, nil
}

// isValidTimeStr checks HH:MM format.
func isValidTimeStr(t string) bool {
	if len(t) != 5 || t[2] != ':' {
		return false
	}
	h := (t[0]-'0')*10 + (t[1] - '0')
	m := (t[3]-'0')*10 + (t[4] - '0')
	return h <= 23 && m <= 59
}
