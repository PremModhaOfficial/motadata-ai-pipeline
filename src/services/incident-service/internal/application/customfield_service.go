// Package application provides custom field management for the incident service.
// [traces-to: US-INC-02.2.01, US-INC-02.2.02, US-INC-02.2.03, US-INC-02.2.04, US-INC-02.2.05]
package application

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/motadata/platform/pkg/errors"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/incident-service/internal/domain"
	"github.com/motadata/platform/services/incident-service/internal/ports"
)

// CustomFieldService handles custom field definition operations.
type CustomFieldService struct {
	fieldRepo ports.CustomFieldRepository
	pub       ports.EventPublisher
}

// NewCustomFieldService creates a new CustomFieldService.
func NewCustomFieldService(fieldRepo ports.CustomFieldRepository, pub ports.EventPublisher) *CustomFieldService {
	return &CustomFieldService{fieldRepo: fieldRepo, pub: pub}
}

// Create creates a new custom field definition with validation.
func (s *CustomFieldService) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	name, _ := data["name"].(string)
	if name == "" {
		return nil, errors.ErrValidation.WithMessage("field name is required")
	}

	fieldType, _ := data["field_type"].(string)
	if !domain.ValidFieldTypes[fieldType] {
		return nil, domain.ErrInvalidFieldType.WithMessage(fmt.Sprintf("invalid field type: %s", fieldType))
	}

	// Validate dropdown must have options
	if fieldType == domain.FieldTypeDropdown {
		opts, _ := data["options"].([]interface{})
		if len(opts) == 0 {
			optStrs, _ := data["options"].([]string)
			if len(optStrs) == 0 {
				return nil, errors.ErrValidation.WithMessage("dropdown field requires options")
			}
		}
	}

	id := uuid.New().String()
	now := time.Now().UTC()

	data["id"] = id
	data["is_active"] = true
	data["version"] = 1
	data["is_deleted"] = false
	data["created_at"] = now
	data["updated_at"] = now

	result, err := s.fieldRepo.Create(ctx, tenantID, data)
	if err != nil {
		return nil, fmt.Errorf("create custom field: %w", err)
	}

	// Publish customfield.created event
	actorID := extractActorID(ctx)
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.customfield.created",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.CustomFieldCreatedEvent{
			FieldID:   id,
			TenantID:  tenantID,
			Name:      name,
			FieldType: fieldType,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "customfield", "created")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return result, nil
}

// Get retrieves a custom field by ID.
func (s *CustomFieldService) Get(ctx context.Context, tenantID, fieldID string) ([]byte, error) {
	if fieldID == "" {
		return nil, errors.ErrValidation.WithMessage("field_id is required")
	}
	return s.fieldRepo.GetByID(ctx, tenantID, fieldID)
}

// Update modifies custom field definition.
func (s *CustomFieldService) Update(ctx context.Context, tenantID, fieldID string, data map[string]interface{}) ([]byte, error) {
	if fieldID == "" {
		return nil, errors.ErrValidation.WithMessage("field_id is required")
	}

	// Validate field type if being changed
	if ft, ok := data["field_type"]; ok {
		fts, _ := ft.(string)
		if !domain.ValidFieldTypes[fts] {
			return nil, domain.ErrInvalidFieldType.WithMessage(fmt.Sprintf("invalid field type: %s", fts))
		}
	}

	now := time.Now().UTC()
	data["updated_at"] = now

	version := 0
	if v, ok := data["version"]; ok {
		switch vt := v.(type) {
		case int:
			version = vt
		case float64:
			version = int(vt)
		}
		delete(data, "version")
	}

	result, err := s.fieldRepo.Update(ctx, tenantID, fieldID, data, version)
	if err != nil {
		return nil, fmt.Errorf("update custom field: %w", err)
	}

	// Publish customfield.updated event
	actorID := extractActorID(ctx)
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.customfield.updated",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.CustomFieldUpdatedEvent{
			FieldID:  fieldID,
			TenantID: tenantID,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "customfield", "updated")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return result, nil
}

// Delete soft-deletes a custom field (preserves existing data).
func (s *CustomFieldService) Delete(ctx context.Context, tenantID, fieldID string) error {
	if fieldID == "" {
		return errors.ErrValidation.WithMessage("field_id is required")
	}

	_, err := s.fieldRepo.Delete(ctx, tenantID, fieldID)
	if err != nil {
		return fmt.Errorf("delete custom field: %w", err)
	}

	// Publish customfield.deleted event
	actorID := extractActorID(ctx)
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.customfield.deleted",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.CustomFieldDeletedEvent{
			FieldID:  fieldID,
			TenantID: tenantID,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "customfield", "deleted")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return nil
}

// List returns paginated custom fields ordered by sort_order.
func (s *CustomFieldService) List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	return s.fieldRepo.List(ctx, tenantID, page, pageSize)
}

// ValidateFieldValue validates a custom field value against field definition rules.
func (s *CustomFieldService) ValidateFieldValue(fieldDef *domain.CustomFieldDefinition, value string) error {
	if fieldDef.IsRequired && value == "" {
		return domain.ErrFieldValidationFailed.WithMessage(
			fmt.Sprintf("field %s is required", fieldDef.Name))
	}

	if value == "" {
		return nil
	}

	switch fieldDef.FieldType {
	case domain.FieldTypeNumber:
		num, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return domain.ErrFieldValidationFailed.WithMessage(
				fmt.Sprintf("field %s must be a number", fieldDef.Name))
		}
		if fieldDef.MinValue != nil && num < *fieldDef.MinValue {
			return domain.ErrFieldValidationFailed.WithMessage(
				fmt.Sprintf("field %s must be >= %v", fieldDef.Name, *fieldDef.MinValue))
		}
		if fieldDef.MaxValue != nil && num > *fieldDef.MaxValue {
			return domain.ErrFieldValidationFailed.WithMessage(
				fmt.Sprintf("field %s must be <= %v", fieldDef.Name, *fieldDef.MaxValue))
		}

	case domain.FieldTypeDropdown:
		found := false
		for _, opt := range fieldDef.Options {
			if opt == value {
				found = true
				break
			}
		}
		if !found {
			return domain.ErrFieldValidationFailed.WithMessage(
				fmt.Sprintf("field %s value must be one of the defined options", fieldDef.Name))
		}

	case domain.FieldTypeCheckbox:
		if value != "true" && value != "false" {
			return domain.ErrFieldValidationFailed.WithMessage(
				fmt.Sprintf("field %s must be true or false", fieldDef.Name))
		}

	case domain.FieldTypeText:
		if fieldDef.Regex != "" {
			re, err := regexp.Compile(fieldDef.Regex)
			if err == nil && !re.MatchString(value) {
				return domain.ErrFieldValidationFailed.WithMessage(
					fmt.Sprintf("field %s does not match pattern %s", fieldDef.Name, fieldDef.Regex))
			}
		}
	}

	return nil
}
