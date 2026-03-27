// Package application provides custom field use case orchestration.
// [traces-to: scaffold]
// [traces-to: US-INC-03.1.01]
// [traces-to: US-INC-03.1.02]
// [traces-to: US-INC-03.1.03]
// [traces-to: US-INC-03.1.04]
// [traces-to: US-INC-03.1.05]
// [traces-to: US-INC-03.1.06]
// [traces-to: US-INC-03.2.01]
// [traces-to: US-INC-03.2.02]
// [traces-to: US-INC-03.2.03]
// [traces-to: US-INC-03.2.04]
// [traces-to: US-INC-03.2.05]
// [traces-to: US-INC-03.2.06]
// [traces-to: US-INC-03.2.07]
// [traces-to: US-INC-03.3.01]
// [traces-to: US-INC-03.3.02]
// [traces-to: US-INC-03.3.03]
// [traces-to: US-INC-03.3.04]
// [traces-to: US-INC-03.3.05]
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

// createCustomFieldRequest is the JSON payload for creating a custom field.
type createCustomFieldRequest struct {
	FieldKey           string           `json:"field_key"`
	Label              string           `json:"label"`
	FieldType          string           `json:"field_type"`
	HintText           string           `json:"hint_text"`
	DefaultValue       *string          `json:"default_value,omitempty"`
	Placeholder        *string          `json:"placeholder,omitempty"`
	SortOrder          *int             `json:"sort_order,omitempty"`
	IsRequired         *bool            `json:"is_required,omitempty"`
	RequiredOnStatus   []string         `json:"required_on_status,omitempty"`
	RequiredOnPriority []string         `json:"required_on_priority,omitempty"`
	MinValue           *float64         `json:"min_value,omitempty"`
	MaxValue           *float64         `json:"max_value,omitempty"`
	MaxLength          *int             `json:"max_length,omitempty"`
	Visibility         *string          `json:"visibility,omitempty"`
	ValidationRules    json.RawMessage  `json:"validation_rules,omitempty"`
}

// updateCustomFieldRequest is the JSON payload for editing a custom field.
// [traces-to: US-INC-03.1.02]
type updateCustomFieldRequest struct {
	Label              *string          `json:"label,omitempty"`
	HintText           *string          `json:"hint_text,omitempty"`
	DefaultValue       *string          `json:"default_value,omitempty"`
	Placeholder        *string          `json:"placeholder,omitempty"`
	SortOrder          *int             `json:"sort_order,omitempty"`
	IsRequired         *bool            `json:"is_required,omitempty"`
	Visibility         *string          `json:"visibility,omitempty"`
	VisibleOnCreate    *bool            `json:"visible_on_create,omitempty"`
	VisibleOnDetail    *bool            `json:"visible_on_detail,omitempty"`
	VisibleOnList      *bool            `json:"visible_on_list,omitempty"`
	MandatoryOnCreate  *bool            `json:"mandatory_on_create,omitempty"`
	MandatoryBeforeClose *bool          `json:"mandatory_before_close,omitempty"`
	ValidationRules    json.RawMessage  `json:"validation_rules,omitempty"`
	Version            int              `json:"version"`
}

// createDropdownOptionRequest is the payload for creating a dropdown option.
type createDropdownOptionRequest struct {
	FieldID   string `json:"field_id"`
	Value     string `json:"value"`
	Label     string `json:"label"`
	SortOrder *int   `json:"sort_order,omitempty"`
	IsDefault *bool  `json:"is_default,omitempty"`
}

// updateDropdownOptionRequest is the payload for updating a dropdown option.
type updateDropdownOptionRequest struct {
	Value     *string `json:"value,omitempty"`
	Label     *string `json:"label,omitempty"`
	SortOrder *int    `json:"sort_order,omitempty"`
	IsDefault *bool   `json:"is_default,omitempty"`
	Version   int     `json:"version"`
}

