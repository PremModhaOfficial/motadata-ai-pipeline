// Package application implements custom field operations for incident-config.
// [traces-to: US-INC-03.1.01, US-INC-03.1.02, US-INC-03.1.03, US-INC-03.1.04, US-INC-03.1.05, US-INC-03.1.06, US-INC-03.2.01, US-INC-03.2.02, US-INC-03.2.03, US-INC-03.2.04, US-INC-03.2.05, US-INC-03.2.06, US-INC-03.2.07]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-config/internal/domain"
	"github.com/motadata/platform/services/incident-config/internal/ports"
)

// CustomFieldService orchestrates custom field operations.
type CustomFieldService struct {
	domainSvc *domain.CustomFieldService
	repo      ports.CustomFieldRepository
	publisher ports.ConfigPublisher
}

// NewCustomFieldService creates a new CustomFieldService.
func NewCustomFieldService(repo ports.CustomFieldRepository, publisher ports.ConfigPublisher) *CustomFieldService {
	return &CustomFieldService{
		domainSvc: &domain.CustomFieldService{},
		repo:      repo,
		publisher: publisher,
	}
}

// Create creates a new custom field definition.
// [traces-to: US-INC-03.1.01]
func (s *CustomFieldService) Create(ctx context.Context, def *domain.CustomFieldDefinition) (*domain.CustomFieldDefinition, error) {
	tenantID, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("create field: %w", err)
	}

	def.ID = uuid.New().String()
	def.TenantID = tenantID
	def.IsActive = true
	def.Version = 1
	def.CreatedAt = time.Now().UTC()
	def.UpdatedAt = def.CreatedAt

	if err := s.domainSvc.ValidateCreate(ctx, def); err != nil {
		return nil, apperrors.NewValidation("custom_field", err.Error())
	}

	if err := s.repo.Create(ctx, def); err != nil {
		return nil, fmt.Errorf("create field: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishFieldCreated(ctx, def)
	}

	return def, nil
}

// Update modifies an existing custom field definition.
// [traces-to: US-INC-03.1.02]
func (s *CustomFieldService) Update(ctx context.Context, id string, updates map[string]interface{}) (*domain.CustomFieldDefinition, error) {
	def, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("update field: %w", err)
	}

	if name, ok := updates["name"].(string); ok {
		def.Name = name
	}
	if hint, ok := updates["hint_text"].(string); ok {
		def.HintText = hint
	}
	if defVal, ok := updates["default_value"].(string); ok {
		def.DefaultValue = defVal
	}
	if vis, ok := updates["visibility"].(string); ok {
		def.Visibility = domain.FieldVisibility(vis)
	}
	if rule, ok := updates["mandatory_rule"].(string); ok {
		def.MandatoryRule = domain.MandatoryRule(rule)
	}

	def.UpdatedAt = time.Now().UTC()
	def.Version++

	if err := s.repo.Update(ctx, def); err != nil {
		return nil, fmt.Errorf("update field: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishFieldUpdated(ctx, def)
	}

	return def, nil
}

// Deactivate soft-deactivates a custom field.
// [traces-to: US-INC-03.1.03]
func (s *CustomFieldService) Deactivate(ctx context.Context, id string) error {
	def, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("deactivate field: %w", err)
	}

	def.IsActive = false
	def.UpdatedAt = time.Now().UTC()
	def.Version++

	if err := s.repo.Update(ctx, def); err != nil {
		return fmt.Errorf("deactivate field: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishFieldDeactivated(ctx, id, def.TenantID)
	}

	return nil
}

// List returns all custom field definitions.
// [traces-to: US-INC-03.1.05]
func (s *CustomFieldService) List(ctx context.Context) ([]domain.CustomFieldDefinition, error) {
	return s.repo.List(ctx)
}

// Reorder updates sort orders for custom fields.
// [traces-to: US-INC-03.1.06]
func (s *CustomFieldService) Reorder(ctx context.Context, items []domain.ReorderItem) error {
	return s.repo.Reorder(ctx, items)
}

// ManageDropdownOptions replaces dropdown options for a field.
// [traces-to: US-INC-03.1.04]
func (s *CustomFieldService) ManageDropdownOptions(ctx context.Context, fieldID string, opts []domain.DropdownOption) error {
	def, err := s.repo.GetByID(ctx, fieldID)
	if err != nil {
		return fmt.Errorf("manage dropdown: %w", err)
	}
	if def.FieldType != domain.FieldDropdown {
		return apperrors.NewValidation("field_type", "dropdown options are only for Dropdown fields")
	}
	return s.repo.ManageDropdownOptions(ctx, fieldID, opts)
}
