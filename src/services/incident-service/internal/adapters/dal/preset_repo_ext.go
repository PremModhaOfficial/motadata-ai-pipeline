// Package dal provides DAL adapter extensions for filter preset operations.
// [traces-to: US-INC-01.3.06]
package dal

import (
	"context"
	"fmt"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
)

// GetByID retrieves a filter preset by ID.
func (r *FilterPresetDALRepo) GetByID(ctx context.Context, tenantID, presetID string) ([]byte, error) {
	qs := dal.NewSelect("filter_presets", "*").
		Where("id", "eq", presetID).
		Where("is_deleted", "eq", false).
		WithLimit(1)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get preset: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode get preset result: %w", err)
	}
	return encoded, nil
}

// Update modifies a filter preset.
func (r *FilterPresetDALRepo) Update(ctx context.Context, tenantID, presetID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewUpdate("filter_presets", data).
		Where("id", "eq", presetID).
		Where("is_deleted", "eq", false).
		WithReturning("id", "name", "filters", "updated_at")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal update preset: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode update preset result: %w", err)
	}
	return encoded, nil
}
