// Package application tests for incident-config custom field operations.
// [traces-to: US-INC-03.1.01, US-INC-03.1.02, US-INC-03.1.03, US-INC-03.1.04, US-INC-03.1.05, US-INC-03.1.06]
package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-config/internal/domain"
)

// --- Mock Custom Field Repo ---

type mockCustomFieldRepo struct {
	fields     map[string]*domain.CustomFieldDefinition
	fieldsList []domain.CustomFieldDefinition
}

func newMockCustomFieldRepo() *mockCustomFieldRepo {
	return &mockCustomFieldRepo{fields: make(map[string]*domain.CustomFieldDefinition)}
}

func (m *mockCustomFieldRepo) Create(_ context.Context, def *domain.CustomFieldDefinition) error {
	m.fields[def.ID] = def
	m.fieldsList = append(m.fieldsList, *def)
	return nil
}

func (m *mockCustomFieldRepo) GetByID(_ context.Context, id string) (*domain.CustomFieldDefinition, error) {
	d, ok := m.fields[id]
	if !ok {
		return nil, apperrors.NewNotFound("custom_field", id)
	}
	return d, nil
}

func (m *mockCustomFieldRepo) Update(_ context.Context, def *domain.CustomFieldDefinition) error {
	m.fields[def.ID] = def
	return nil
}

func (m *mockCustomFieldRepo) List(_ context.Context) ([]domain.CustomFieldDefinition, error) {
	return m.fieldsList, nil
}

func (m *mockCustomFieldRepo) Reorder(_ context.Context, _ []domain.ReorderItem) error {
	return nil
}

func (m *mockCustomFieldRepo) ManageDropdownOptions(_ context.Context, _ string, _ []domain.DropdownOption) error {
	return nil
}

// --- Helpers ---

