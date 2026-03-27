// Package application provides use case orchestration for incident-collab-service.
// [traces-to: US-INC-04.1.01]
// [traces-to: US-INC-04.1.02]
// [traces-to: US-INC-04.1.03]
// [traces-to: US-INC-04.1.04]
// [traces-to: US-INC-04.1.05]
// [traces-to: US-INC-04.1.06]
// [traces-to: US-INC-04.1.07]
// [traces-to: US-INC-04.1.08]
package application

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	sdkdb "github.com/motadata/platform/pkg/sdk/database"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
	"github.com/motadata/platform/services/incident-collab/internal/ports"
)

// ConversationAppService orchestrates conversation entry use cases.
type ConversationAppService struct {
	pool          *pgxpool.Pool
	conversations ports.ConversationStorer
	publisher     ports.EventPublisher
	domainSvc     *domain.Service
}

// NewConversationAppService creates a new ConversationAppService.
func NewConversationAppService(pool *pgxpool.Pool, conversations ports.ConversationStorer, publisher ports.EventPublisher, domainSvc *domain.Service) *ConversationAppService {
	return &ConversationAppService{pool: pool, conversations: conversations, publisher: publisher, domainSvc: domainSvc}
}

// createConversationRequest is the JSON request body for creating a conversation entry.
type createConversationRequest struct {
	IncidentID  string `json:"incident_id"`
	AuthorID    string `json:"author_id"`
	Body        string `json:"body"`
	Visibility  string `json:"visibility"`
	ContentType string `json:"content_type"`
}

// Create adds a new conversation entry.
// [traces-to: US-INC-04.1.01]
// [traces-to: US-INC-04.1.02]
func (s *ConversationAppService) Create(ctx context.Context, schemaName, tenantID string, req json.RawMessage) (json.RawMessage, error) {
	var r createConversationRequest
	if err := json.Unmarshal(req, &r); err != nil {
		return nil, fmt.Errorf("unmarshal create conversation request: %w", err)
	}

	r.Body = strings.TrimSpace(r.Body)
	if r.Body == "" {
		return nil, domain.ErrBodyRequired
	}

	incidentID, err := uuid.Parse(r.IncidentID)
	if err != nil {
		return nil, fmt.Errorf("parse incident_id: %w", err)
	}
	authorID, err := uuid.Parse(r.AuthorID)
	if err != nil {
		return nil, fmt.Errorf("parse author_id: %w", err)
	}

	visibility := r.Visibility
	if visibility == "" {
		visibility = domain.VisibilityPublic
	}
	if visibility != domain.VisibilityPublic && visibility != domain.VisibilityInternal {
		return nil, fmt.Errorf("invalid visibility: %s", visibility)
	}

	entry := domain.NewConversationEntry(incidentID, authorID, r.Body, visibility)
	if r.ContentType != "" {
		entry.ContentType = r.ContentType
	}

	err = sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		return s.conversations.Create(ctx, tx, entry)
	})
	if err != nil {
		return nil, fmt.Errorf("create conversation entry: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishConversationAdded(ctx, tenantID, entry)
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return nil, fmt.Errorf("marshal conversation entry: %w", err)
	}
	return data, nil
}

// editConversationRequest is the JSON request for editing a conversation entry.
type editConversationRequest struct {
	Body        string `json:"body"`
	Visibility  string `json:"visibility"`
	ContentType string `json:"content_type"`
	UpdatedBy   string `json:"updated_by"`
	Version     int    `json:"version"`
}

