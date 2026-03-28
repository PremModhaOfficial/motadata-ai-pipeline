// Package dal implements custom field repository using the DAL NATS client.
// [traces-to: US-INC-03.1.01]
package dal

import (
	"context"
	"fmt"
	"time"

	dalclient "github.com/motadata/platform/pkg/dal"
	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/services/incident-config/internal/domain"
)

// CustomFieldRepo implements ports.CustomFieldRepository using DAL.
type CustomFieldRepo struct {
	dal *dalclient.Client
}

// NewCustomFieldRepo creates a new CustomFieldRepo.
func NewCustomFieldRepo(dal *dalclient.Client) *CustomFieldRepo {
	return &CustomFieldRepo{dal: dal}
}

// Create inserts a new custom field via DAL.
func (r *CustomFieldRepo) Create(ctx context.Context, def *domain.CustomFieldDefinition) error {
	qs := dalclient.QueryStruct{
		Operation: "insert",
		Table:     "custom_fields",
		Values: map[string]interface{}{
			"id": def.ID, "tenant_id": def.TenantID, "name": def.Name,
			"field_type": string(def.FieldType), "hint_text": def.HintText,
			"default_value": def.DefaultValue, "visibility": string(def.Visibility),
			"mandatory_rule": string(def.MandatoryRule), "sort_order": def.SortOrder,
			"is_active": def.IsActive, "version": def.Version,
			"created_at": def.CreatedAt, "updated_at": def.UpdatedAt,
		},
	}
	_, err := r.dal.Mutate(ctx, qs)
	if err != nil {
		return fmt.Errorf("insert custom field: %w", err)
	}
	return nil
}

// GetByID retrieves a custom field by ID via DAL.
func (r *CustomFieldRepo) GetByID(ctx context.Context, id string) (*domain.CustomFieldDefinition, error) {
	qs := dalclient.QueryStruct{
		Operation: "select",
		Table:     "custom_fields",
		Columns:   []interface{}{"id", "tenant_id", "name", "field_type", "hint_text", "default_value", "visibility", "mandatory_rule", "sort_order", "is_active", "version", "created_at", "updated_at"},
		Where:     &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}, {Field: "deleted_at", Op: "is_null"}}},
		Limit:     1,
	}
	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return nil, fmt.Errorf("get custom field: %w", err)
	}
	if result.Total == 0 {
		return nil, apperrors.NewNotFound("custom_field", id)
	}
	return &domain.CustomFieldDefinition{
		ID:        getString(result, 0, 0),
		TenantID:  getString(result, 1, 0),
		Name:      getString(result, 2, 0),
		FieldType: domain.FieldType(getString(result, 3, 0)),
	}, nil
}

// Update modifies a custom field via DAL.
func (r *CustomFieldRepo) Update(ctx context.Context, def *domain.CustomFieldDefinition) error {
	qs := dalclient.QueryStruct{
		Operation: "update",
		Table:     "custom_fields",
		Where:     &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: def.ID}}},
		Values: map[string]interface{}{
			"name": def.Name, "hint_text": def.HintText, "default_value": def.DefaultValue,
			"visibility": string(def.Visibility), "mandatory_rule": string(def.MandatoryRule),
			"sort_order": def.SortOrder, "is_active": def.IsActive,
			"version": def.Version, "updated_at": def.UpdatedAt,
		},
	}
	_, err := r.dal.Mutate(ctx, qs)
	if err != nil {
		return fmt.Errorf("update custom field: %w", err)
	}
	return nil
}

// List returns all active custom fields.
func (r *CustomFieldRepo) List(ctx context.Context) ([]domain.CustomFieldDefinition, error) {
	qs := dalclient.QueryStruct{
		Operation: "select",
		Table:     "custom_fields",
		Columns:   []interface{}{"id", "tenant_id", "name", "field_type", "is_active", "sort_order"},
		Where:     &dalclient.WhereClause{And: []dalclient.Condition{{Field: "deleted_at", Op: "is_null"}}},
		OrderBy:   []dalclient.OrderSpec{{Field: "sort_order"}},
		Limit:     500,
	}
	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return nil, fmt.Errorf("list custom fields: %w", err)
	}
	defs := make([]domain.CustomFieldDefinition, 0)
	if result.Total > 0 && len(result.Data) > 0 && len(result.Data[0]) > 0 {
		for i := range result.Data[0] {
			defs = append(defs, domain.CustomFieldDefinition{
				ID:        getString(result, 0, i),
				TenantID:  getString(result, 1, i),
				Name:      getString(result, 2, i),
				FieldType: domain.FieldType(getString(result, 3, i)),
			})
		}
	}
	return defs, nil
}

// Reorder updates sort orders.
func (r *CustomFieldRepo) Reorder(ctx context.Context, items []domain.ReorderItem) error {
	ops := make([]dalclient.QueryStruct, 0, len(items))
	now := time.Now().UTC()
	for _, item := range items {
		ops = append(ops, dalclient.QueryStruct{
			Operation: "update",
			Table:     "custom_fields",
			Where:     &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: item.ID}}},
			Values:    map[string]interface{}{"sort_order": item.SortOrder, "updated_at": now},
		})
	}
	_, err := r.dal.Batch(ctx, ops)
	return err
}

// ManageDropdownOptions replaces options for a dropdown field.
func (r *CustomFieldRepo) ManageDropdownOptions(ctx context.Context, fieldID string, opts []domain.DropdownOption) error {
	ops := make([]dalclient.QueryStruct, 0, len(opts)+1)
	// Delete existing options
	ops = append(ops, dalclient.QueryStruct{
		Operation: "delete",
		Table:     "dropdown_options",
		Where:     &dalclient.WhereClause{And: []dalclient.Condition{{Field: "field_id", Op: "eq", Value: fieldID}}},
	})
	// Insert new options
	for _, opt := range opts {
		ops = append(ops, dalclient.QueryStruct{
			Operation: "insert",
			Table:     "dropdown_options",
			Values: map[string]interface{}{
				"id": opt.ID, "field_id": fieldID, "label": opt.Label,
				"value": opt.Value, "sort_order": opt.SortOrder, "is_active": opt.IsActive,
			},
		})
	}
	_, err := r.dal.Batch(ctx, ops)
	return err
}
