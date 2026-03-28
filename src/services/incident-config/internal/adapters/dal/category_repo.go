// Package dal implements repository interfaces using the DAL NATS client.
// Entity services NEVER import pgxpool -- all DB operations go through DAL.
// [traces-to: US-INC-02.1.01]
package dal

import (
	"context"
	"fmt"
	"time"

	dalclient "github.com/motadata/platform/pkg/dal"
	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/services/incident-config/internal/domain"
)

// CategoryRepo implements ports.CategoryRepository using the DAL client.
type CategoryRepo struct {
	dal *dalclient.Client
}

// NewCategoryRepo creates a new CategoryRepo.
func NewCategoryRepo(dal *dalclient.Client) *CategoryRepo {
	return &CategoryRepo{dal: dal}
}

// Create inserts a new category via DAL.
func (r *CategoryRepo) Create(ctx context.Context, node *domain.CategoryNode) error {
	qs := dalclient.QueryStruct{
		Operation: "insert",
		Table:     "categories",
		Values: map[string]interface{}{
			"id": node.ID, "tenant_id": node.TenantID, "name": node.Name,
			"parent_id": node.ParentID, "is_parent_only": node.IsParentOnly,
			"sort_order": node.SortOrder, "is_archived": node.IsArchived,
			"version": node.Version, "created_at": node.CreatedAt, "updated_at": node.UpdatedAt,
		},
	}
	_, err := r.dal.Mutate(ctx, qs)
	if err != nil {
		return fmt.Errorf("insert category: %w", err)
	}
	return nil
}

// GetByID retrieves a category by ID via DAL.
func (r *CategoryRepo) GetByID(ctx context.Context, id string) (*domain.CategoryNode, error) {
	qs := dalclient.QueryStruct{
		Operation: "select",
		Table:     "categories",
		Columns:   []interface{}{"id", "tenant_id", "name", "parent_id", "is_parent_only", "sort_order", "is_archived", "version", "created_at", "updated_at"},
		Where:     &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}, {Field: "deleted_at", Op: "is_null"}}},
		Limit:     1,
	}
	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return nil, fmt.Errorf("get category: %w", err)
	}
	if result.Total == 0 {
		return nil, apperrors.NewNotFound("category", id)
	}
	return mapResultToCategory(result, 0), nil
}

// Update modifies a category via DAL.
func (r *CategoryRepo) Update(ctx context.Context, node *domain.CategoryNode) error {
	qs := dalclient.QueryStruct{
		Operation: "update",
		Table:     "categories",
		Where:     &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: node.ID}}},
		Values: map[string]interface{}{
			"name": node.Name, "is_archived": node.IsArchived,
			"sort_order": node.SortOrder, "version": node.Version, "updated_at": node.UpdatedAt,
		},
	}
	_, err := r.dal.Mutate(ctx, qs)
	if err != nil {
		return fmt.Errorf("update category: %w", err)
	}
	return nil
}

// List retrieves categories matching filter via DAL.
func (r *CategoryRepo) List(ctx context.Context, filter *domain.CategoryFilter) (*dalclient.Result, error) {
	conditions := []dalclient.Condition{{Field: "deleted_at", Op: "is_null"}}
	if filter != nil {
		if filter.ParentID != "" {
			conditions = append(conditions, dalclient.Condition{Field: "parent_id", Op: "eq", Value: filter.ParentID})
		}
		if filter.IsArchived != nil {
			conditions = append(conditions, dalclient.Condition{Field: "is_archived", Op: "eq", Value: *filter.IsArchived})
		}
		if filter.Search != "" {
			conditions = append(conditions, dalclient.Condition{Field: "name", Op: "like", Value: "%" + filter.Search + "%"})
		}
	}
	limit := 100
	if filter != nil && filter.Limit > 0 {
		limit = filter.Limit
	}
	qs := dalclient.QueryStruct{
		Operation: "select",
		Table:     "categories",
		Columns:   []interface{}{"id", "tenant_id", "name", "parent_id", "is_parent_only", "sort_order", "is_archived", "version", "created_at", "updated_at"},
		Where:     &dalclient.WhereClause{And: conditions},
		OrderBy:   []dalclient.OrderSpec{{Field: "sort_order"}},
		Limit:     limit,
	}
	return r.dal.Query(ctx, qs)
}

