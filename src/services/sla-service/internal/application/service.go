// Package application provides application services for the SLA service.
// [traces-to: US-INC-05.1.06]
package application

import (
	"context"
	"fmt"

	"github.com/motadata/platform/services/sla-service/internal/ports"
)

// SLATimerService handles SLA timer lifecycle (stub for timer batch).
type SLATimerService struct {
	timerRepo ports.SLATimerRepository
	pub       ports.EventPublisher
}

// NewSLATimerService creates a new SLATimerService.
func NewSLATimerService(timerRepo ports.SLATimerRepository, pub ports.EventPublisher) *SLATimerService {
	return &SLATimerService{timerRepo: timerRepo, pub: pub}
}

// GetStatus returns the current SLA timer status for an incident.
func (s *SLATimerService) GetStatus(ctx context.Context, tenantID, incidentID string) ([]byte, error) {
	result, err := s.timerRepo.GetByIncident(ctx, tenantID, incidentID)
	if err != nil {
		return nil, fmt.Errorf("get timer status: %w", err)
	}
	return result, nil
}

// HandleIncidentCreated processes an incident created event.
func (s *SLATimerService) HandleIncidentCreated(_ context.Context, _ []byte) error {
	// Timer creation logic is in a separate batch (timer service stories).
	return nil
}

// HandleStatusChanged processes an incident status changed event.
func (s *SLATimerService) HandleStatusChanged(_ context.Context, _ []byte) error {
	// Timer state transition logic is in a separate batch.
	return nil
}
