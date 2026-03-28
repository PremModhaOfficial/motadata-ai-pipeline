// Package application implements worklog operations for incident-collab.
// [traces-to: US-INC-04.2.01, US-INC-04.2.02, US-INC-04.2.03, US-INC-04.2.04, US-INC-04.2.05, US-INC-04.2.06]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
	"github.com/motadata/platform/services/incident-collab/internal/ports"
)

// WorklogService orchestrates worklog operations.
type WorklogService struct {
	domainSvc *domain.WorklogService
	repo      ports.WorklogRepository
	publisher ports.CollabPublisher
}

// NewWorklogService creates a new WorklogService.
func NewWorklogService(repo ports.WorklogRepository, publisher ports.CollabPublisher) *WorklogService {
	return &WorklogService{
		domainSvc: &domain.WorklogService{},
		repo:      repo,
		publisher: publisher,
	}
}

// Add creates a new worklog entry.
// [traces-to: US-INC-04.2.01]
func (s *WorklogService) Add(ctx context.Context, entry *domain.WorklogEntry) (*domain.WorklogEntry, error) {
	tenantID, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("add worklog: %w", err)
	}

	entry.ID = uuid.New().String()
	entry.TenantID = tenantID
	entry.AgentID = tenant.UserIDFromContext(ctx)
	entry.Version = 1
	entry.CreatedAt = time.Now().UTC()
	entry.UpdatedAt = entry.CreatedAt

	if err := entry.Validate(); err != nil {
		return nil, apperrors.NewValidation("worklog", err.Error())
	}

	if err := s.repo.Create(ctx, entry); err != nil {
		return nil, fmt.Errorf("add worklog: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishWorklogAdded(ctx, entry)
	}

	return entry, nil
}

// Update modifies a worklog entry.
// [traces-to: US-INC-04.2.02]
func (s *WorklogService) Update(ctx context.Context, id string, hours, minutes int, description string) (*domain.WorklogEntry, error) {
	entry, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("update worklog: %w", err)
	}

	entry.Hours = hours
	entry.Minutes = minutes
	entry.Description = description
	entry.UpdatedAt = time.Now().UTC()
	entry.Version++

	if err := entry.Validate(); err != nil {
		return nil, apperrors.NewValidation("worklog", err.Error())
	}

	if err := s.repo.Update(ctx, entry); err != nil {
		return nil, fmt.Errorf("update worklog: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishWorklogUpdated(ctx, entry)
	}

	return entry, nil
}

// Delete removes a worklog entry.
// [traces-to: US-INC-04.2.03]
func (s *WorklogService) Delete(ctx context.Context, id string) error {
	entry, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("delete worklog: %w", err)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete worklog: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishWorklogDeleted(ctx, id, entry.IncidentID, entry.TenantID)
	}

	return nil
}

// List returns worklog entries for an incident with totals.
// [traces-to: US-INC-04.2.04]
func (s *WorklogService) List(ctx context.Context, incidentID string) ([]domain.WorklogEntry, int, int, error) {
	entries, err := s.repo.ListByIncident(ctx, incidentID)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("list worklogs: %w", err)
	}

	totalH, totalM := s.domainSvc.CalculateTotal(entries)
	return entries, totalH, totalM, nil
}
