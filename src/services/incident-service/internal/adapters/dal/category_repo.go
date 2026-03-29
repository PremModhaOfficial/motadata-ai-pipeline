// Package dal provides DAL client adapter for category repository operations.
// [traces-to: US-INC-02.1.01, US-INC-02.1.02, US-INC-02.1.03, US-INC-02.1.04, US-INC-02.1.05, US-INC-02.1.06]
package dal

import (
	"context"
	"fmt"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/cache"
	"github.com/motadata/platform/pkg/dal"
)

const categoryTable = "categories"

// CategoryDALRepo implements ports.CategoryRepository using DAL NATS client.
type CategoryDALRepo struct {
	client *dal.Client
	l1     *cache.Cache
}

// NewCategoryDALRepo creates a new CategoryDALRepo.
func NewCategoryDALRepo(client *dal.Client, l1 *cache.Cache) *CategoryDALRepo {
	return &CategoryDALRepo{client: client, l1: l1}
}

// Create inserts a new category via DAL.
func (r *CategoryDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert(categoryTable, data).
		WithReturning("id", "name", "parent_id", "is_active", "created_at")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create category: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode create result: %w", err)
	}
	return encoded, nil
}

// GetByID retrieves a category by ID, checking L1 cache first.
func (r *CategoryDALRepo) GetByID(ctx context.Context, tenantID, categoryID string) ([]byte, error) {
	if cached, ok := r.l1.Get(tenantID, categoryTable, categoryID); ok {
		return cached, nil
	}

	qs := dal.NewSelect(categoryTable, "*").
		Where("id", "eq", categoryID).
		Where("is_deleted", "eq", false).
		WithLimit(1)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get category: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode get result: %w", err)
	}

	_ = r.l1.Set(tenantID, categoryTable, categoryID, encoded, cache.DefaultTTL)

	return encoded, nil
}

// Update modifies category fields with optional optimistic locking.
func (r *CategoryDALRepo) Update(ctx context.Context, tenantID, categoryID string, data map[string]interface{}, version int) ([]byte, error) {
	qs := dal.NewUpdate(categoryTable, data).
		Where("id", "eq", categoryID).
		Where("is_deleted", "eq", false).
		WithReturning("id", "name", "parent_id", "version", "updated_at")

	if version > 0 {
		qs = qs.Where("version", "eq", version)
		data["version"] = version + 1
		qs.Data = data
	}

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal update category: %w", err)
	}

	r.l1.Delete(tenantID, categoryTable, categoryID)

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode update result: %w", err)
	}
	return encoded, nil
}

// Delete soft-deletes a category.
func (r *CategoryDALRepo) Delete(ctx context.Context, tenantID, categoryID string) ([]byte, error) {
	qs := dal.NewSoftDelete(categoryTable).
		Where("id", "eq", categoryID).
		WithReturning("id")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal delete category: %w", err)
	}

	r.l1.Delete(tenantID, categoryTable, categoryID)

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode delete result: %w", err)
	}
	return encoded, nil
}

// List returns paginated categories.
func (r *CategoryDALRepo) List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	qs := dal.NewSelect(categoryTable, "*").
		Where("is_deleted", "eq", false).
		OrderByAsc("sort_order").
		OrderByAsc("name").
		Page(page, pageSize)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list categories: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode list result: %w", err)
	}
	return encoded, nil
}

// Tree returns all active categories for building a tree structure.
func (r *CategoryDALRepo) Tree(ctx context.Context, tenantID string) ([]byte, error) {
	qs := dal.NewSelect(categoryTable, "id", "name", "description", "parent_id", "is_active", "is_default", "sort_order").
		Where("is_deleted", "eq", false).
		Where("is_active", "eq", true).
		OrderByAsc("sort_order").
		OrderByAsc("name").
		WithLimit(1000)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal tree categories: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode tree result: %w", err)
	}
	return encoded, nil
}

// CountChildren counts active child categories of a given parent.
func (r *CategoryDALRepo) CountChildren(ctx context.Context, tenantID, categoryID string) (int, error) {
	qs := dal.NewCount(categoryTable).
		Where("parent_id", "eq", categoryID).
		Where("is_deleted", "eq", false)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return 0, fmt.Errorf("dal count children: %w", err)
	}

	return result.Total, nil
}

// GetDefault retrieves the default category for a tenant.
func (r *CategoryDALRepo) GetDefault(ctx context.Context, tenantID string) ([]byte, error) {
	qs := dal.NewSelect(categoryTable, "*").
		Where("is_default", "eq", true).
		Where("is_deleted", "eq", false).
		WithLimit(1)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get default category: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode default result: %w", err)
	}
	return encoded, nil
}
