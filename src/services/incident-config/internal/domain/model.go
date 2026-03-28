// Package domain contains the core domain models for incident-config.
// [traces-to: US-INC-02.1.01, US-INC-03.1.01]
package domain

import (
	"context"
	"fmt"
	"time"
)

// CategoryNode represents a hierarchical incident category.
// [traces-to: US-INC-02.1.01, US-INC-02.1.02, US-INC-02.1.03, US-INC-02.1.04, US-INC-02.1.05, US-INC-02.1.06]
type CategoryNode struct {
	ID           string     `json:"id" msgpack:"id"`
	TenantID     string     `json:"tenant_id" msgpack:"tenant_id"`
	Name         string     `json:"name" msgpack:"name"`
	ParentID     string     `json:"parent_id,omitempty" msgpack:"parent_id"`
	IsParentOnly bool       `json:"is_parent_only" msgpack:"is_parent_only"`
	SortOrder    int        `json:"sort_order" msgpack:"sort_order"`
	IsArchived   bool       `json:"is_archived" msgpack:"is_archived"`
	Version      int        `json:"version" msgpack:"version"`
	CreatedAt    time.Time  `json:"created_at" msgpack:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" msgpack:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty" msgpack:"deleted_at"`
}

// Validate checks that a category node has required fields.
func (c *CategoryNode) Validate() error {
	if c.Name == "" {
		return &ValidationError{Field: "name", Reason: "is required"}
	}
	if c.TenantID == "" {
		return &ValidationError{Field: "tenant_id", Reason: "is required"}
	}
	return nil
}

// CategoryTreeNode represents a node in the category tree with children.
// [traces-to: US-INC-02.1.05]
type CategoryTreeNode struct {
	CategoryNode
	Children []CategoryTreeNode `json:"children,omitempty"`
}

// CategoryPathSegment represents a segment in the path from root to a category.
type CategoryPathSegment struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// CategorySetting holds a key-value configuration for categories.
// [traces-to: US-INC-02.2.04]
type CategorySetting struct {
	ID        string    `json:"id" msgpack:"id"`
	TenantID  string    `json:"tenant_id" msgpack:"tenant_id"`
	Key       string    `json:"key" msgpack:"key"`
	Value     string    `json:"value" msgpack:"value"`
	UpdatedAt time.Time `json:"updated_at" msgpack:"updated_at"`
	UpdatedBy string    `json:"updated_by" msgpack:"updated_by"`
}

// CustomFieldDefinition defines a custom field for incidents.
// [traces-to: US-INC-03.1.01, US-INC-03.1.02, US-INC-03.1.03, US-INC-03.1.04, US-INC-03.1.05, US-INC-03.1.06]
type CustomFieldDefinition struct {
	ID                 string                 `json:"id" msgpack:"id"`
	TenantID           string                 `json:"tenant_id" msgpack:"tenant_id"`
	Name               string                 `json:"name" msgpack:"name"`
	FieldType          FieldType              `json:"field_type" msgpack:"field_type"`
	HintText           string                 `json:"hint_text,omitempty" msgpack:"hint_text"`
	DefaultValue       string                 `json:"default_value,omitempty" msgpack:"default_value"`
	MinValue           *float64               `json:"min_value,omitempty" msgpack:"min_value"`
	MaxValue           *float64               `json:"max_value,omitempty" msgpack:"max_value"`
	Visibility         FieldVisibility        `json:"visibility" msgpack:"visibility"`
	MandatoryRule      MandatoryRule          `json:"mandatory_rule" msgpack:"mandatory_rule"`
	MandatoryCondition map[string]interface{} `json:"mandatory_condition,omitempty" msgpack:"mandatory_condition"`
	SortOrder          int                    `json:"sort_order" msgpack:"sort_order"`
	IsActive           bool                   `json:"is_active" msgpack:"is_active"`
	Version            int                    `json:"version" msgpack:"version"`
	CreatedAt          time.Time              `json:"created_at" msgpack:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at" msgpack:"updated_at"`
	DeletedAt          *time.Time             `json:"deleted_at,omitempty" msgpack:"deleted_at"`
}

// Validate checks that a custom field definition has required fields.
func (d *CustomFieldDefinition) Validate() error {
	if d.Name == "" {
		return &ValidationError{Field: "name", Reason: "is required"}
	}
	if d.TenantID == "" {
		return &ValidationError{Field: "tenant_id", Reason: "is required"}
	}
	if !d.FieldType.IsValid() {
		return &ValidationError{Field: "field_type", Reason: fmt.Sprintf("invalid field type: %s", d.FieldType)}
	}
	if d.MinValue != nil && d.MaxValue != nil && *d.MinValue > *d.MaxValue {
		return &ValidationError{Field: "min_value", Reason: "must be less than or equal to max_value"}
	}
	return nil
}

// FieldType enumerates supported custom field types.
type FieldType string

const (
	FieldText     FieldType = "Text"
	FieldNumber   FieldType = "Number"
	FieldDropdown FieldType = "Dropdown"
	FieldDate     FieldType = "Date"
	FieldCheckbox FieldType = "Checkbox"
	FieldTextarea FieldType = "Textarea"
)

