// Package domain provides domain-level validation for incident-config-service.
// [traces-to: scaffold]
// [traces-to: US-INC-02.1.01]
// [traces-to: US-INC-02.1.03]
// [traces-to: US-INC-02.2.04]
// [traces-to: US-INC-03.1.01]
// [traces-to: US-INC-03.1.04]
// [traces-to: US-INC-03.2.06]
// [traces-to: US-INC-03.3.01]
// [traces-to: US-INC-03.3.02]
package domain

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// MaxCategoryDepth is the maximum allowed depth for category trees.
const MaxCategoryDepth = 10

// Service provides domain-level business rule validation.
type Service struct{}

// NewService creates a new domain Service.
func NewService() *Service {
	return &Service{}
}

// ValidateFieldType checks whether a field type is valid.
func (s *Service) ValidateFieldType(fieldType string) error {
	switch fieldType {
	case FieldTypeText, FieldTypeNumber, FieldTypeDropdown, FieldTypeDate, FieldTypeCheckbox, FieldTypeTextarea:
		return nil
	default:
		return ErrInvalidFieldType
	}
}

// ValidateVisibility checks whether a visibility value is valid.
func (s *Service) ValidateVisibility(visibility string) error {
	switch visibility {
	case VisibilityAgent, VisibilityEndUser, VisibilityBoth:
		return nil
	default:
		return ErrInvalidVisibility
	}
}

// ValidateCategoryName checks that a category name is non-empty after trimming.
func (s *Service) ValidateCategoryName(name string) error {
	if strings.TrimSpace(name) == "" {
		return ErrCategoryNameRequired
	}
	return nil
}

// ValidateCategoryDepth checks that depth does not exceed the maximum.
func (s *Service) ValidateCategoryDepth(depth int) error {
	if depth > MaxCategoryDepth {
		return ErrCategoryMaxDepth
	}
	return nil
}

// ValidateCategoryRequirement checks that a category requirement value is valid.
func (s *Service) ValidateCategoryRequirement(req string) error {
	switch req {
	case CategoryReqOptional, CategoryReqRequiredOnCreate, CategoryReqRequiredBeforeClose:
		return nil
	default:
		return ErrInvalidCategoryReq
	}
}

// ValidateCustomFieldCreate validates fields needed to create a custom field.
func (s *Service) ValidateCustomFieldCreate(fieldKey, label, fieldType string) error {
	if strings.TrimSpace(fieldKey) == "" {
		return ErrFieldKeyRequired
	}
	if strings.TrimSpace(label) == "" {
		return ErrFieldLabelRequired
	}
	return s.ValidateFieldType(fieldType)
}

// ValidateFormContext checks that the form context is either "create" or "detail".
func (s *Service) ValidateFormContext(ctx string) error {
	switch ctx {
	case FormContextCreate, FormContextDetail:
		return nil
	default:
		return ErrInvalidFormContext
	}
}

// ValidateValidationRules parses and validates the validation rules JSON.
func (s *Service) ValidateValidationRules(rulesJSON json.RawMessage) (*ValidationRulesData, error) {
	if len(rulesJSON) == 0 || string(rulesJSON) == "null" {
		return &ValidationRulesData{}, nil
	}

	var rules ValidationRulesData
	if err := json.Unmarshal(rulesJSON, &rules); err != nil {
		return nil, fmt.Errorf("invalid validation rules JSON: %w", err)
	}

	if rules.MinLength != nil && *rules.MinLength < 0 {
		return nil, fmt.Errorf("min_length cannot be negative")
	}
	if rules.MaxLength != nil && *rules.MaxLength < 0 {
		return nil, fmt.Errorf("max_length cannot be negative")
	}
	if rules.MinLength != nil && rules.MaxLength != nil && *rules.MinLength > *rules.MaxLength {
		return nil, fmt.Errorf("min_length cannot exceed max_length")
	}

	if rules.RegexPattern != nil {
		if _, err := regexp.Compile(*rules.RegexPattern); err != nil {
			return nil, ErrInvalidRegex
		}
	}

	return &rules, nil
}

// ValidateFieldValue validates a single field value against the field definition.
func (s *Service) ValidateFieldValue(field *CustomField, value string) *FieldValueValidation {
	result := &FieldValueValidation{FieldKey: field.FieldKey, Valid: true}

	// Check mandatory.
	if field.MandatoryOnCreate && strings.TrimSpace(value) == "" {
		result.Valid = false
		result.Error = "field is mandatory"
		return result
	}

	// If empty and not mandatory, skip further validation.
	if strings.TrimSpace(value) == "" {
		return result
	}

	// Type-specific validation.
	switch field.FieldType {
	case FieldTypeNumber:
		if _, err := strconv.ParseFloat(value, 64); err != nil {
			result.Valid = false
			result.Error = "value must be a number"
			return result
		}
	}

	// Apply validation rules.
	if len(field.ValidationRules) > 0 && string(field.ValidationRules) != "null" {
		var rules ValidationRulesData
		if err := json.Unmarshal(field.ValidationRules, &rules); err == nil {
			if rules.MinLength != nil && len(value) < *rules.MinLength {
				result.Valid = false
				result.Error = fmt.Sprintf("value must be at least %d characters", *rules.MinLength)
				return result
			}
			if rules.MaxLength != nil && len(value) > *rules.MaxLength {
				result.Valid = false
				result.Error = fmt.Sprintf("value must be at most %d characters", *rules.MaxLength)
				return result
			}
			if rules.RegexPattern != nil {
				re, err := regexp.Compile(*rules.RegexPattern)
				if err == nil && !re.MatchString(value) {
					result.Valid = false
					result.Error = fmt.Sprintf("value does not match pattern %s", *rules.RegexPattern)
					return result
				}
			}
		}
	}

	return result
}

// BuildCategoryTree reconstructs a tree from a flat list of categories using materialized paths.
func BuildCategoryTree(cats []*Category) []*CategoryTreeNode {
	nodeMap := make(map[uuid.UUID]*CategoryTreeNode, len(cats))
	var roots []*CategoryTreeNode

	// Create all nodes first.
	for _, c := range cats {
		node := &CategoryTreeNode{
			ID:           c.ID,
			Name:         c.Name,
			Description:  c.Description,
			ParentID:     c.ParentID,
			Path:         c.Path,
			Depth:        c.Depth,
			IsSelectable: c.IsSelectable,
			IsArchived:   c.IsArchived,
			SortOrder:    c.SortOrder,
			Children:     make([]*CategoryTreeNode, 0),
		}
		nodeMap[c.ID] = node
	}

	// Build parent-child relationships.
	for _, c := range cats {
		node := nodeMap[c.ID]
		if c.ParentID == nil {
			roots = append(roots, node)
		} else {
			if parent, ok := nodeMap[*c.ParentID]; ok {
				parent.Children = append(parent.Children, node)
			} else {
				// Orphan — treat as root.
				roots = append(roots, node)
			}
		}
	}

	if roots == nil {
		roots = make([]*CategoryTreeNode, 0)
	}
	return roots
}
