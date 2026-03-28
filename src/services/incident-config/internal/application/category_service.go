// Package application implements the incident-config application layer.
// [traces-to: US-INC-02.1.01, US-INC-02.1.02, US-INC-02.1.03, US-INC-02.1.04, US-INC-02.1.05, US-INC-02.2.01, US-INC-02.2.02, US-INC-02.2.03, US-INC-02.2.04, US-INC-02.2.05]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
	dalclient "github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/services/incident-config/internal/domain"
	"github.com/motadata/platform/services/incident-config/internal/ports"
)

// CategoryService orchestrates category operations.
type CategoryService struct {
	domainSvc *domain.CategoryService
	repo      ports.CategoryRepository
	publisher ports.ConfigPublisher
}

// NewCategoryService creates a new CategoryService.
func NewCategoryService(repo ports.CategoryRepository, publisher ports.ConfigPublisher) *CategoryService {
	return &CategoryService{
		domainSvc: &domain.CategoryService{},
		repo:      repo,
		publisher: publisher,
	}
}

// Create creates a new category node.
// [traces-to: US-INC-02.1.01]
func (s *CategoryService) Create(ctx context.Context, node *domain.CategoryNode) (*domain.CategoryNode, error) {
	tenantID, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("create category: %w", err)
	}

	node.ID = uuid.New().String()
	node.TenantID = tenantID
	node.Version = 1
	node.CreatedAt = time.Now().UTC()
	node.UpdatedAt = node.CreatedAt

	if err := s.domainSvc.ValidateCreate(ctx, node); err != nil {
		return nil, apperrors.NewValidation("category", err.Error())
	}

	if err := s.repo.Create(ctx, node); err != nil {
		return nil, fmt.Errorf("create category: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishCategoryCreated(ctx, node)
	}

	return node, nil
}

// Update modifies an existing category node.
// [traces-to: US-INC-02.1.02]
func (s *CategoryService) Update(ctx context.Context, id string, name string) (*domain.CategoryNode, error) {
	node, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("update category: %w", err)
	}

	node.Name = name
	node.UpdatedAt = time.Now().UTC()
	node.Version++

	if err := s.repo.Update(ctx, node); err != nil {
		return nil, fmt.Errorf("update category: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishCategoryUpdated(ctx, node)
	}

	return node, nil
}

// Archive soft-archives a category.
// [traces-to: US-INC-02.1.04]
func (s *CategoryService) Archive(ctx context.Context, id string) error {
	node, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("archive category: %w", err)
	}

	hasChildren, err := s.repo.HasChildren(ctx, id)
	if err != nil {
		return fmt.Errorf("archive category: %w", err)
	}

	if err := s.domainSvc.ValidateArchive(ctx, node, hasChildren); err != nil {
		return apperrors.NewValidation("category", err.Error())
	}

	node.IsArchived = true
	node.UpdatedAt = time.Now().UTC()
	node.Version++

	if err := s.repo.Update(ctx, node); err != nil {
		return fmt.Errorf("archive category: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishCategoryArchived(ctx, id, node.TenantID)
	}

	return nil
}

// GetTree returns the category tree.
// [traces-to: US-INC-02.1.05]
func (s *CategoryService) GetTree(ctx context.Context, rootID string) ([]domain.CategoryTreeNode, error) {
	nodes, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get category tree: %w", err)
	}
	return s.domainSvc.BuildTree(ctx, nodes, rootID), nil
}

// List returns categories matching the filter.
// [traces-to: US-INC-02.1.03]
func (s *CategoryService) List(ctx context.Context, filter *domain.CategoryFilter) (*dalclient.Result, error) {
	return s.repo.List(ctx, filter)
}

// Reorder updates sort orders for categories.
// [traces-to: US-INC-02.1.06]
func (s *CategoryService) Reorder(ctx context.Context, items []domain.ReorderItem) error {
	return s.repo.Reorder(ctx, items)
}

// GetSetting retrieves a category setting by key.
// [traces-to: US-INC-02.2.04]
func (s *CategoryService) GetSetting(ctx context.Context, key string) (*domain.CategorySetting, error) {
	return s.repo.GetSetting(ctx, key)
}

// UpdateSetting updates a category setting.
// [traces-to: US-INC-02.2.04]
func (s *CategoryService) UpdateSetting(ctx context.Context, key, value string) (*domain.CategorySetting, error) {
	userID := tenant.UserIDFromContext(ctx)
	if err := s.repo.UpdateSetting(ctx, key, value, userID); err != nil {
		return nil, fmt.Errorf("update setting: %w", err)
	}

	tenantID, _ := tenant.FromContext(ctx)
	if s.publisher != nil {
		_ = s.publisher.PublishSettingChanged(ctx, key, value, tenantID)
	}

	return s.repo.GetSetting(ctx, key)
}