// validateFieldValuesRequest is the payload for batch field validation.
// [traces-to: US-INC-03.3.02]
type validateFieldValuesRequest struct {
	FormContext string            `json:"form_context"`
	Values      map[string]string `json:"values"`
}

// CustomFieldAppService orchestrates custom field use cases.
type CustomFieldAppService struct {
	pool      *pgxpool.Pool
	fields    ports.CustomFieldStorer
	options   ports.DropdownOptionStorer
	publisher ports.EventPublisher
	domainSvc *domain.Service
}

// NewCustomFieldAppService creates a new CustomFieldAppService.
func NewCustomFieldAppService(
	pool *pgxpool.Pool,
	fields ports.CustomFieldStorer,
	options ports.DropdownOptionStorer,
	publisher ports.EventPublisher,
	domainSvc *domain.Service,
) *CustomFieldAppService {
	return &CustomFieldAppService{
		pool: pool, fields: fields, options: options, publisher: publisher, domainSvc: domainSvc,
	}
}

// CreateField creates a new custom field definition.
func (s *CustomFieldAppService) CreateField(ctx context.Context, schemaName, tenantID string, req json.RawMessage) (json.RawMessage, error) {
	var input createCustomFieldRequest
	if err := json.Unmarshal(req, &input); err != nil {
		return nil, fmt.Errorf("unmarshal create custom field request: %w", err)
	}

	if err := s.domainSvc.ValidateCustomFieldCreate(input.FieldKey, input.Label, input.FieldType); err != nil {
		return nil, err
	}

	if input.Visibility != nil {
		if err := s.domainSvc.ValidateVisibility(*input.Visibility); err != nil {
			return nil, err
		}
	}

	var createdField *domain.CustomField

	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		exists, err := s.fields.ExistsByFieldKey(ctx, tx, input.FieldKey)
		if err != nil {
			return fmt.Errorf("check field key uniqueness: %w", err)
		}
		if exists {
			return domain.ErrFieldKeyDuplicate
		}

		field := domain.NewCustomField(input.FieldKey, input.Label, input.FieldType, uuid.Nil)
		field.HintText = input.HintText
		field.DefaultValue = input.DefaultValue
		field.Placeholder = input.Placeholder
		field.RequiredOnStatus = input.RequiredOnStatus
		field.RequiredOnPriority = input.RequiredOnPriority
		field.MinValue = input.MinValue
		field.MaxValue = input.MaxValue
		field.MaxLength = input.MaxLength
		field.ValidationRules = input.ValidationRules

		if input.SortOrder != nil {
			field.SortOrder = *input.SortOrder
		}
		if input.IsRequired != nil {
			field.IsRequired = *input.IsRequired
		}
		if input.Visibility != nil {
			field.Visibility = *input.Visibility
		}

		if err := s.fields.Create(ctx, tx, field); err != nil {
			return fmt.Errorf("create custom field: %w", err)
		}

		createdField = field
		return nil
	})
	if err != nil {
		return nil, err
	}

	_ = s.publisher.PublishCustomFieldCreated(ctx, tenantID, createdField)

	result, err := json.Marshal(createdField)
	if err != nil {
		return nil, fmt.Errorf("marshal created custom field: %w", err)
	}
	return result, nil
}