// IsValid checks if a FieldType is recognized.
func (ft FieldType) IsValid() bool {
	switch ft {
	case FieldText, FieldNumber, FieldDropdown, FieldDate, FieldCheckbox, FieldTextarea:
		return true
	}
	return false
}

// FieldVisibility controls who can see a field.
type FieldVisibility string

const (
	VisibilityEndUserOnly FieldVisibility = "EndUserOnly"
	VisibilityAgentOnly   FieldVisibility = "AgentOnly"
	VisibilityBoth        FieldVisibility = "Both"
)

// MandatoryRule controls when a field is mandatory.
// [traces-to: US-INC-03.2.05, US-INC-03.2.06, US-INC-03.2.07]
type MandatoryRule string

const (
	MandatoryNever                 MandatoryRule = "Never"
	MandatoryAlways                MandatoryRule = "Always"
	MandatoryConditionalOnStatus   MandatoryRule = "ConditionalOnStatus"
	MandatoryConditionalOnPriority MandatoryRule = "ConditionalOnPriority"
)

// DropdownOption is a selectable value for a Dropdown custom field.
// [traces-to: US-INC-03.1.04]
type DropdownOption struct {
	ID        string `json:"id" msgpack:"id"`
	FieldID   string `json:"field_id" msgpack:"field_id"`
	Label     string `json:"label" msgpack:"label"`
	Value     string `json:"value" msgpack:"value"`
	SortOrder int    `json:"sort_order" msgpack:"sort_order"`
	IsActive  bool   `json:"is_active" msgpack:"is_active"`
}

// ReorderItem defines a position update for category or field reordering.
type ReorderItem struct {
	ID        string `json:"id"`
	SortOrder int    `json:"sort_order"`
}

// CategoryFilter holds filter criteria for listing categories.
type CategoryFilter struct {
	ParentID   string `json:"parent_id,omitempty"`
	IsArchived *bool  `json:"is_archived,omitempty"`
	Search     string `json:"search,omitempty"`
	Limit      int    `json:"limit,omitempty"`
	Offset     int    `json:"offset,omitempty"`
}

// CategoryService provides domain-level validation and tree operations.
type CategoryService struct{}

// ValidateCreate validates category creation rules.
func (s *CategoryService) ValidateCreate(_ context.Context, node *CategoryNode) error {
	return node.Validate()
}

// ValidateArchive checks if a category can be archived.
// [traces-to: US-INC-02.1.04]
func (s *CategoryService) ValidateArchive(_ context.Context, _ *CategoryNode, hasChildren bool) error {
	if hasChildren {
		return &ValidationError{Field: "id", Reason: "cannot archive a category with children"}
	}
	return nil
}

// BuildTree transforms a flat list of categories into a tree structure.
// [traces-to: US-INC-02.1.05]
func (s *CategoryService) BuildTree(_ context.Context, nodes []CategoryNode, rootID string) []CategoryTreeNode {
	childMap := make(map[string][]CategoryNode)
	for _, n := range nodes {
		childMap[n.ParentID] = append(childMap[n.ParentID], n)
	}

	var build func(parentID string) []CategoryTreeNode
	build = func(parentID string) []CategoryTreeNode {
		children, ok := childMap[parentID]
		if !ok {
			return nil
		}
		result := make([]CategoryTreeNode, 0, len(children))
		for _, c := range children {
			treeNode := CategoryTreeNode{
				CategoryNode: c,
				Children:     build(c.ID),
			}
			result = append(result, treeNode)
		}
		return result
	}

	return build(rootID)
}

// CustomFieldService provides domain-level validation for custom fields.
type CustomFieldService struct{}

// ValidateCreate validates custom field creation rules.
func (s *CustomFieldService) ValidateCreate(_ context.Context, def *CustomFieldDefinition) error {
	return def.Validate()
}

// ValidateFieldValues validates field values against definitions.
// [traces-to: US-INC-03.3.02, US-INC-03.3.03]
func (s *CustomFieldService) ValidateFieldValues(_ context.Context, defs []CustomFieldDefinition, values map[string]interface{}, status, priority string) error {
	defMap := make(map[string]*CustomFieldDefinition)
	for i := range defs {
		defMap[defs[i].ID] = &defs[i]
	}

	for id, def := range defMap {
		if !def.IsActive {
			continue
		}
		val, exists := values[id]

		isMandatory := false
		switch def.MandatoryRule {
		case MandatoryAlways:
			isMandatory = true
		case MandatoryConditionalOnStatus:
			if cond, ok := def.MandatoryCondition["statuses"]; ok {
				if statuses, ok := cond.([]interface{}); ok {
					for _, s := range statuses {
						if s == status {
							isMandatory = true
							break
						}
					}
				}
			}
		case MandatoryConditionalOnPriority:
			if cond, ok := def.MandatoryCondition["priorities"]; ok {
				if priorities, ok := cond.([]interface{}); ok {
					for _, p := range priorities {
						if p == priority {
							isMandatory = true
							break
						}
					}
				}
			}
		}

		if isMandatory && (!exists || val == nil || val == "") {
			return &ValidationError{Field: def.Name, Reason: "is required"}
		}
	}
	return nil
}

// ValidationError represents a domain validation failure.
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return "validation: " + e.Field + " " + e.Reason
}