func cfTestCtx() context.Context {
	ctx := context.Background()
	ctx = tenant.WithTenantID(ctx, "a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	ctx = tenant.WithUserID(ctx, "user-001")
	return ctx
}

// --- Tests ---

// TestCustomFieldCreate_HappyPath verifies custom field creation.
// [traces-to: US-INC-03.1.01]
func TestCustomFieldCreate_HappyPath(t *testing.T) {
	repo := newMockCustomFieldRepo()
	pub := &mockConfigPublisher{}
	svc := NewCustomFieldService(repo, pub)

	def := &domain.CustomFieldDefinition{
		Name:      "Urgency Level",
		FieldType: domain.FieldDropdown,
	}
	result, err := svc.Create(cfTestCtx(), def)
	require.NoError(t, err)
	assert.NotEmpty(t, result.ID)
	assert.True(t, result.IsActive)
	assert.Equal(t, 1, result.Version)
}

// TestCustomFieldCreate_InvalidFieldType verifies validation for bad field type.
// [traces-to: US-INC-03.1.01]
func TestCustomFieldCreate_InvalidFieldType(t *testing.T) {
	repo := newMockCustomFieldRepo()
	svc := NewCustomFieldService(repo, nil)

	def := &domain.CustomFieldDefinition{
		Name:      "Bad Field",
		FieldType: "InvalidType",
	}
	_, err := svc.Create(cfTestCtx(), def)
	require.Error(t, err)
	assert.True(t, apperrors.Is(err, apperrors.ErrValidation))
}

// TestCustomFieldCreate_MissingName verifies validation for missing name.
// [traces-to: US-INC-03.1.01]
func TestCustomFieldCreate_MissingName(t *testing.T) {
	repo := newMockCustomFieldRepo()
	svc := NewCustomFieldService(repo, nil)

	def := &domain.CustomFieldDefinition{FieldType: domain.FieldText}
	_, err := svc.Create(cfTestCtx(), def)
	require.Error(t, err)
}

// TestCustomFieldUpdate_HappyPath verifies field updates.
// [traces-to: US-INC-03.1.02]
func TestCustomFieldUpdate_HappyPath(t *testing.T) {
	repo := newMockCustomFieldRepo()
	pub := &mockConfigPublisher{}
	svc := NewCustomFieldService(repo, pub)

	def := &domain.CustomFieldDefinition{Name: "Original", FieldType: domain.FieldText}
	created, err := svc.Create(cfTestCtx(), def)
	require.NoError(t, err)

	updated, err := svc.Update(cfTestCtx(), created.ID, map[string]interface{}{
		"name":      "Updated Name",
		"hint_text": "Enter value",
	})
	require.NoError(t, err)
	assert.Equal(t, "Updated Name", updated.Name)
	assert.Equal(t, "Enter value", updated.HintText)
	assert.Equal(t, 2, updated.Version)
}

// TestCustomFieldUpdate_NotFound verifies error for missing field.
// [traces-to: US-INC-03.1.02]
func TestCustomFieldUpdate_NotFound(t *testing.T) {
	repo := newMockCustomFieldRepo()
	svc := NewCustomFieldService(repo, nil)

	_, err := svc.Update(cfTestCtx(), "nonexistent", map[string]interface{}{"name": "X"})
	require.Error(t, err)
}

// TestCustomFieldDeactivate_HappyPath verifies field deactivation.
// [traces-to: US-INC-03.1.03]
func TestCustomFieldDeactivate_HappyPath(t *testing.T) {
	repo := newMockCustomFieldRepo()
	pub := &mockConfigPublisher{}
	svc := NewCustomFieldService(repo, pub)

	def := &domain.CustomFieldDefinition{Name: "Temp Field", FieldType: domain.FieldText}
	created, err := svc.Create(cfTestCtx(), def)
	require.NoError(t, err)

	err = svc.Deactivate(cfTestCtx(), created.ID)
	require.NoError(t, err)
	assert.False(t, repo.fields[created.ID].IsActive)
}

// TestCustomFieldDeactivate_NotFound verifies error for missing field.
// [traces-to: US-INC-03.1.03]
func TestCustomFieldDeactivate_NotFound(t *testing.T) {
	repo := newMockCustomFieldRepo()
	svc := NewCustomFieldService(repo, nil)

	err := svc.Deactivate(cfTestCtx(), "nonexistent")
	require.Error(t, err)
}

// TestCustomFieldList verifies listing all fields.
// [traces-to: US-INC-03.1.05]
func TestCustomFieldList(t *testing.T) {
	repo := newMockCustomFieldRepo()
	svc := NewCustomFieldService(repo, nil)

	def := &domain.CustomFieldDefinition{Name: "Field A", FieldType: domain.FieldText}
	_, err := svc.Create(cfTestCtx(), def)
	require.NoError(t, err)

	fields, err := svc.List(cfTestCtx())
	require.NoError(t, err)
	assert.Len(t, fields, 1)
}

// TestCustomFieldManageDropdownOptions_HappyPath verifies dropdown options management.
// [traces-to: US-INC-03.1.04]
func TestCustomFieldManageDropdownOptions_HappyPath(t *testing.T) {
	repo := newMockCustomFieldRepo()
	svc := NewCustomFieldService(repo, nil)

	def := &domain.CustomFieldDefinition{Name: "Dropdown", FieldType: domain.FieldDropdown}
	created, err := svc.Create(cfTestCtx(), def)
	require.NoError(t, err)

	err = svc.ManageDropdownOptions(cfTestCtx(), created.ID, []domain.DropdownOption{
		{Label: "Low", Value: "low"},
		{Label: "High", Value: "high"},
	})
	require.NoError(t, err)
}

// TestCustomFieldManageDropdownOptions_NonDropdownField verifies error for non-dropdown.
// [traces-to: US-INC-03.1.04]
func TestCustomFieldManageDropdownOptions_NonDropdownField(t *testing.T) {
	repo := newMockCustomFieldRepo()
	svc := NewCustomFieldService(repo, nil)

	def := &domain.CustomFieldDefinition{Name: "Text Field", FieldType: domain.FieldText}
	created, err := svc.Create(cfTestCtx(), def)
	require.NoError(t, err)

	err = svc.ManageDropdownOptions(cfTestCtx(), created.ID, []domain.DropdownOption{
		{Label: "Opt", Value: "opt"},
	})
	require.Error(t, err)
	assert.True(t, apperrors.Is(err, apperrors.ErrValidation))
}

// TestCustomFieldReorder verifies field reorder delegates correctly.
// [traces-to: US-INC-03.1.06]
func TestCustomFieldReorder(t *testing.T) {
	repo := newMockCustomFieldRepo()
	svc := NewCustomFieldService(repo, nil)

	err := svc.Reorder(cfTestCtx(), []domain.ReorderItem{
		{ID: "f-1", SortOrder: 1},
		{ID: "f-2", SortOrder: 2},
	})
	require.NoError(t, err)
}
