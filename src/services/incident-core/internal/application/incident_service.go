// Package application implements the incident-core application layer.
// [traces-to: US-INC-01.1.01]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-core/internal/domain"
	"github.com/motadata/platform/services/incident-core/internal/ports"
)

// IncidentService orchestrates incident operations.
type IncidentService struct {
	repo      ports.IncidentRepository
	audit     ports.AuditRepository
	publisher ports.EventPublisher
}

// NewIncidentService creates a new IncidentService.
func NewIncidentService(repo ports.IncidentRepository, audit ports.AuditRepository, publisher ports.EventPublisher) *IncidentService {
	return &IncidentService{
		repo:      repo,
		audit:     audit,
		publisher: publisher,
	}
}

// CreateIncident creates a new incident.
// [traces-to: US-INC-01.1.01]
func (s *IncidentService) CreateIncident(ctx context.Context, incident *domain.Incident) error {
	tenantID, err := tenant.FromContext(ctx)
	if err != nil {
		return fmt.Errorf("create incident: %w", err)
	}

	incident.ID = uuid.New().String()
	incident.TenantID = tenantID
	incident.Status = domain.StatusOpen
	incident.Version = 1
	incident.CreatedAt = time.Now().UTC()
	incident.UpdatedAt = incident.CreatedAt

	if err := incident.Validate(); err != nil {
		return apperrors.NewValidation("incident", err.Error())
	}

	if err := s.repo.Create(ctx, incident); err != nil {
		return fmt.Errorf("create incident: %w", err)
	}

	// Record audit entry
	_ = s.audit.Create(ctx, &domain.AuditEntry{
		ID:         uuid.New().String(),
		TenantID:   tenantID,
		IncidentID: incident.ID,
		ActorID:    tenant.UserIDFromContext(ctx),
		Action:     "created",
		CreatedAt:  time.Now().UTC(),
	})

	// Publish domain event
	if s.publisher != nil {
		_ = s.publisher.PublishIncidentCreated(ctx, incident)
	}

	return nil
}

// GetIncident retrieves an incident by ID.
// [traces-to: US-INC-01.1.02]
func (s *IncidentService) GetIncident(ctx context.Context, id string) (*domain.Incident, error) {
	incident, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get incident: %w", err)
	}
	return incident, nil
}

// UpdateIncident updates an existing incident.
// [traces-to: US-INC-01.1.03]
func (s *IncidentService) UpdateIncident(ctx context.Context, id string, updates map[string]interface{}) (*domain.Incident, error) {
	incident, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("update incident: %w", err)
	}

	// Apply updates
	if title, ok := updates["title"].(string); ok {
		incident.Title = title
	}
	if desc, ok := updates["description"].(string); ok {
		incident.Description = desc
	}
	if priority, ok := updates["priority"].(string); ok {
		incident.Priority = domain.IncidentPriority(priority)
	}
	if categoryID, ok := updates["category_id"].(string); ok {
		incident.CategoryID = categoryID
	}

	incident.UpdatedAt = time.Now().UTC()
	incident.Version++

	if err := s.repo.Update(ctx, incident); err != nil {
		return nil, fmt.Errorf("update incident: %w", err)
	}

	// Audit
	_ = s.audit.Create(ctx, &domain.AuditEntry{
		ID:         uuid.New().String(),
		TenantID:   incident.TenantID,
		IncidentID: incident.ID,
		ActorID:    tenant.UserIDFromContext(ctx),
		Action:     "updated",
		Changes:    updates,
		CreatedAt:  time.Now().UTC(),
	})

	if s.publisher != nil {
		_ = s.publisher.PublishIncidentUpdated(ctx, incident, updates)
	}

	return incident, nil
}

// ChangeStatus transitions an incident to a new status.
// [traces-to: US-INC-01.1.04]
func (s *IncidentService) ChangeStatus(ctx context.Context, id string, newStatus domain.IncidentStatus) (*domain.Incident, error) {
	incident, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("change status: %w", err)
	}

	oldStatus := incident.Status
	if !oldStatus.CanTransitionTo(newStatus) {
		return nil, &apperrors.AppError{
			Code:    apperrors.ErrInvalidTransition.Code,
			Message: fmt.Sprintf("cannot transition from %s to %s", oldStatus, newStatus),
		}
	}

	incident.Status = newStatus
	incident.UpdatedAt = time.Now().UTC()
	incident.Version++

	now := time.Now().UTC()
	if newStatus == domain.StatusResolved {
		incident.ResolvedAt = &now
	}
	if newStatus == domain.StatusClosed {
		incident.ClosedAt = &now
	}

	if err := s.repo.Update(ctx, incident); err != nil {
		return nil, fmt.Errorf("change status: %w", err)
	}

	// Audit
	_ = s.audit.Create(ctx, &domain.AuditEntry{
		ID:         uuid.New().String(),
		TenantID:   incident.TenantID,
		IncidentID: incident.ID,
		ActorID:    tenant.UserIDFromContext(ctx),
		Action:     "status_changed",
		Changes:    map[string]interface{}{"old_status": string(oldStatus), "new_status": string(newStatus)},
		CreatedAt:  now,
	})

	if s.publisher != nil {
		_ = s.publisher.PublishIncidentStatusChanged(ctx, incident, oldStatus, newStatus)
	}

	return incident, nil
}

// AssignIncident assigns an incident to a user.
// [traces-to: US-INC-01.2.01]
func (s *IncidentService) AssignIncident(ctx context.Context, id, assigneeID string) (*domain.Incident, error) {
	incident, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("assign incident: %w", err)
	}

	incident.AssigneeID = assigneeID
	incident.UpdatedAt = time.Now().UTC()
	incident.Version++

	if err := s.repo.Update(ctx, incident); err != nil {
		return nil, fmt.Errorf("assign incident: %w", err)
	}

	// Audit
	_ = s.audit.Create(ctx, &domain.AuditEntry{
		ID:         uuid.New().String(),
		TenantID:   incident.TenantID,
		IncidentID: incident.ID,
		ActorID:    tenant.UserIDFromContext(ctx),
		Action:     "assigned",
		Changes:    map[string]interface{}{"assignee_id": assigneeID},
		CreatedAt:  time.Now().UTC(),
	})

	if s.publisher != nil {
		_ = s.publisher.PublishIncidentAssigned(ctx, incident, assigneeID)
	}

	return incident, nil
}

// DeleteIncident soft-deletes an incident.
// [traces-to: US-INC-01.1.06]
func (s *IncidentService) DeleteIncident(ctx context.Context, id string) error {
	incident, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("delete incident: %w", err)
	}

	now := time.Now().UTC()
	incident.DeletedAt = &now
	incident.UpdatedAt = now

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete incident: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishIncidentDeleted(ctx, id, incident.TenantID)
	}

	return nil
}

// ListIncidents lists incidents with filters.
// [traces-to: US-INC-01.3.01]
func (s *IncidentService) ListIncidents(ctx context.Context, filters ports.ListFilters) ([]*domain.Incident, int64, error) {
	return s.repo.List(ctx, filters)
}
