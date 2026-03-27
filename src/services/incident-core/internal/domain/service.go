// Package domain provides the domain service for incident business rule validation.
// [traces-to: US-INC-01.1.01]
package domain

import (
	"fmt"
)

// validPriorities is the set of allowed priority values.
var validPriorities = map[string]bool{
	PriorityP1: true,
	PriorityP2: true,
	PriorityP3: true,
	PriorityP4: true,
}

// validSources is the set of allowed source values.
var validSources = map[string]bool{
	SourceAgent:  true,
	SourcePortal: true,
	SourceAPI:    true,
}

// Service provides domain-level business rule validation for incidents.
type Service struct{}

// NewService creates a new domain Service.
func NewService() *Service {
	return &Service{}
}

// ValidateTransition checks whether a status transition is allowed.
func (s *Service) ValidateTransition(currentStatus, newStatus string) error {
	allowed, ok := ValidTransitions[currentStatus]
	if !ok {
		return fmt.Errorf("validate transition: %w", ErrInvalidStatusTransition)
	}
	for _, a := range allowed {
		if a == newStatus {
			return nil
		}
	}
	return fmt.Errorf("transition from %s to %s: %w", currentStatus, newStatus, ErrInvalidStatusTransition)
}

// ValidateIncident checks that mandatory fields are present on an incident
// and that constrained fields contain valid values.
// [traces-to: US-INC-01.1.01]
func (s *Service) ValidateIncident(inc *Incident) error {
	if inc.Title == "" {
		return ErrTitleRequired
	}
	if inc.Priority != "" && !validPriorities[inc.Priority] {
		return ErrInvalidPriority
	}
	if inc.Source != "" && !validSources[inc.Source] {
		return ErrInvalidSource
	}
	return nil
}