// GetField retrieves a custom field by ID.
func (s *CustomFieldAppService) GetField(ctx context.Context, schemaName string, id uuid.UUID) (*domain.CustomField, error) {
	var field *domain.CustomField
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		field, err = s.fields.GetByID(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	return field, nil
}

// UpdateField modifies a custom field. field_key and field_type are immutable.
// [traces-to: US-INC-03.1.02]
// [traces-to: US-INC-03.2.01]
// [traces-to: US-INC-03.2.02]
// [traces-to: US-INC-03.2.03]
// [traces-to: US-INC-03.2.04]
// [traces-to: US-INC-03.2.05]
// [traces-to: US-INC-03.2.06]
func (s *CustomFieldAppService) UpdateField(ctx context.Context, schemaName, tenantID string, id uuid.UUID, req json.RawMessage) (json.RawMessage, error) {
	var input updateCustomFieldRequest
	if err := json.Unmarshal(req, &input); err != nil {
		return nil, fmt.Errorf("unmarshal update custom field request: %w", err)
	}

	if input.Label != nil {
		if *input.Label == "" {
			return nil, domain.ErrFieldLabelRequired
		}
	}
	if input.Visibility != nil {
		if err := s.domainSvc.ValidateVisibility(*input.Visibility); err != nil {
			return nil, err
		}
	}
	if len(input.ValidationRules) > 0 {
		if _, err := s.domainSvc.ValidateValidationRules(input.ValidationRules); err != nil {
			return nil, err
		}
	}

	var updated *domain.CustomField

	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		field, err := s.fields.GetByID(ctx, tx, id)
		if err != nil {
			return err
		}

		if input.Version != field.Version {
			return domain.ErrOptimisticLockConflict
		}

		// Apply updates (field_key and field_type are immutable).
		if input.Label != nil {
			field.Label = *input.Label
		}
		if input.HintText != nil {
			field.HintText = *input.HintText
		}
		if input.DefaultValue != nil {
			field.DefaultValue = input.DefaultValue
		}
		if input.Placeholder != nil {
			field.Placeholder = input.Placeholder
		}
		if input.SortOrder != nil {
			field.SortOrder = *input.SortOrder
		}
		if input.IsRequired != nil {
			field.IsRequired = *input.IsRequired
		}
		if input.Visibility != nil {
			field.Visibility = *input.Visibility
		}
		if input.VisibleOnCreate != nil {
			field.VisibleOnCreate = *input.VisibleOnCreate
		}
		if input.VisibleOnDetail != nil {
			field.VisibleOnDetail = *input.VisibleOnDetail
		}
		if input.VisibleOnList != nil {
			field.VisibleOnList = *input.VisibleOnList
		}
		if input.MandatoryOnCreate != nil {
			field.MandatoryOnCreate = *input.MandatoryOnCreate
		}
		if input.MandatoryBeforeClose != nil {
			field.MandatoryBeforeClose = *input.MandatoryBeforeClose
		}
		if len(input.ValidationRules) > 0 {
			field.ValidationRules = input.ValidationRules
		}

		field.UpdatedAt = time.Now().UTC()

		if err := s.fields.Update(ctx, tx, field); err != nil {
			return err
		}

		updated, err = s.fields.GetByID(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, err
	}

	_ = s.publisher.PublishCustomFieldUpdated(ctx, tenantID, updated)

	result, err := json.Marshal(updated)
	if err != nil {
		return nil, fmt.Errorf("marshal updated custom field: %w", err)
	}
	return result, nil
}

// DeleteField soft-deletes a custom field.
// [traces-to: US-INC-03.1.03]
func (s *CustomFieldAppService) DeleteField(ctx context.Context, schemaName string, id uuid.UUID, version int) error {
	return sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		return s.fields.SoftDelete(ctx, tx, id, version)
	})
}

// ReactivateField restores a soft-deleted custom field.
// [traces-to: US-INC-03.1.06]
func (s *CustomFieldAppService) ReactivateField(ctx context.Context, schemaName string, id uuid.UUID, version int) error {
	return sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		return s.fields.Restore(ctx, tx, id, version)
	})
}

// ListFields returns custom fields.
// [traces-to: US-INC-03.1.05]
func (s *CustomFieldAppService) ListFields(ctx context.Context, schemaName string, queryJSON []byte) ([]byte, error) {
	var data []byte
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		data, err = s.fields.List(ctx, tx, queryJSON)
		return err
	})
	return data, err
}

// ReorderFields reorders custom fields.
func (s *CustomFieldAppService) ReorderFields(ctx context.Context, schemaName string, fieldIDs []uuid.UUID) error {
	return sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		return s.fields.Reorder(ctx, tx, fieldIDs)
	})
}

