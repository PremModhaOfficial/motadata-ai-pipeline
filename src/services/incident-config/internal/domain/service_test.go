// Package domain provides domain-level validation tests for incident-config-service.
// [traces-to: US-INC-02.1.01]
// [traces-to: US-INC-02.1.03]
// [traces-to: US-INC-02.1.05]
// [traces-to: US-INC-02.2.04]
// [traces-to: US-INC-03.1.01]
// [traces-to: US-INC-03.1.04]
// [traces-to: US-INC-03.2.06]
// [traces-to: US-INC-03.3.01]
// [traces-to: US-INC-03.3.02]
package domain

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestValidateCategoryName(t *testing.T) {
	svc := NewService()

	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"valid name", "Network Issues", nil},
		{"empty name", "", ErrCategoryNameRequired},
		{"whitespace only", "   ", ErrCategoryNameRequired},
		{"single char", "A", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ValidateCategoryName(tt.input)
			if err != tt.wantErr {
				t.Errorf("ValidateCategoryName(%q) = %v, want %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestValidateCategoryDepth(t *testing.T) {
	svc := NewService()

	tests := []struct {
		name    string
		depth   int
		wantErr error
	}{
		{"root depth", 0, nil},
		{"max depth", MaxCategoryDepth, nil},
		{"over max depth", MaxCategoryDepth + 1, ErrCategoryMaxDepth},
		{"mid depth", 5, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ValidateCategoryDepth(tt.depth)
			if err != tt.wantErr {
				t.Errorf("ValidateCategoryDepth(%d) = %v, want %v", tt.depth, err, tt.wantErr)
			}
		})
	}
}

func TestValidateFieldType(t *testing.T) {
	svc := NewService()

	tests := []struct {
		name      string
		fieldType string
		wantErr   error
	}{
		{"text", FieldTypeText, nil},
		{"number", FieldTypeNumber, nil},
		{"dropdown", FieldTypeDropdown, nil},
		{"date", FieldTypeDate, nil},
		{"checkbox", FieldTypeCheckbox, nil},
		{"textarea", FieldTypeTextarea, nil},
		{"invalid", "radio", ErrInvalidFieldType},
		{"empty", "", ErrInvalidFieldType},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ValidateFieldType(tt.fieldType)
			if err != tt.wantErr {
				t.Errorf("ValidateFieldType(%q) = %v, want %v", tt.fieldType, err, tt.wantErr)
			}
		})
	}
}

func TestValidateVisibility(t *testing.T) {
	svc := NewService()

	tests := []struct {
		name    string
		vis     string
		wantErr error
	}{
		{"agent", VisibilityAgent, nil},
		{"end_user", VisibilityEndUser, nil},
		{"both", VisibilityBoth, nil},
		{"invalid", "public", ErrInvalidVisibility},
		{"empty", "", ErrInvalidVisibility},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ValidateVisibility(tt.vis)
			if err != tt.wantErr {
				t.Errorf("ValidateVisibility(%q) = %v, want %v", tt.vis, err, tt.wantErr)
			}
		})
	}
}

func TestValidateCategoryRequirement(t *testing.T) {
	svc := NewService()

	tests := []struct {
		name    string
		req     string
		wantErr error
	}{
		{"optional", CategoryReqOptional, nil},
		{"required_on_create", CategoryReqRequiredOnCreate, nil},
		{"required_before_close", CategoryReqRequiredBeforeClose, nil},
		{"invalid", "always", ErrInvalidCategoryReq},
		{"empty", "", ErrInvalidCategoryReq},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ValidateCategoryRequirement(tt.req)
			if err != tt.wantErr {
				t.Errorf("ValidateCategoryRequirement(%q) = %v, want %v", tt.req, err, tt.wantErr)
			}
		})
	}
}

func TestValidateCustomFieldCreate(t *testing.T) {
	svc := NewService()

	tests := []struct {
		name      string
		fieldKey  string
		label     string
		fieldType string
		wantErr   error
	}{
		{"valid", "severity", "Severity", FieldTypeDropdown, nil},
		{"empty key", "", "Label", FieldTypeText, ErrFieldKeyRequired},
		{"whitespace key", "  ", "Label", FieldTypeText, ErrFieldKeyRequired},
		{"empty label", "key", "", FieldTypeText, ErrFieldLabelRequired},
		{"invalid type", "key", "Label", "radio", ErrInvalidFieldType},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ValidateCustomFieldCreate(tt.fieldKey, tt.label, tt.fieldType)
			if err != tt.wantErr {
				t.Errorf("ValidateCustomFieldCreate(%q, %q, %q) = %v, want %v",
					tt.fieldKey, tt.label, tt.fieldType, err, tt.wantErr)
			}
		})
	}
}

// [traces-to: US-INC-03.3.01]
func TestValidateFormContext(t *testing.T) {
	svc := NewService()

	tests := []struct {
		name    string
		ctx     string
		wantErr error
	}{
		{"create context", FormContextCreate, nil},
		{"detail context", FormContextDetail, nil},
		{"invalid context", "edit", ErrInvalidFormContext},
		{"empty context", "", ErrInvalidFormContext},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ValidateFormContext(tt.ctx)
			if err != tt.wantErr {
				t.Errorf("ValidateFormContext(%q) = %v, want %v", tt.ctx, err, tt.wantErr)
			}
		})
	}
}

