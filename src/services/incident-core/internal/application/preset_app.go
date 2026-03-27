// Package application provides filter preset use case orchestration for incident-core-service.
// [traces-to: US-INC-01.3.08]
package application

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	sdkdb "github.com/motadata/platform/pkg/sdk/database"
	"github.com/motadata/platform/services/incident-core/internal/domain"
	"github.com/motadata/platform/services/incident-core/internal/ports"
)

// CreatePresetRequest is the inbound DTO for creating a filter preset.
// [traces-to: US-INC-01.3.08]
type CreatePresetRequest struct {
	Name         string          `json:"name"`
	FilterConfig json.RawMessage `json:"filter_config"`
	OwnerID      uuid.UUID       `json:"owner_id"`
}

// FilterPresetAppService orchestrates saved filter preset use cases.
type FilterPresetAppService struct {
	pool    *pgxpool.Pool
	presets ports.FilterPresetStorer
}

// NewFilterPresetAppService creates a new FilterPresetAppService.
func NewFilterPresetAppService(pool *pgxpool.Pool, presets ports.FilterPresetStorer) *FilterPresetAppService {
	return &FilterPresetAppService{pool: pool, presets: presets}
}

// CreatePreset creates a new filter preset.
// [traces-to: US-INC-01.3.08]
func (s *FilterPresetAppService) CreatePreset(ctx context.Context, schemaName string, req json.RawMessage) (json.RawMessage, error) {
	var createReq CreatePresetRequest
	if err := json.Unmarshal(req, &createReq); err != nil {
		return nil, fmt.Errorf("unmarshal create preset request: %w", err)
	}

	if createReq.Name == "" {
		return nil, fmt.Errorf("preset name is required")
	}

	preset := domain.NewSavedFilterPreset(createReq.OwnerID, createReq.Name, createReq.FilterConfig)

	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.presets.Create(ctx, tx, preset); err != nil {
			return fmt.Errorf("create preset: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	result, err := json.Marshal(preset)
	if err != nil {
		return nil, fmt.Errorf("marshal preset response: %w", err)
	}
	return result, nil
}

// ListByOwner returns presets for a given owner.
// [traces-to: US-INC-01.3.08]
func (s *FilterPresetAppService) ListByOwner(ctx context.Context, schemaName string, ownerID uuid.UUID, queryJSON []byte) ([]byte, error) {
	var result []byte
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		result, err = s.presets.ListByOwner(ctx, tx, ownerID, queryJSON)
		if err != nil {
			return fmt.Errorf("list presets: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeletePreset soft-deletes a filter preset.
// [traces-to: US-INC-01.3.08]
func (s *FilterPresetAppService) DeletePreset(ctx context.Context, schemaName string, id uuid.UUID, version int) error {
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.presets.SoftDelete(ctx, tx, id, version); err != nil {
			return fmt.Errorf("delete preset: %w", err)
		}
		return nil
	})
	return err
}
