// Package application provides use case orchestration for incident-config-service.
// [traces-to: scaffold]
// [traces-to: US-INC-02.1.01]
// [traces-to: US-INC-02.1.02]
// [traces-to: US-INC-02.1.03]
// [traces-to: US-INC-02.1.04]
// [traces-to: US-INC-02.1.05]
// [traces-to: US-INC-02.1.06]
// [traces-to: US-INC-02.2.01]
// [traces-to: US-INC-02.2.02]
// [traces-to: US-INC-02.2.03]
// [traces-to: US-INC-02.2.05]
package application

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	sdkdb "github.com/motadata/platform/pkg/sdk/database"
	"github.com/motadata/platform/services/incident-config/internal/domain"
	"github.com/motadata/platform/services/incident-config/internal/ports"
)

// createCategoryRequest is the JSON payload for creating a category.
type createCategoryRequest struct {
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	ParentID     *string `json:"parent_id,omitempty"`
	IsSelectable *bool   `json:"is_selectable,omitempty"`
	SortOrder    *int    `json:"sort_order,omitempty"`
}

// updateCategoryRequest is the JSON payload for updating a category.
// [traces-to: US-INC-02.1.02]
type updateCategoryRequest struct {
	Name         *string `json:"name,omitempty"`
	Description  *string `json:"description,omitempty"`
	IsSelectable *bool   `json:"is_selectable,omitempty"`
	SortOrder    *int    `json:"sort_order,omitempty"`
	Version      int     `json:"version"`
}

// moveCategoryRequest is the JSON payload for moving a category.
// [traces-to: US-INC-02.1.04]
type moveCategoryRequest struct {
	NewParentID *string `json:"new_parent_id,omitempty"`
}

// CategoryAppService orchestrates category use cases.
type CategoryAppService struct {
	pool       *pgxpool.Pool
	categories ports.CategoryStorer
	publisher  ports.EventPublisher
	domainSvc  *domain.Service
}

// NewCategoryAppService creates a new CategoryAppService.
func NewCategoryAppService(pool *pgxpool.Pool, categories ports.CategoryStorer, publisher ports.EventPublisher) *CategoryAppService {
	return &CategoryAppService{
		pool:       pool,
		categories: categories,
		publisher:  publisher,
		domainSvc:  domain.NewService(),
	}
}

// Create creates a new category node in the hierarchy.
func (s *CategoryAppService) Create(ctx context.Context, schemaName, tenantID string, req json.RawMessage) (json.RawMessage, error) {
	var input createCategoryRequest
	if err := json.Unmarshal(req, &input); err != nil {
		return nil, fmt.Errorf("unmarshal create category request: %w", err)
	}

	if err := s.domainSvc.ValidateCategoryName(input.Name); err != nil {
		return nil, err
	}

	var createdCat *domain.Category

	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var parentID *uuid.UUID
		if input.ParentID != nil && *input.ParentID != "" {
			pid, err := uuid.Parse(*input.ParentID)
			if err != nil {
				return fmt.Errorf("invalid parent_id: %w", err)
			}
			parentID = &pid
		}

		exists, err := s.categories.ExistsByNameAndParent(ctx, tx, input.Name, parentID)
		if err != nil {
			return fmt.Errorf("check name uniqueness: %w", err)
		}
		if exists {
			return domain.ErrCategoryNameDuplicate
		}

		createdBy := uuid.Nil
		var cat *domain.Category

		if parentID != nil {
			parent, err := s.categories.GetByID(ctx, tx, *parentID)
			if err != nil {
				return fmt.Errorf("get parent category: %w", err)
			}
			newDepth := parent.Depth + 1
			if err := s.domainSvc.ValidateCategoryDepth(newDepth); err != nil {
				return err
			}
			cat = domain.NewChildCategory(input.Name, *parentID, parent.Path, parent.Depth, createdBy)
		} else {
			cat = domain.NewCategory(input.Name, createdBy)
		}

		cat.Description = input.Description
		if input.IsSelectable != nil {
			cat.IsSelectable = *input.IsSelectable
		}
		if input.SortOrder != nil {
			cat.SortOrder = *input.SortOrder
		}

		if err := s.categories.Create(ctx, tx, cat); err != nil {
			return fmt.Errorf("create category: %w", err)
		}

		createdCat = cat
		return nil
	})
	if err != nil {
		return nil, err
	}

	_ = s.publisher.PublishCategoryCreated(ctx, tenantID, createdCat)

	result, err := json.Marshal(createdCat)
	if err != nil {
		return nil, fmt.Errorf("marshal created category: %w", err)
	}
	return result, nil
}

