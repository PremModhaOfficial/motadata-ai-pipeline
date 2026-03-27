// Package domain contains the core business entities for the incident-config-service.
// [traces-to: scaffold]
// [traces-to: US-INC-02.1.01]
// [traces-to: US-INC-02.1.02]
// [traces-to: US-INC-02.1.03]
// [traces-to: US-INC-02.1.04]
// [traces-to: US-INC-02.1.05]
// [traces-to: US-INC-02.1.06]
// [traces-to: US-INC-02.2.01]
// [traces-to: US-INC-02.2.02]
// [traces-to: US-INC-02.2.03]
// [traces-to: US-INC-02.2.04]
// [traces-to: US-INC-02.2.05]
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
package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// FieldType constants for custom field definitions.
const (
	FieldTypeText     = "text"
	FieldTypeNumber   = "number"
	FieldTypeDropdown = "dropdown"
	FieldTypeDate     = "date"
	FieldTypeCheckbox = "checkbox"
	FieldTypeTextarea = "textarea"
)

// Visibility constants.
const (
	VisibilityAgent   = "agent"
	VisibilityEndUser = "end_user"
	VisibilityBoth    = "both"
)

// CategoryRequirement constants.
const (
	CategoryReqOptional            = "optional"
	CategoryReqRequiredOnCreate    = "required_on_create"
	CategoryReqRequiredBeforeClose = "required_before_close"
)

// FormContext constants for form-based field retrieval.
const (
	FormContextCreate = "create"
	FormContextDetail = "detail"
)

// Category represents a hierarchical category node using materialized path.
type Category struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
	CreatedBy    uuid.UUID  `json:"created_by" db:"created_by"`
	UpdatedBy    uuid.UUID  `json:"updated_by" db:"updated_by"`
	IsDeleted    bool       `json:"is_deleted" db:"is_deleted"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	Version      int        `json:"version" db:"version"`
	Name         string     `json:"name" db:"name"`
	Description  string     `json:"description" db:"description"`
	ParentID     *uuid.UUID `json:"parent_id,omitempty" db:"parent_id"`
	Path         string     `json:"path" db:"path"`
	Depth        int        `json:"depth" db:"depth"`
	IsSelectable bool       `json:"is_selectable" db:"is_selectable"`
	IsArchived   bool       `json:"is_archived" db:"is_archived"`
	ArchivedAt   *time.Time `json:"archived_at,omitempty" db:"archived_at"`
	SortOrder    int        `json:"sort_order" db:"sort_order"`
}

// NewCategory creates a new root Category.
func NewCategory(name string, createdBy uuid.UUID) *Category {
	id := uuid.New()
	now := time.Now().UTC()
	return &Category{
		ID:           id,
		CreatedAt:    now,
		UpdatedAt:    now,
		CreatedBy:    createdBy,
		UpdatedBy:    createdBy,
		Version:      1,
		Name:         name,
		Path:         "/" + id.String(),
		Depth:        0,
		IsSelectable: true,
	}
}

// NewChildCategory creates a new Category under a parent.
// parentPath is the materialized path of the parent node.
// parentDepth is the depth of the parent node.
func NewChildCategory(name string, parentID uuid.UUID, parentPath string, parentDepth int, createdBy uuid.UUID) *Category {
	id := uuid.New()
	now := time.Now().UTC()
	return &Category{
		ID:           id,
		CreatedAt:    now,
		UpdatedAt:    now,
		CreatedBy:    createdBy,
		UpdatedBy:    createdBy,
		Version:      1,
		Name:         name,
		ParentID:     &parentID,
		Path:         parentPath + "/" + id.String(),
		Depth:        parentDepth + 1,
		IsSelectable: true,
	}
}

// CategoryTreeNode represents a category node with children for tree display.
type CategoryTreeNode struct {
	ID           uuid.UUID          `json:"id"`
	Name         string             `json:"name"`
	Description  string             `json:"description"`
	ParentID     *uuid.UUID         `json:"parent_id,omitempty"`
	Path         string             `json:"path"`
	Depth        int                `json:"depth"`
	IsSelectable bool               `json:"is_selectable"`
	IsArchived   bool               `json:"is_archived"`
	SortOrder    int                `json:"sort_order"`
	Children     []*CategoryTreeNode `json:"children"`
}

// CustomField represents a custom field definition.
type CustomField struct {
	ID                 uuid.UUID        `json:"id" db:"id"`
	CreatedAt          time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at" db:"updated_at"`
	CreatedBy          uuid.UUID        `json:"created_by" db:"created_by"`
	UpdatedBy          uuid.UUID        `json:"updated_by" db:"updated_by"`
	IsDeleted          bool             `json:"is_deleted" db:"is_deleted"`
	DeletedAt          *time.Time       `json:"deleted_at,omitempty" db:"deleted_at"`
	Version            int              `json:"version" db:"version"`
	FieldKey           string           `json:"field_key" db:"field_key"`
	Label              string           `json:"label" db:"label"`
	FieldType          string           `json:"field_type" db:"field_type"`
	HintText           string           `json:"hint_text" db:"hint_text"`
	DefaultValue       *string          `json:"default_value,omitempty" db:"default_value"`
	Placeholder        *string          `json:"placeholder,omitempty" db:"placeholder"`
	SortOrder          int              `json:"sort_order" db:"sort_order"`
	IsRequired         bool             `json:"is_required" db:"is_required"`
	RequiredOnStatus   []string         `json:"required_on_status,omitempty" db:"required_on_status"`
	RequiredOnPriority []string         `json:"required_on_priority,omitempty" db:"required_on_priority"`
	MinValue           *float64         `json:"min_value,omitempty" db:"min_value"`
	MaxValue           *float64         `json:"max_value,omitempty" db:"max_value"`
	MaxLength          *int             `json:"max_length,omitempty" db:"max_length"`
	Visibility         string           `json:"visibility" db:"visibility"`
	VisibleOnCreate    bool             `json:"visible_on_create" db:"visible_on_create"`
	VisibleOnDetail    bool             `json:"visible_on_detail" db:"visible_on_detail"`
	VisibleOnList      bool             `json:"visible_on_list" db:"visible_on_list"`
	MandatoryOnCreate  bool             `json:"mandatory_on_create" db:"mandatory_on_create"`
	MandatoryBeforeClose bool           `json:"mandatory_before_close" db:"mandatory_before_close"`
	ValidationRules    json.RawMessage  `json:"validation_rules,omitempty" db:"validation_rules"`
}