// Update modifies an existing conversation entry. Enforces author-only edit within 15min window.
// [traces-to: US-INC-04.1.05]
func (s *ConversationAppService) Update(ctx context.Context, schemaName, tenantID string, id uuid.UUID, req json.RawMessage) (json.RawMessage, error) {
	var r editConversationRequest
	if err := json.Unmarshal(req, &r); err != nil {
		return nil, fmt.Errorf("unmarshal update conversation request: %w", err)
	}

	r.Body = strings.TrimSpace(r.Body)
	if r.Body == "" {
		return nil, domain.ErrBodyRequired
	}

	updatedBy, err := uuid.Parse(r.UpdatedBy)
	if err != nil {
		return nil, fmt.Errorf("parse updated_by: %w", err)
	}

	var updated *domain.ConversationEntry
	err = sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		existing, err := s.conversations.GetByID(ctx, tx, id)
		if err != nil {
			return err
		}

		// Enforce edit window: only author, within 15 minutes.
		if s.domainSvc != nil {
			if err := s.domainSvc.CanEditEntry(existing.AuthorID, updatedBy, existing.CreatedAt); err != nil {
				return err
			}
		}

		existing.Body = r.Body
		if r.Visibility != "" {
			existing.Visibility = r.Visibility
		}
		if r.ContentType != "" {
			existing.ContentType = r.ContentType
		}
		existing.UpdatedBy = updatedBy
		existing.EditedBy = &updatedBy
		existing.Version = r.Version

		if err := s.conversations.Update(ctx, tx, existing); err != nil {
			return err
		}
		updated = existing
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("update conversation entry: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishConversationUpdated(ctx, tenantID, updated)
	}

	data, err := json.Marshal(updated)
	if err != nil {
		return nil, fmt.Errorf("marshal conversation entry: %w", err)
	}
	return data, nil
}

// deleteConversationRequest is the JSON request for deleting a conversation entry.
type deleteConversationRequest struct {
	ActorID string `json:"actor_id"`
	IsAdmin bool   `json:"is_admin"`
	Version int    `json:"version"`
}

// Delete soft-deletes a conversation entry. Allowed by author or admin.
// [traces-to: US-INC-04.1.06]
func (s *ConversationAppService) Delete(ctx context.Context, schemaName, tenantID string, id uuid.UUID, req json.RawMessage) error {
	var r deleteConversationRequest
	if err := json.Unmarshal(req, &r); err != nil {
		return fmt.Errorf("unmarshal delete conversation request: %w", err)
	}

	actorID, err := uuid.Parse(r.ActorID)
	if err != nil {
		return fmt.Errorf("parse actor_id: %w", err)
	}

	err = sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		existing, err := s.conversations.GetByID(ctx, tx, id)
		if err != nil {
			return err
		}

		if s.domainSvc != nil {
			if err := s.domainSvc.CanDeleteEntry(existing.AuthorID, actorID, r.IsAdmin); err != nil {
				return err
			}
		}

		return s.conversations.SoftDelete(ctx, tx, id, r.Version)
	})
	if err != nil {
		return fmt.Errorf("delete conversation entry: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishConversationDeleted(ctx, tenantID, id)
	}
	return nil
}

// ListByIncident returns conversation entries for an incident.
// [traces-to: US-INC-04.1.03]
func (s *ConversationAppService) ListByIncident(ctx context.Context, schemaName string, incidentID uuid.UUID, queryJSON []byte) ([]byte, error) {
	var result []byte
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		result, err = s.conversations.ListByIncident(ctx, tx, incidentID, queryJSON)
		return err
	})
	return result, err
}

// CountByIncident returns the count of conversation entries for an incident.
// [traces-to: US-INC-04.1.07]
func (s *ConversationAppService) CountByIncident(ctx context.Context, schemaName string, incidentID uuid.UUID) (int64, error) {
	var count int64
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		count, err = s.conversations.CountByIncident(ctx, tx, incidentID)
		return err
	})
	return count, err
}

// toggleVisibilityRequest is the JSON request for toggling visibility.
type toggleVisibilityRequest struct {
	NewVisibility string `json:"new_visibility"`
	Version       int    `json:"version"`
}

// ToggleVisibility changes the visibility of a conversation entry.
// [traces-to: US-INC-04.1.08]
func (s *ConversationAppService) ToggleVisibility(ctx context.Context, schemaName, tenantID string, id uuid.UUID, req json.RawMessage) error {
	var r toggleVisibilityRequest
	if err := json.Unmarshal(req, &r); err != nil {
		return fmt.Errorf("unmarshal toggle visibility request: %w", err)
	}

	if s.domainSvc != nil {
		if err := s.domainSvc.ValidateVisibility(r.NewVisibility); err != nil {
			return err
		}
	}

	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		return s.conversations.UpdateVisibility(ctx, tx, id, r.NewVisibility, r.Version)
	})
	if err != nil {
		return fmt.Errorf("toggle conversation visibility: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishConversationVisibilityChanged(ctx, tenantID, id, r.NewVisibility)
	}
	return nil
}