// [traces-to: US-INC-03.2.06]
func TestValidateValidationRules(t *testing.T) {
	svc := NewService()

	tests := []struct {
		name    string
		rules   string
		wantErr bool
	}{
		{"empty rules", "", false},
		{"null rules", "null", false},
		{"valid min_length", `{"min_length": 3}`, false},
		{"valid max_length", `{"max_length": 100}`, false},
		{"valid regex", `{"regex_pattern": "^[a-z]+$"}`, false},
		{"valid combined", `{"min_length": 3, "max_length": 100, "regex_pattern": "^\\w+$"}`, false},
		{"negative min_length", `{"min_length": -1}`, true},
		{"negative max_length", `{"max_length": -1}`, true},
		{"min exceeds max", `{"min_length": 10, "max_length": 5}`, true},
		{"invalid regex", `{"regex_pattern": "[invalid"}`, true},
		{"invalid JSON", `{broken`, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.ValidateValidationRules(json.RawMessage(tt.rules))
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateValidationRules(%q) error = %v, wantErr %v", tt.rules, err, tt.wantErr)
			}
		})
	}
}

// [traces-to: US-INC-03.3.02]
func TestValidateFieldValue(t *testing.T) {
	svc := NewService()

	tests := []struct {
		name     string
		field    *CustomField
		value    string
		wantOK   bool
	}{
		{
			"valid text value",
			&CustomField{FieldKey: "name", FieldType: FieldTypeText},
			"hello", true,
		},
		{
			"empty non-mandatory",
			&CustomField{FieldKey: "name", FieldType: FieldTypeText},
			"", true,
		},
		{
			"empty mandatory on create",
			&CustomField{FieldKey: "name", FieldType: FieldTypeText, MandatoryOnCreate: true},
			"", false,
		},
		{
			"valid number",
			&CustomField{FieldKey: "count", FieldType: FieldTypeNumber},
			"42", true,
		},
		{
			"invalid number",
			&CustomField{FieldKey: "count", FieldType: FieldTypeNumber},
			"abc", false,
		},
		{
			"value too short",
			&CustomField{
				FieldKey:        "code",
				FieldType:       FieldTypeText,
				ValidationRules: json.RawMessage(`{"min_length": 5}`),
			},
			"ab", false,
		},
		{
			"value too long",
			&CustomField{
				FieldKey:        "code",
				FieldType:       FieldTypeText,
				ValidationRules: json.RawMessage(`{"max_length": 3}`),
			},
			"abcdef", false,
		},
		{
			"regex mismatch",
			&CustomField{
				FieldKey:        "code",
				FieldType:       FieldTypeText,
				ValidationRules: json.RawMessage(`{"regex_pattern": "^[0-9]+$"}`),
			},
			"abc", false,
		},
		{
			"regex match",
			&CustomField{
				FieldKey:        "code",
				FieldType:       FieldTypeText,
				ValidationRules: json.RawMessage(`{"regex_pattern": "^[0-9]+$"}`),
			},
			"123", true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := svc.ValidateFieldValue(tt.field, tt.value)
			if result.Valid != tt.wantOK {
				t.Errorf("ValidateFieldValue() valid = %v, want %v (error: %s)",
					result.Valid, tt.wantOK, result.Error)
			}
		})
	}
}

// [traces-to: US-INC-02.1.05]
func TestBuildCategoryTree(t *testing.T) {
	rootID := uuid.New()
	childID := uuid.New()
	grandchildID := uuid.New()
	root2ID := uuid.New()

	cats := []*Category{
		{ID: rootID, Name: "Hardware", Path: "/" + rootID.String(), Depth: 0},
		{ID: childID, Name: "Laptops", ParentID: &rootID, Path: "/" + rootID.String() + "/" + childID.String(), Depth: 1},
		{ID: grandchildID, Name: "ThinkPads", ParentID: &childID, Path: "/" + rootID.String() + "/" + childID.String() + "/" + grandchildID.String(), Depth: 2},
		{ID: root2ID, Name: "Software", Path: "/" + root2ID.String(), Depth: 0},
	}

	tree := BuildCategoryTree(cats)

	if len(tree) != 2 {
		t.Fatalf("expected 2 root nodes, got %d", len(tree))
	}

	// Find Hardware root.
	var hw *CategoryTreeNode
	for _, n := range tree {
		if n.Name == "Hardware" {
			hw = n
			break
		}
	}
	if hw == nil {
		t.Fatal("Hardware root not found")
	}
	if len(hw.Children) != 1 {
		t.Fatalf("expected 1 child of Hardware, got %d", len(hw.Children))
	}
	if hw.Children[0].Name != "Laptops" {
		t.Errorf("expected child 'Laptops', got %s", hw.Children[0].Name)
	}
	if len(hw.Children[0].Children) != 1 {
		t.Fatalf("expected 1 grandchild, got %d", len(hw.Children[0].Children))
	}
	if hw.Children[0].Children[0].Name != "ThinkPads" {
		t.Errorf("expected grandchild 'ThinkPads', got %s", hw.Children[0].Children[0].Name)
	}
}

func TestBuildCategoryTree_Empty(t *testing.T) {
	tree := BuildCategoryTree(nil)
	if tree == nil {
		t.Fatal("expected non-nil empty slice")
	}
	if len(tree) != 0 {
		t.Errorf("expected 0 roots, got %d", len(tree))
	}
}

func TestBuildCategoryTree_OrphanedChild(t *testing.T) {
	orphanParentID := uuid.New()
	childID := uuid.New()

	cats := []*Category{
		{ID: childID, Name: "Orphan", ParentID: &orphanParentID, Path: "/missing/" + childID.String(), Depth: 1},
	}

	tree := BuildCategoryTree(cats)
	if len(tree) != 1 {
		t.Fatalf("expected 1 root (orphan treated as root), got %d", len(tree))
	}
	if tree[0].Name != "Orphan" {
		t.Errorf("expected orphan 'Orphan', got %s", tree[0].Name)
	}
}