// NewCustomField creates a new CustomField.
func NewCustomField(fieldKey, label, fieldType string, createdBy uuid.UUID) *CustomField {
	now := time.Now().UTC()
	return &CustomField{
		ID:              uuid.New(),
		CreatedAt:       now,
		UpdatedAt:       now,
		CreatedBy:       createdBy,
		UpdatedBy:       createdBy,
		Version:         1,
		FieldKey:        fieldKey,
		Label:           label,
		FieldType:       fieldType,
		Visibility:      VisibilityBoth,
		VisibleOnCreate: true,
		VisibleOnDetail: true,
		VisibleOnList:   false,
	}
}

// ValidationRulesData holds the parsed validation rules.
type ValidationRulesData struct {
	MinLength    *int    `json:"min_length,omitempty"`
	MaxLength    *int    `json:"max_length,omitempty"`
	RegexPattern *string `json:"regex_pattern,omitempty"`
}

// FieldFormConfig represents a field's configuration for a specific form context.
type FieldFormConfig struct {
	ID              uuid.UUID       `json:"id"`
	FieldKey        string          `json:"field_key"`
	Label           string          `json:"label"`
	FieldType       string          `json:"field_type"`
	HintText        string          `json:"hint_text"`
	DefaultValue    *string         `json:"default_value,omitempty"`
	Placeholder     *string         `json:"placeholder,omitempty"`
	SortOrder       int             `json:"sort_order"`
	IsMandatory     bool            `json:"is_mandatory"`
	Visibility      string          `json:"visibility"`
	ValidationRules json.RawMessage `json:"validation_rules,omitempty"`
}

// FieldValueValidation represents the result of validating a single field value.
type FieldValueValidation struct {
	FieldKey string `json:"field_key"`
	Valid    bool   `json:"valid"`
	Error    string `json:"error,omitempty"`
}

// DropdownOption represents an option for a dropdown-type custom field.
type DropdownOption struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
	CreatedBy    uuid.UUID  `json:"created_by" db:"created_by"`
	UpdatedBy    uuid.UUID  `json:"updated_by" db:"updated_by"`
	IsDeleted    bool       `json:"is_deleted" db:"is_deleted"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	Version      int        `json:"version" db:"version"`
	FieldID      uuid.UUID  `json:"field_id" db:"field_id"`
	Value        string     `json:"value" db:"value"`
	Label        string     `json:"label" db:"label"`
	SortOrder    int        `json:"sort_order" db:"sort_order"`
	IsDefault    bool       `json:"is_default" db:"is_default"`
}

// NewDropdownOption creates a new DropdownOption.
func NewDropdownOption(fieldID uuid.UUID, value, label string, createdBy uuid.UUID) *DropdownOption {
	now := time.Now().UTC()
	return &DropdownOption{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		CreatedBy: createdBy,
		UpdatedBy: createdBy,
		Version:   1,
		FieldID:   fieldID,
		Value:     value,
		Label:     label,
	}
}

// CategorySetting represents the singleton category requirement configuration per tenant.
type CategorySetting struct {
	ID               uuid.UUID  `json:"id" db:"id"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at" db:"updated_at"`
	CreatedBy        uuid.UUID  `json:"created_by" db:"created_by"`
	UpdatedBy        uuid.UUID  `json:"updated_by" db:"updated_by"`
	IsDeleted        bool       `json:"is_deleted" db:"is_deleted"`
	DeletedAt        *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	Version          int        `json:"version" db:"version"`
	CategoryRequired string     `json:"category_required" db:"category_required"`
	RequireLeafOnly  bool       `json:"require_leaf_only" db:"require_leaf_only"`
}

// NewCategorySetting creates a default CategorySetting.
func NewCategorySetting(createdBy uuid.UUID) *CategorySetting {
	now := time.Now().UTC()
	return &CategorySetting{
		ID:               uuid.New(),
		CreatedAt:        now,
		UpdatedAt:        now,
		CreatedBy:        createdBy,
		UpdatedBy:        createdBy,
		Version:          1,
		CategoryRequired: CategoryReqOptional,
		RequireLeafOnly:  true,
	}
}

// CategoryUsageStats holds category usage statistics.
type CategoryUsageStats struct {
	CategoryID    uuid.UUID `json:"category_id"`
	CategoryName  string    `json:"category_name"`
	IncidentCount int       `json:"incident_count"`
}