// ClearFieldSettings resets a field's behavior settings to defaults.
// [traces-to: US-INC-03.2.07]
func (s *CustomFieldAppService) ClearFieldSettings(ctx context.Context, schemaName, tenantID string, id uuid.UUID, version int) (json.RawMessage, error) {
	var updated *domain.CustomField

	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		field, err := s.fields.GetByID(ctx, tx, id)
		if err != nil {
			return err
		}
		if version != field.Version {
			return domain.ErrOptimisticLockConflict
		}

		// Reset behavior settings to defaults.
		field.VisibleOnCreate = true
		field.VisibleOnDetail = true
		field.VisibleOnList = false
		field.MandatoryOnCreate = false
		field.MandatoryBeforeClose = false
		field.DefaultValue = nil
		field.Placeholder = nil
		field.ValidationRules = nil
		field.UpdatedAt = time.Now().UTC()

		if err := s.fields.Update(ctx, tx, field); err != nil {
			return err
		}

		updated, err = s.fields.GetByID(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, err
	}

	_ = s.publisher.PublishCustomFieldUpdated(ctx, tenantID, updated)

	result, err := json.Marshal(updated)
	if err != nil {
		return nil, fmt.Errorf("marshal cleared field: %w", err)
	}
	return result, nil
}

// GetFieldsForFormContext returns active fields configured for a specific form context.
// [traces-to: US-INC-03.3.01]
func (s *CustomFieldAppService) GetFieldsForFormContext(ctx context.Context, schemaName string, formContext string) (json.RawMessage, error) {
	if err := s.domainSvc.ValidateFormContext(formContext); err != nil {
		return nil, err
	}

	var configs []domain.FieldFormConfig

	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		fields, err := s.fields.ListActive(ctx, tx)
		if err != nil {
			return fmt.Errorf("list active fields: %w", err)
		}

		for _, f := range fields {
			var visible bool
			var mandatory bool

			switch formContext {
			case domain.FormContextCreate:
				visible = f.VisibleOnCreate
				mandatory = f.MandatoryOnCreate
			case domain.FormContextDetail:
				visible = f.VisibleOnDetail
				mandatory = f.MandatoryBeforeClose
			}

			if !visible {
				continue
			}

			configs = append(configs, domain.FieldFormConfig{
				ID:              f.ID,
				FieldKey:        f.FieldKey,
				Label:           f.Label,
				FieldType:       f.FieldType,
				HintText:        f.HintText,
				DefaultValue:    f.DefaultValue,
				Placeholder:     f.Placeholder,
				SortOrder:       f.SortOrder,
				IsMandatory:     mandatory,
				Visibility:      f.Visibility,
				ValidationRules: f.ValidationRules,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if configs == nil {
		configs = []domain.FieldFormConfig{}
	}

	result, err := json.Marshal(configs)
	if err != nil {
		return nil, fmt.Errorf("marshal form context fields: %w", err)
	}
	return result, nil
}

// ValidateFieldValues validates a set of field values against definitions.
// [traces-to: US-INC-03.3.02]
func (s *CustomFieldAppService) ValidateFieldValues(ctx context.Context, schemaName string, req json.RawMessage) (json.RawMessage, error) {
	var input validateFieldValuesRequest
	if err := json.Unmarshal(req, &input); err != nil {
		return nil, fmt.Errorf("unmarshal validate request: %w", err)
	}

	if err := s.domainSvc.ValidateFormContext(input.FormContext); err != nil {
		return nil, err
	}

	var results []domain.FieldValueValidation

	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		fields, err := s.fields.ListActive(ctx, tx)
		if err != nil {
			return fmt.Errorf("list active fields: %w", err)
		}

		for _, f := range fields {
			val, exists := input.Values[f.FieldKey]

			// Check mandatory fields.
			if input.FormContext == domain.FormContextCreate && f.MandatoryOnCreate && (!exists || val == "") {
				results = append(results, domain.FieldValueValidation{
					FieldKey: f.FieldKey,
					Valid:    false,
					Error:    "field is mandatory",
				})
				continue
			}

			if !exists {
				continue
			}

			validation := s.domainSvc.ValidateFieldValue(f, val)
			results = append(results, *validation)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if results == nil {
		results = []domain.FieldValueValidation{}
	}

	data, err := json.Marshal(results)
	if err != nil {
		return nil, fmt.Errorf("marshal validation results: %w", err)
	}
	return data, nil
}

// --- Dropdown Option methods ---

// CreateOption creates a new dropdown option.
func (s *CustomFieldAppService) CreateOption(ctx context.Context, schemaName string, req json.RawMessage) (json.RawMessage, error) {
	var input createDropdownOptionRequest
	if err := json.Unmarshal(req, &input); err != nil {
		return nil, fmt.Errorf("unmarshal create dropdown option request: %w", err)
	}

	fieldID, err := uuid.Parse(input.FieldID)
	if err != nil {
		return nil, fmt.Errorf("invalid field_id: %w", err)
	}

	var created *domain.DropdownOption

	err = sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		// Verify field exists and is of type dropdown.
		field, err := s.fields.GetByID(ctx, tx, fieldID)
		if err != nil {
			return err
		}
		if field.FieldType != domain.FieldTypeDropdown {
			return fmt.Errorf("field %s is not a dropdown type", fieldID)
		}

		opt := domain.NewDropdownOption(fieldID, input.Value, input.Label, uuid.Nil)
		if input.SortOrder != nil {
			opt.SortOrder = *input.SortOrder
		}
		if input.IsDefault != nil {
			opt.IsDefault = *input.IsDefault
		}

		if err := s.options.Create(ctx, tx, opt); err != nil {
			return fmt.Errorf("create dropdown option: %w", err)
		}

		created = opt
		return nil
	})
	if err != nil {
		return nil, err
	}

	result, err := json.Marshal(created)
	if err != nil {
		return nil, fmt.Errorf("marshal created dropdown option: %w", err)
	}
	return result, nil
}

// ListOptions lists dropdown options for a field.
func (s *CustomFieldAppService) ListOptions(ctx context.Context, schemaName string, fieldID uuid.UUID, queryJSON []byte) ([]byte, error) {
	var data []byte
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		data, err = s.options.ListByField(ctx, tx, fieldID, queryJSON)
		return err
	})
	return data, err
}

