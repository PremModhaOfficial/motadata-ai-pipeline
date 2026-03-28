// Package application implements SLA target operations.
// [traces-to: US-INC-05.1.01, US-INC-05.1.02, US-INC-05.1.03, US-INC-05.1.04, US-INC-05.1.05, US-INC-05.1.06]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
	"github.com/motadata/platform/services/incident-sla/internal/ports"
)

// SLATargetService orchestrates SLA target operations.
type SLATargetService struct {
	repo      ports.SLATargetRepository
	publisher ports.SLAPublisher
}

// NewSLATargetService creates a new SLATargetService.
func NewSLATargetService(repo ports.SLATargetRepository, publisher ports.SLAPublisher) *SLATargetService {
	return &SLATargetService{repo: repo, publisher: publisher}
}

// Create creates a new SLA target.
// [traces-to: US-INC-05.1.01]
func (s *SLATargetService) Create(ctx context.Context, target *domain.SLATarget) (*domain.SLATarget, error) {
	tenantID, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("create target: %w", err)
	}

	target.ID = uuid.New().String()
	target.TenantID = tenantID
	target.Version = 1
	target.CreatedAt = time.Now().UTC()
	target.UpdatedAt = target.CreatedAt

	if err := target.Validate(); err != nil {
		return nil, apperrors.NewValidation("sla_target", err.Error())
	}

	if err := s.repo.Create(ctx, target); err != nil {
		return nil, fmt.Errorf("create target: %w", err)
	}

	return target, nil
}

// Update modifies an SLA target.
// [traces-to: US-INC-05.1.02]
func (s *SLATargetService) Update(ctx context.Context, id string, target *domain.SLATarget) (*domain.SLATarget, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("update target: %w", err)
	}

	existing.ResponseTimeMinutes = target.ResponseTimeMinutes
	existing.ResolutionTimeMinutes = target.ResolutionTimeMinutes
	existing.CalculationMode = target.CalculationMode
	existing.ScheduleID = target.ScheduleID
	existing.UpdatedAt = time.Now().UTC()
	existing.Version++

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, fmt.Errorf("update target: %w", err)
	}

	return existing, nil
}

// Delete removes an SLA target.
// [traces-to: US-INC-05.1.03]
func (s *SLATargetService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// List returns all SLA targets.
// [traces-to: US-INC-05.1.05]
func (s *SLATargetService) List(ctx context.Context) ([]domain.SLATarget, error) {
	return s.repo.List(ctx)
}
