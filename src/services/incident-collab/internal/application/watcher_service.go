// Package application implements watcher operations for incident-collab.
// [traces-to: US-INC-04.3.01, US-INC-04.3.02, US-INC-04.3.03, US-INC-04.3.04]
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

// WatcherService orchestrates watcher operations.
type WatcherService struct {
	repo      ports.WatcherRepository
	publisher ports.CollabPublisher
}

// NewWatcherService creates a new WatcherService.
func NewWatcherService(repo ports.WatcherRepository, publisher ports.CollabPublisher) *WatcherService {
	return &WatcherService{repo: repo, publisher: publisher}
}

// Add adds a user as a watcher for an incident.
// [traces-to: US-INC-04.3.01]
func (s *WatcherService) Add(ctx context.Context, incidentID, userID string) (*domain.Watcher, error) {
	tenantID, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("add watcher: %w", err)
	}

	exists, err := s.repo.Exists(ctx, incidentID, userID)
	if err != nil {
		return nil, fmt.Errorf("add watcher: %w", err)
	}
	if exists {
		return nil, &apperrors.AppError{Code: apperrors.ErrConflict.Code, Message: "user is already watching this incident"}
	}

	watcher := &domain.Watcher{
		ID:         uuid.New().String(),
		TenantID:   tenantID,
		IncidentID: incidentID,
		UserID:     userID,
		CreatedAt:  time.Now().UTC(),
	}

	if err := s.repo.Add(ctx, watcher); err != nil {
		return nil, fmt.Errorf("add watcher: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishWatcherAdded(ctx, watcher)
	}

	return watcher, nil
}

// Remove removes a watcher.
// [traces-to: US-INC-04.3.02]
func (s *WatcherService) Remove(ctx context.Context, incidentID, userID string) error {
	tenantID, _ := tenant.FromContext(ctx)
	if err := s.repo.Remove(ctx, incidentID, userID); err != nil {
		return fmt.Errorf("remove watcher: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishWatcherRemoved(ctx, incidentID, userID, tenantID)
	}

	return nil
}

// List returns all watchers for an incident.
// [traces-to: US-INC-04.3.03]
func (s *WatcherService) List(ctx context.Context, incidentID string) ([]domain.Watcher, error) {
	return s.repo.ListByIncident(ctx, incidentID)
}
