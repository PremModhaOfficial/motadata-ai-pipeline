// Package application implements the incident-collab application layer.
// [traces-to: US-INC-04.1.01, US-INC-04.1.02, US-INC-04.1.03, US-INC-04.1.04, US-INC-04.1.05, US-INC-04.1.06, US-INC-04.1.07, US-INC-04.1.08]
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

// ConversationService orchestrates conversation operations.
type ConversationService struct {
	domainSvc *domain.ConversationService
	repo      ports.ConversationRepository
	publisher ports.CollabPublisher
}

// NewConversationService creates a new ConversationService.
func NewConversationService(repo ports.ConversationRepository, publisher ports.CollabPublisher) *ConversationService {
	return &ConversationService{
		domainSvc: &domain.ConversationService{},
		repo:      repo,
		publisher: publisher,
	}
}

// Add creates a new conversation entry.
// [traces-to: US-INC-04.1.01]
func (s *ConversationService) Add(ctx context.Context, entry *domain.ConversationEntry) (*domain.ConversationEntry, error) {
	tenantID, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("add conversation: %w", err)
	}

	entry.ID = uuid.New().String()
	entry.TenantID = tenantID
	entry.AuthorID = tenant.UserIDFromContext(ctx)
	entry.Version = 1
	entry.CreatedAt = time.Now().UTC()
	entry.UpdatedAt = entry.CreatedAt

	if err := entry.Validate(); err != nil {
		return nil, apperrors.NewValidation("conversation", err.Error())
	}

	if err := s.repo.Create(ctx, entry); err != nil {
		return nil, fmt.Errorf("add conversation: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishConversationAdded(ctx, entry)
	}

	return entry, nil
}

// Update modifies a conversation entry's content.
// [traces-to: US-INC-04.1.02]
func (s *ConversationService) Update(ctx context.Context, id, content string) (*domain.ConversationEntry, error) {
	entry, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("update conversation: %w", err)
	}

	userID := tenant.UserIDFromContext(ctx)
	if entry.AuthorID != userID {
		return nil, &apperrors.AppError{Code: apperrors.ErrForbidden.Code, Message: "can only edit own entries"}
	}

	entry.Content = content
	entry.IsEdited = true
	entry.UpdatedAt = time.Now().UTC()
	entry.Version++

	if err := s.repo.Update(ctx, entry); err != nil {
		return nil, fmt.Errorf("update conversation: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishConversationUpdated(ctx, entry)
	}

	return entry, nil
}

// Delete soft-deletes a conversation entry.
// [traces-to: US-INC-04.1.03]
func (s *ConversationService) Delete(ctx context.Context, id string) error {
	entry, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("delete conversation: %w", err)
	}

	userID := tenant.UserIDFromContext(ctx)
	if entry.AuthorID != userID {
		return &apperrors.AppError{Code: apperrors.ErrForbidden.Code, Message: "can only delete own entries"}
	}

	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return fmt.Errorf("delete conversation: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishConversationDeleted(ctx, id, entry.IncidentID, entry.TenantID)
	}

	return nil
}

// List returns conversation entries for an incident, filtered by visibility.
// [traces-to: US-INC-04.1.04, US-INC-04.1.08]
func (s *ConversationService) List(ctx context.Context, incidentID string) ([]domain.ConversationEntry, error) {
	entries, err := s.repo.ListByIncident(ctx, incidentID)
	if err != nil {
		return nil, fmt.Errorf("list conversations: %w", err)
	}

	roles := tenant.RolesFromContext(ctx)
	return s.domainSvc.FilterByVisibility(entries, roles), nil
}
