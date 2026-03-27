// Package domain contains model constructor tests for incident-config-service.
// [traces-to: US-INC-02.1.01]
// [traces-to: US-INC-03.1.01]
// [traces-to: US-INC-03.1.04]
package domain

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestNewCategory_Root(t *testing.T) {
	userID := uuid.New()
	cat := NewCategory("Hardware", userID)

	if cat.Name != "Hardware" {
		t.Errorf("expected name Hardware, got %s", cat.Name)
	}
	if cat.ParentID != nil {
		t.Error("expected nil parent_id for root category")
	}
	if cat.Depth != 0 {
		t.Errorf("expected depth 0, got %d", cat.Depth)
	}
	if !strings.HasPrefix(cat.Path, "/") {
		t.Errorf("expected path to start with /, got %s", cat.Path)
	}
	if !strings.Contains(cat.Path, cat.ID.String()) {
		t.Errorf("expected path to contain ID %s, got %s", cat.ID, cat.Path)
	}
	if cat.Version != 1 {
		t.Errorf("expected version 1, got %d", cat.Version)
	}
	if !cat.IsSelectable {
		t.Error("expected is_selectable to be true by default")
	}
	if cat.IsDeleted {
		t.Error("expected is_deleted to be false")
	}
}

func TestNewChildCategory(t *testing.T) {
	parentID := uuid.New()
	parentPath := "/" + parentID.String()
	userID := uuid.New()

	child := NewChildCategory("Laptops", parentID, parentPath, 0, userID)

	if child.Name != "Laptops" {
		t.Errorf("expected name Laptops, got %s", child.Name)
	}
	if child.ParentID == nil || *child.ParentID != parentID {
		t.Errorf("expected parent_id %s, got %v", parentID, child.ParentID)
	}
	if child.Depth != 1 {
		t.Errorf("expected depth 1, got %d", child.Depth)
	}
	expectedPath := parentPath + "/" + child.ID.String()
	if child.Path != expectedPath {
		t.Errorf("expected path %s, got %s", expectedPath, child.Path)
	}
	if child.Version != 1 {
		t.Errorf("expected version 1, got %d", child.Version)
	}
}

func TestNewCustomField(t *testing.T) {
	userID := uuid.New()
	field := NewCustomField("severity", "Severity Level", FieldTypeDropdown, userID)

	if field.FieldKey != "severity" {
		t.Errorf("expected field_key severity, got %s", field.FieldKey)
	}
	if field.Label != "Severity Level" {
		t.Errorf("expected label 'Severity Level', got %s", field.Label)
	}
	if field.FieldType != FieldTypeDropdown {
		t.Errorf("expected field_type dropdown, got %s", field.FieldType)
	}
	if field.Visibility != VisibilityBoth {
		t.Errorf("expected visibility 'both', got %s", field.Visibility)
	}
	if field.Version != 1 {
		t.Errorf("expected version 1, got %d", field.Version)
	}
	if field.IsRequired {
		t.Error("expected is_required to be false by default")
	}
}

func TestNewCategorySetting(t *testing.T) {
	userID := uuid.New()
	setting := NewCategorySetting(userID)

	if setting.CategoryRequired != CategoryReqOptional {
		t.Errorf("expected category_required 'optional', got %s", setting.CategoryRequired)
	}
	if !setting.RequireLeafOnly {
		t.Error("expected require_leaf_only to be true by default")
	}
	if setting.Version != 1 {
		t.Errorf("expected version 1, got %d", setting.Version)
	}
}

func TestNewDropdownOption(t *testing.T) {
	fieldID := uuid.New()
	userID := uuid.New()
	opt := NewDropdownOption(fieldID, "high", "High", userID)

	if opt.FieldID != fieldID {
		t.Errorf("expected field_id %s, got %s", fieldID, opt.FieldID)
	}
	if opt.Value != "high" {
		t.Errorf("expected value 'high', got %s", opt.Value)
	}
	if opt.Label != "High" {
		t.Errorf("expected label 'High', got %s", opt.Label)
	}
	if opt.Version != 1 {
		t.Errorf("expected version 1, got %d", opt.Version)
	}
	if opt.IsDefault {
		t.Error("expected is_default to be false by default")
	}
}