// ListAll retrieves all categories for tree building.
func (r *CategoryRepo) ListAll(ctx context.Context) ([]domain.CategoryNode, error) {
	qs := dalclient.QueryStruct{
		Operation: "select",
		Table:     "categories",
		Columns:   []interface{}{"id", "tenant_id", "name", "parent_id", "is_parent_only", "sort_order", "is_archived", "version", "created_at", "updated_at"},
		Where:     &dalclient.WhereClause{And: []dalclient.Condition{{Field: "deleted_at", Op: "is_null"}, {Field: "is_archived", Op: "eq", Value: false}}},
		OrderBy:   []dalclient.OrderSpec{{Field: "sort_order"}},
		Limit:     1000,
	}
	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return nil, fmt.Errorf("list all categories: %w", err)
	}
	nodes := make([]domain.CategoryNode, 0)
	if result.Total > 0 && len(result.Data) > 0 && len(result.Data[0]) > 0 {
		for i := range result.Data[0] {
			nodes = append(nodes, *mapResultToCategory(result, i))
		}
	}
	return nodes, nil
}

// HasChildren checks if a category has children.
func (r *CategoryRepo) HasChildren(ctx context.Context, id string) (bool, error) {
	qs := dalclient.QueryStruct{
		Operation: "select",
		Table:     "categories",
		Columns:   []interface{}{"id"},
		Where:     &dalclient.WhereClause{And: []dalclient.Condition{{Field: "parent_id", Op: "eq", Value: id}, {Field: "deleted_at", Op: "is_null"}}},
		Limit:     1,
	}
	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return false, fmt.Errorf("has children: %w", err)
	}
	return result.Total > 0, nil
}

// Reorder updates sort orders for categories.
func (r *CategoryRepo) Reorder(ctx context.Context, items []domain.ReorderItem) error {
	ops := make([]dalclient.QueryStruct, 0, len(items))
	now := time.Now().UTC()
	for _, item := range items {
		ops = append(ops, dalclient.QueryStruct{
			Operation: "update",
			Table:     "categories",
			Where:     &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: item.ID}}},
			Values:    map[string]interface{}{"sort_order": item.SortOrder, "updated_at": now},
		})
	}
	_, err := r.dal.Batch(ctx, ops)
	return err
}

// GetSetting retrieves a category setting by key.
func (r *CategoryRepo) GetSetting(ctx context.Context, key string) (*domain.CategorySetting, error) {
	qs := dalclient.QueryStruct{
		Operation: "select",
		Table:     "category_settings",
		Columns:   []interface{}{"id", "tenant_id", "key", "value", "updated_at", "updated_by"},
		Where:     &dalclient.WhereClause{And: []dalclient.Condition{{Field: "key", Op: "eq", Value: key}}},
		Limit:     1,
	}
	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return nil, fmt.Errorf("get setting: %w", err)
	}
	if result.Total == 0 {
		return nil, apperrors.NewNotFound("setting", key)
	}
	return &domain.CategorySetting{
		Key:   key,
		Value: getString(result, 3, 0),
	}, nil
}

// UpdateSetting updates a category setting.
func (r *CategoryRepo) UpdateSetting(ctx context.Context, key, value, updatedBy string) error {
	qs := dalclient.QueryStruct{
		Operation: "update",
		Table:     "category_settings",
		Where:     &dalclient.WhereClause{And: []dalclient.Condition{{Field: "key", Op: "eq", Value: key}}},
		Values:    map[string]interface{}{"value": value, "updated_by": updatedBy, "updated_at": time.Now().UTC()},
	}
	_, err := r.dal.Mutate(ctx, qs)
	return err
}

func getString(result *dalclient.Result, colIdx, rowIdx int) string {
	if colIdx < len(result.Data) && rowIdx < len(result.Data[colIdx]) {
		if v, ok := result.Data[colIdx][rowIdx].(string); ok {
			return v
		}
	}
	return ""
}

func mapResultToCategory(result *dalclient.Result, idx int) *domain.CategoryNode {
	return &domain.CategoryNode{
		ID:       getString(result, 0, idx),
		TenantID: getString(result, 1, idx),
		Name:     getString(result, 2, idx),
		ParentID: getString(result, 3, idx),
	}
}
