// Package application provides category setting use case orchestration.
// [traces-to: scaffold]
// [traces-to: US-INC-02.2.04]
package application

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	sdkdb "github.com/motadata/platform/pkg/sdk/database"
	"github.com/motadata/platform/services/incident-config/internal/domain"
	"github.com/motadata/platform/services/incident-config/internal/ports"
)

// updateCategorySettingRequest is the JSON payload for updating category setting.
type updateCategorySettingRequest struct {
	CategoryRequired *string `json:"category_required,omitempty"`
	RequireLeafOnly  *bool   `json:"require_leaf_only,omitempty"`
}

// CategorySettingAppService orchestrates category setting use cases.
type CategorySettingAppService struct {
	pool      *pgxpool.Pool
	settings  ports.CategorySettingStorer
	domainSvc *domain.Service
}

// NewCategorySettingAppService creates a new CategorySettingAppService.
func NewCategorySettingAppService(pool *pgxpool.Pool, settings ports.CategorySettingStorer) *CategorySettingAppService {
	return &CategorySettingAppService{
		pool:      pool,
		settings:  settings,
		domainSvc: domain.NewService(),
	}
}

// Get retrieves the current category setting.
func (s *CategorySettingAppService) Get(ctx context.Context, schemaName string) (*domain.CategorySetting, error) {
	var setting *domain.CategorySetting
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		setting, err = s.settings.Get(ctx, tx)
		if err == domain.ErrSettingNotFound {
			// Return default if none exists.
			setting = domain.NewCategorySetting(uuid.Nil)
			return nil
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return setting, nil
}

// Update modifies the category setting (upsert pattern).
func (s *CategorySettingAppService) Update(ctx context.Context, schemaName string, req json.RawMessage) (json.RawMessage, error) {
	var input updateCategorySettingRequest
	if err := json.Unmarshal(req, &input); err != nil {
		return nil, fmt.Errorf("unmarshal update category setting request: %w", err)
	}

	// Validate category_required if provided.
	if input.CategoryRequired != nil {
		if err := s.domainSvc.ValidateCategoryRequirement(*input.CategoryRequired); err != nil {
			return nil, err
		}
	}

	var result *domain.CategorySetting

	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		// Build the setting to upsert.
		setting := domain.NewCategorySetting(uuid.Nil)

		if input.CategoryRequired != nil {
			setting.CategoryRequired = *input.CategoryRequired
		}
		if input.RequireLeafOnly != nil {
			setting.RequireLeafOnly = *input.RequireLeafOnly
		}

		if err := s.settings.Upsert(ctx, tx, setting); err != nil {
			return fmt.Errorf("upsert category setting: %w", err)
		}

		// Read back the stored setting to return current state.
		stored, err := s.settings.Get(ctx, tx)
		if err != nil {
			return fmt.Errorf("get category setting after upsert: %w", err)
		}
		result = stored
		return nil
	})
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("marshal category setting: %w", err)
	}
	return data, nil
}