// Get retrieves a category by ID.
func (s *CategoryAppService) Get(ctx context.Context, schemaName string, id uuid.UUID) (*domain.Category, error) {
	var cat *domain.Category
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		cat, err = s.categories.GetByID(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	return cat, nil
}

// Update modifies an existing category (rename, edit description, etc.).
// [traces-to: US-INC-02.1.02]
func (s *CategoryAppService) Update(ctx context.Context, schemaName, tenantID string, id uuid.UUID, req json.RawMessage) (json.RawMessage, error) {
	var input updateCategoryRequest
	if err := json.Unmarshal(req, &input); err != nil {
		return nil, fmt.Errorf("unmarshal update category request: %w", err)
	}

	if input.Name != nil {
		if err := s.domainSvc.ValidateCategoryName(*input.Name); err != nil {
			return nil, err
		}
	}

	var updated *domain.Category

	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		cat, err := s.categories.GetByID(ctx, tx, id)
		if err != nil {
			return err
		}

		if input.Version != cat.Version {
			return domain.ErrOptimisticLockConflict
		}

		if input.Name != nil {
			// Check name uniqueness under same parent.
			exists, err := s.categories.ExistsByNameAndParent(ctx, tx, *input.Name, cat.ParentID)
			if err != nil {
				return fmt.Errorf("check name uniqueness: %w", err)
			}
			if exists && *input.Name != cat.Name {
				return domain.ErrCategoryNameDuplicate
			}
			cat.Name = *input.Name
		}
		if input.Description != nil {
			cat.Description = *input.Description
		}
		if input.IsSelectable != nil {
			cat.IsSelectable = *input.IsSelectable
		}
		if input.SortOrder != nil {
			cat.SortOrder = *input.SortOrder
		}

		cat.UpdatedAt = time.Now().UTC()

		if err := s.categories.Update(ctx, tx, cat); err != nil {
			return err
		}

		// Re-read with updated version.
		updated, err = s.categories.GetByID(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, err
	}

	_ = s.publisher.PublishCategoryUpdated(ctx, tenantID, updated)

	result, err := json.Marshal(updated)
	if err != nil {
		return nil, fmt.Errorf("marshal updated category: %w", err)
	}
	return result, nil
}

// Deactivate archives a category if it has no active children.
// [traces-to: US-INC-02.1.03]
func (s *CategoryAppService) Deactivate(ctx context.Context, schemaName, tenantID string, id uuid.UUID, version int) error {
	return sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		cat, err := s.categories.GetByID(ctx, tx, id)
		if err != nil {
			return err
		}
		if cat.IsArchived {
			return domain.ErrCategoryInactive
		}

		// Check for active children.
		children, err := s.categories.ListChildren(ctx, tx, id)
		if err != nil {
			return fmt.Errorf("list children: %w", err)
		}
		for _, child := range children {
			if !child.IsArchived {
				return domain.ErrCategoryHasActiveChild
			}
		}

		return s.categories.SetArchived(ctx, tx, id, true, version)
	})
}

// Reactivate un-archives a category.
// [traces-to: US-INC-02.1.06]
func (s *CategoryAppService) Reactivate(ctx context.Context, schemaName, tenantID string, id uuid.UUID, version int) error {
	return sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		cat, err := s.categories.GetByID(ctx, tx, id)
		if err != nil {
			return err
		}
		if !cat.IsArchived {
			return domain.ErrCategoryAlreadyActive
		}

		return s.categories.SetArchived(ctx, tx, id, false, version)
	})
}

// Delete soft-deletes a category.
func (s *CategoryAppService) Delete(ctx context.Context, schemaName string, id uuid.UUID, version int) error {
	return sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		return s.categories.SoftDelete(ctx, tx, id, version)
	})
}

// ListTree returns all categories as a tree structure.
// [traces-to: US-INC-02.1.05]
func (s *CategoryAppService) ListTree(ctx context.Context, schemaName string) (json.RawMessage, error) {
	var tree []*domain.CategoryTreeNode

	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		cats, err := s.categories.ListAll(ctx, tx)
		if err != nil {
			return fmt.Errorf("list all categories: %w", err)
		}
		tree = domain.BuildCategoryTree(cats)
		return nil
	})
	if err != nil {
		return nil, err
	}

	result, err := json.Marshal(tree)
	if err != nil {
		return nil, fmt.Errorf("marshal category tree: %w", err)
	}
	return result, nil
}

// List returns categories matching query parameters.
func (s *CategoryAppService) List(ctx context.Context, schemaName string, queryJSON []byte) ([]byte, error) {
	var data []byte
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		data, err = s.categories.List(ctx, tx, queryJSON)
		return err
	})
	return data, err
}

// Move moves a category to a new parent.
// [traces-to: US-INC-02.1.04]
func (s *CategoryAppService) Move(ctx context.Context, schemaName, tenantID string, id uuid.UUID, req json.RawMessage) error {
	var input moveCategoryRequest
	if err := json.Unmarshal(req, &input); err != nil {
		return fmt.Errorf("unmarshal move category request: %w", err)
	}

	var newParentID *uuid.UUID
	if input.NewParentID != nil && *input.NewParentID != "" {
		pid, err := uuid.Parse(*input.NewParentID)
		if err != nil {
			return fmt.Errorf("invalid new_parent_id: %w", err)
		}
		newParentID = &pid
	}

	return sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		return s.categories.MoveSubtree(ctx, tx, id, newParentID)
	})
}