// UpdateOption modifies a dropdown option.
func (s *CustomFieldAppService) UpdateOption(ctx context.Context, schemaName string, id uuid.UUID, req json.RawMessage) (json.RawMessage, error) {
	var input updateDropdownOptionRequest
	if err := json.Unmarshal(req, &input); err != nil {
		return nil, fmt.Errorf("unmarshal update dropdown option: %w", err)
	}

	var updated *domain.DropdownOption

	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		// For dropdown options, we don't have a GetByID on the repo.
		// Build an update from the request.
		now := time.Now().UTC()
		opt := &domain.DropdownOption{
			ID:        id,
			UpdatedAt: now,
			UpdatedBy: uuid.Nil,
			Version:   input.Version,
		}
		if input.Value != nil {
			opt.Value = *input.Value
		}
		if input.Label != nil {
			opt.Label = *input.Label
		}
		if input.SortOrder != nil {
			opt.SortOrder = *input.SortOrder
		}
		if input.IsDefault != nil {
			opt.IsDefault = *input.IsDefault
		}

		if err := s.options.Update(ctx, tx, opt); err != nil {
			return err
		}

		updated = opt
		return nil
	})
	if err != nil {
		return nil, err
	}

	result, err := json.Marshal(updated)
	if err != nil {
		return nil, fmt.Errorf("marshal updated dropdown option: %w", err)
	}
	return result, nil
}

// DeleteOption soft-deletes a dropdown option.
func (s *CustomFieldAppService) DeleteOption(ctx context.Context, schemaName string, id uuid.UUID, version int) error {
	return sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		return s.options.SoftDelete(ctx, tx, id, version)
	})
}
