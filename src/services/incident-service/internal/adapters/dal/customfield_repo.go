// Package dal provides DAL client adapter for custom field repository operations.
// [traces-to: US-INC-02.2.01, US-INC-02.2.02, US-INC-02.2.03, US-INC-02.2.04, US-INC-02.2.05]
package dal

import (
	"context"
	"fmt"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
)

const customFieldTable = "custom_field_definitions"

// CustomFieldDALRepo implements ports.CustomFieldRepository using DAL NATS client.
type CustomFieldDALRepo struct {
	client *dal.Client
}

// NewCustomFieldDALRepo creates a new CustomFieldDALRepo.
func NewCustomFieldDALRepo(client *dal.Client) *CustomFieldDALRepo {
	return &CustomFieldDALRepo{client: client}
}

// Create inserts a new custom field definition via DAL.
func (r *CustomFieldDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert(customFieldTable, data).
		WithReturning("id", "name", "field_type", "is_required", "is_active", "sort_order", "created_at")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create custom field: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode create result: %w", err)
	}
	return encoded, nil
}

// GetByID retrieves a custom field definition.
func (r *CustomFieldDALRepo) GetByID(ctx context.Context, tenantID, fieldID string) ([]byte, error) {
	qs := dal.NewSelect(customFieldTable, "*").
		Where("id", "eq", fieldID).
		Where("is_deleted", "eq", false).
		WithLimit(1)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get custom field: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode get result: %w", err)
	}
	return encoded, nil
}

// Update modifies a custom field definition with optional optimistic locking.
func (r *CustomFieldDALRepo) Update(ctx context.Context, tenantID, fieldID string, data map[string]interface{}, version int) ([]byte, error) {
	qs := dal.NewUpdate(customFieldTable, data).
		Where("id", "eq", fieldID).
		Where("is_deleted", "eq", false).
		WithReturning("id", "name", "field_type", "version", "updated_at")

	if version > 0 {
		qs = qs.Where("version", "eq", version)
		data["version"] = version + 1
		qs.Data = data
	}

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal update custom field: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode update result: %w", err)
	}
	return encoded, nil
}

// Delete soft-deletes a custom field definition.
func (r *CustomFieldDALRepo) Delete(ctx context.Context, tenantID, fieldID string) ([]byte, error) {
	qs := dal.NewSoftDelete(customFieldTable).
		Where("id", "eq", fieldID).
		WithReturning("id")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal delete custom field: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode delete result: %w", err)
	}
	return encoded, nil
}

// List returns paginated custom field definitions ordered by sort_order.
func (r *CustomFieldDALRepo) List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	qs := dal.NewSelect(customFieldTable, "*").
		Where("is_deleted", "eq", false).
		OrderByAsc("sort_order").
		OrderByAsc("name").
		Page(page, pageSize)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list custom fields: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode list result: %w", err)
	}
	return encoded, nil
}
