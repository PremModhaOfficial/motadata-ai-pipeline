// Package application provides category management for the incident service.
// [traces-to: US-INC-02.1.01, US-INC-02.1.02, US-INC-02.1.03, US-INC-02.1.04, US-INC-02.1.05, US-INC-02.1.06]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/motadata/platform/pkg/errors"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/incident-service/internal/domain"
	"github.com/motadata/platform/services/incident-service/internal/ports"
)

// CategoryService handles category hierarchy operations.
type CategoryService struct {
	categoryRepo ports.CategoryRepository
	incidentRepo ports.IncidentRepository
	pub          ports.EventPublisher
}

// NewCategoryService creates a new CategoryService.
func NewCategoryService(categoryRepo ports.CategoryRepository, incidentRepo ports.IncidentRepository, pub ports.EventPublisher) *CategoryService {
	return &CategoryService{categoryRepo: categoryRepo, incidentRepo: incidentRepo, pub: pub}
}

// Create creates a new category. If parentID is provided, validates parent exists.
func (s *CategoryService) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	name, _ := data["name"].(string)
	if name == "" {
		return nil, errors.ErrValidation.WithMessage("category name is required")
	}

	id := uuid.New().String()
	now := time.Now().UTC()
	parentID, _ := data["parent_id"].(string)

	// Validate parent exists if specified
	if parentID != "" {
		parentData, err := s.categoryRepo.GetByID(ctx, tenantID, parentID)
		if err != nil || parentData == nil {
			return nil, domain.ErrCategoryNotFound.WithMessage("parent category not found")
		}
	}

	data["id"] = id
	data["is_active"] = true
	data["version"] = 1
	data["is_deleted"] = false
	data["created_at"] = now
	data["updated_at"] = now

	result, err := s.categoryRepo.Create(ctx, tenantID, data)
	if err != nil {
		return nil, fmt.Errorf("create category: %w", err)
	}

	// Publish category.created event
	actorID := extractActorID(ctx)
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.category.created",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.CategoryCreatedEvent{
			CategoryID: id,
			TenantID:   tenantID,
			Name:       name,
			ParentID:   parentID,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "category", "created")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return result, nil
}

// Get retrieves a category by ID.
func (s *CategoryService) Get(ctx context.Context, tenantID, categoryID string) ([]byte, error) {
	if categoryID == "" {
		return nil, errors.ErrValidation.WithMessage("category_id is required")
	}
	return s.categoryRepo.GetByID(ctx, tenantID, categoryID)
}

// Update modifies category fields.
func (s *CategoryService) Update(ctx context.Context, tenantID, categoryID string, data map[string]interface{}) ([]byte, error) {
	if categoryID == "" {
		return nil, errors.ErrValidation.WithMessage("category_id is required")
	}

	now := time.Now().UTC()
	data["updated_at"] = now

	version := 0
	if v, ok := data["version"]; ok {
		switch vt := v.(type) {
		case int:
			version = vt
		case float64:
			version = int(vt)
		}
		delete(data, "version")
	}

	result, err := s.categoryRepo.Update(ctx, tenantID, categoryID, data, version)
	if err != nil {
		return nil, fmt.Errorf("update category: %w", err)
	}

	// Publish category.updated event
	actorID := extractActorID(ctx)
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.category.updated",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.CategoryUpdatedEvent{
			CategoryID: categoryID,
			TenantID:   tenantID,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "category", "updated")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return result, nil
}

// Delete soft-deletes a category. Prevents deletion if category has children or linked incidents.
func (s *CategoryService) Delete(ctx context.Context, tenantID, categoryID string) error {
	if categoryID == "" {
		return errors.ErrValidation.WithMessage("category_id is required")
	}

	// Check for child categories
	childCount, err := s.categoryRepo.CountChildren(ctx, tenantID, categoryID)
	if err != nil {
		return fmt.Errorf("check category children: %w", err)
	}
	if childCount > 0 {
		return domain.ErrCategoryHasChildren
	}

	// Check for linked incidents
	incidentCount, err := s.incidentRepo.CountByCategoryID(ctx, tenantID, categoryID)
	if err != nil {
		return fmt.Errorf("check category incidents: %w", err)
	}
	if incidentCount > 0 {
		return domain.ErrCategoryHasIncidents
	}

	_, err = s.categoryRepo.Delete(ctx, tenantID, categoryID)
	if err != nil {
		return fmt.Errorf("delete category: %w", err)
	}

	// Publish category.deleted event
	actorID := extractActorID(ctx)
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.category.deleted",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.CategoryDeletedEvent{
			CategoryID: categoryID,
			TenantID:   tenantID,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "category", "deleted")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return nil
}

// Tree retrieves the full category tree for a tenant.
func (s *CategoryService) Tree(ctx context.Context, tenantID string) ([]byte, error) {
	return s.categoryRepo.Tree(ctx, tenantID)
}

// List returns paginated categories with optional incident counts.
func (s *CategoryService) List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	return s.categoryRepo.List(ctx, tenantID, page, pageSize)
}

// GetDefault retrieves the default category for a tenant.
func (s *CategoryService) GetDefault(ctx context.Context, tenantID string) ([]byte, error) {
	return s.categoryRepo.GetDefault(ctx, tenantID)
}
