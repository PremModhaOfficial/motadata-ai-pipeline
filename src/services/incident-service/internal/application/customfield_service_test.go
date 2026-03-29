// Package application tests for CustomFieldService.
// [traces-to: US-INC-02.2.01, US-INC-02.2.02, US-INC-02.2.03, US-INC-02.2.04, US-INC-02.2.05]
package application

import (
	"context"
	"testing"

	"github.com/motadata/platform/services/incident-service/internal/domain"
)

// mockFieldRepo is a test double for ports.CustomFieldRepository.
type mockFieldRepo struct {
	createFn func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	getByIDFn func(ctx context.Context, tenantID, id string) ([]byte, error)
	updateFn func(ctx context.Context, tenantID, id string, data map[string]interface{}, version int) ([]byte, error)
	deleteFn func(ctx context.Context, tenantID, id string) ([]byte, error)
	listFn   func(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
}

func (m *mockFieldRepo) Create(ctx context.Context, tid string, data map[string]interface{}) ([]byte, error) {
	if m.createFn != nil { return m.createFn(ctx, tid, data) }
	return encodeResult(data), nil
}
func (m *mockFieldRepo) GetByID(ctx context.Context, tid, id string) ([]byte, error) {
	if m.getByIDFn != nil { return m.getByIDFn(ctx, tid, id) }
	return encodeResult(nil), nil
}
func (m *mockFieldRepo) Update(ctx context.Context, tid, id string, data map[string]interface{}, v int) ([]byte, error) {
	if m.updateFn != nil { return m.updateFn(ctx, tid, id, data, v) }
	return encodeResult(data), nil
}
func (m *mockFieldRepo) Delete(ctx context.Context, tid, id string) ([]byte, error) {
	if m.deleteFn != nil { return m.deleteFn(ctx, tid, id) }
	return encodeResult(nil), nil
}
func (m *mockFieldRepo) List(ctx context.Context, tid string, p, ps int) ([]byte, error) {
	if m.listFn != nil { return m.listFn(ctx, tid, p, ps) }
	return encodeResult(nil), nil
}

// [traces-to: US-INC-02.2.01/TS-03] Create custom field with valid data.
func TestCustomFieldService_Create_Success(t *testing.T) {
	pub := &mockPublisher{}
	svc := NewCustomFieldService(&mockFieldRepo{}, pub)

	data := map[string]interface{}{
		"name":       "Priority Level",
		"field_type": "text",
	}

	result, err := svc.Create(ctxWithTenant(), "tenant-1", data)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if result == nil {
		t.Fatal("Create() returned nil")
	}

	if len(pub.events) == 0 {
		t.Fatal("expected customfield.created event")
	}
}

// [traces-to: US-INC-02.2.01/TS-04] Create custom field with invalid type fails.
func TestCustomFieldService_Create_InvalidType(t *testing.T) {
	svc := NewCustomFieldService(&mockFieldRepo{}, &mockPublisher{})
	data := map[string]interface{}{
		"name":       "Bad Field",
		"field_type": "invalid",
	}
	_, err := svc.Create(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("Create() should fail with invalid field type")
	}
}

// [traces-to: US-INC-02.2.01/TS-05] Dropdown field requires options.
func TestCustomFieldService_Create_DropdownWithoutOptions(t *testing.T) {
	svc := NewCustomFieldService(&mockFieldRepo{}, &mockPublisher{})
	data := map[string]interface{}{
		"name":       "Status",
		"field_type": "dropdown",
	}
	_, err := svc.Create(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("Create() should fail for dropdown without options")
	}
}

// [traces-to: US-INC-02.2.03/TS-01] Soft-delete a custom field.
func TestCustomFieldService_Delete_Success(t *testing.T) {
	pub := &mockPublisher{}
	svc := NewCustomFieldService(&mockFieldRepo{}, pub)

	err := svc.Delete(ctxWithTenant(), "tenant-1", "field-1")
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if len(pub.events) == 0 {
		t.Fatal("expected customfield.deleted event")
	}
}

// [traces-to: US-INC-02.2.04/TS-01] Validate number field with min/max.
func TestCustomFieldService_ValidateFieldValue_Number(t *testing.T) {
	svc := NewCustomFieldService(&mockFieldRepo{}, &mockPublisher{})
	min := 1.0
	max := 100.0
	fieldDef := &domain.CustomFieldDefinition{
		Name:      "Count",
		FieldType: domain.FieldTypeNumber,
		MinValue:  &min,
		MaxValue:  &max,
	}

	if err := svc.ValidateFieldValue(fieldDef, "50"); err != nil {
		t.Errorf("ValidateFieldValue(50) error = %v", err)
	}
	if err := svc.ValidateFieldValue(fieldDef, "0"); err == nil {
		t.Error("ValidateFieldValue(0) should fail below min")
	}
	if err := svc.ValidateFieldValue(fieldDef, "200"); err == nil {
		t.Error("ValidateFieldValue(200) should fail above max")
	}
	if err := svc.ValidateFieldValue(fieldDef, "abc"); err == nil {
		t.Error("ValidateFieldValue(abc) should fail for non-number")
	}
}

// [traces-to: US-INC-02.2.04/TS-02] Validate dropdown field options.
func TestCustomFieldService_ValidateFieldValue_Dropdown(t *testing.T) {
	svc := NewCustomFieldService(&mockFieldRepo{}, &mockPublisher{})
	fieldDef := &domain.CustomFieldDefinition{
		Name:      "Severity",
		FieldType: domain.FieldTypeDropdown,
		Options:   []string{"low", "medium", "high"},
	}

	if err := svc.ValidateFieldValue(fieldDef, "medium"); err != nil {
		t.Errorf("ValidateFieldValue(medium) error = %v", err)
	}
	if err := svc.ValidateFieldValue(fieldDef, "critical"); err == nil {
		t.Error("ValidateFieldValue(critical) should fail - not in options")
	}
}

// [traces-to: US-INC-02.2.04/TS-03] Validate checkbox field.
func TestCustomFieldService_ValidateFieldValue_Checkbox(t *testing.T) {
	svc := NewCustomFieldService(&mockFieldRepo{}, &mockPublisher{})
	fieldDef := &domain.CustomFieldDefinition{
		Name:      "Active",
		FieldType: domain.FieldTypeCheckbox,
	}

	if err := svc.ValidateFieldValue(fieldDef, "true"); err != nil {
		t.Errorf("ValidateFieldValue(true) error = %v", err)
	}
	if err := svc.ValidateFieldValue(fieldDef, "yes"); err == nil {
		t.Error("ValidateFieldValue(yes) should fail - not true/false")
	}
}

// [traces-to: US-INC-02.2.04/TS-04] Validate text field with regex.
func TestCustomFieldService_ValidateFieldValue_TextRegex(t *testing.T) {
	svc := NewCustomFieldService(&mockFieldRepo{}, &mockPublisher{})
	fieldDef := &domain.CustomFieldDefinition{
		Name:      "Code",
		FieldType: domain.FieldTypeText,
		Regex:     "^[A-Z]{3}-[0-9]+$",
	}

	if err := svc.ValidateFieldValue(fieldDef, "ABC-123"); err != nil {
		t.Errorf("ValidateFieldValue(ABC-123) error = %v", err)
	}
	if err := svc.ValidateFieldValue(fieldDef, "abc-123"); err == nil {
		t.Error("ValidateFieldValue(abc-123) should fail regex")
	}
}

// [traces-to: US-INC-02.2.04/TS-05] Required field validation.
func TestCustomFieldService_ValidateFieldValue_Required(t *testing.T) {
	svc := NewCustomFieldService(&mockFieldRepo{}, &mockPublisher{})
	fieldDef := &domain.CustomFieldDefinition{
		Name:       "Must Fill",
		FieldType:  domain.FieldTypeText,
		IsRequired: true,
	}

	if err := svc.ValidateFieldValue(fieldDef, "value"); err != nil {
		t.Errorf("ValidateFieldValue(value) error = %v", err)
	}
	if err := svc.ValidateFieldValue(fieldDef, ""); err == nil {
		t.Error("ValidateFieldValue('') should fail for required field")
	}
}
