// Package domain extended tests for incident-config edge cases.
// [traces-to: US-INC-02.1.04, US-INC-03.1.01, US-INC-03.2.05, US-INC-03.2.06, US-INC-03.2.07]
package domain

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFieldType_IsValid_AllTypes(t *testing.T) {
	tests := []struct {
		ft   FieldType
		want bool
	}{
		{FieldText, true},
		{FieldNumber, true},
		{FieldDropdown, true},
		{FieldDate, true},
		{FieldCheckbox, true},
		{FieldTextarea, true},
		{FieldType("Invalid"), false},
		{FieldType(""), false},
	}
	for _, tt := range tests {
		t.Run(string(tt.ft), func(t *testing.T) {
			assert.Equal(t, tt.want, tt.ft.IsValid())
		})
	}
}

func TestCustomFieldDefinition_Validate_MinMaxValidation(t *testing.T) {
	min := 10.0
	max := 5.0
	def := CustomFieldDefinition{
		Name:     "Range",
		TenantID: "t-123",
		FieldType: FieldNumber,
		MinValue: &min,
		MaxValue: &max,
	}
	err := def.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "min_value")
}

func TestCustomFieldDefinition_Validate_ValidMinMax(t *testing.T) {
	min := 1.0
	max := 100.0
	def := CustomFieldDefinition{
		Name:     "Range",
		TenantID: "t-123",
		FieldType: FieldNumber,
		MinValue: &min,
		MaxValue: &max,
	}
	assert.NoError(t, def.Validate())
}

func TestCustomFieldDefinition_Validate_EqualMinMax(t *testing.T) {
	val := 5.0
	def := CustomFieldDefinition{
		Name:     "Fixed",
		TenantID: "t-123",
		FieldType: FieldNumber,
		MinValue: &val,
		MaxValue: &val,
	}
	assert.NoError(t, def.Validate())
}

func TestCategoryService_ValidateArchive_WithChildren_ReturnsError(t *testing.T) {
	svc := &CategoryService{}
	node := &CategoryNode{ID: "cat-1", TenantID: "t1", Name: "Parent"}
	err := svc.ValidateArchive(context.Background(), node, true)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "children")
}

func TestCategoryService_ValidateArchive_NoChildren_Succeeds(t *testing.T) {
	svc := &CategoryService{}
	node := &CategoryNode{ID: "cat-1", TenantID: "t1", Name: "Leaf"}
	assert.NoError(t, svc.ValidateArchive(context.Background(), node, false))
}

func TestCategoryService_BuildTree_EmptyList_ReturnsNil(t *testing.T) {
	svc := &CategoryService{}
	tree := svc.BuildTree(context.Background(), []CategoryNode{}, "")
	assert.Nil(t, tree)
}

func TestCategoryService_BuildTree_DeepNesting(t *testing.T) {
	svc := &CategoryService{}
	nodes := []CategoryNode{
		{ID: "1", Name: "L1", ParentID: ""},
		{ID: "2", Name: "L2", ParentID: "1"},
		{ID: "3", Name: "L3", ParentID: "2"},
	}
	tree := svc.BuildTree(context.Background(), nodes, "")
	require.Len(t, tree, 1)
	assert.Len(t, tree[0].Children, 1)
	assert.Len(t, tree[0].Children[0].Children, 1)
	assert.Equal(t, "L3", tree[0].Children[0].Children[0].Name)
}

func TestCustomFieldService_ValidateFieldValues_ConditionalOnStatus(t *testing.T) {
	svc := &CustomFieldService{}
	defs := []CustomFieldDefinition{
		{
			ID:                 "f1",
			Name:               "Resolution Notes",
			IsActive:           true,
			MandatoryRule:      MandatoryConditionalOnStatus,
			MandatoryCondition: map[string]interface{}{
				"statuses": []interface{}{"resolved", "closed"},
			},
		},
	}

	// Should pass for "open" status
	err := svc.ValidateFieldValues(context.Background(), defs, map[string]interface{}{}, "open", "")
	assert.NoError(t, err)

	// Should fail for "resolved" status without value
	err = svc.ValidateFieldValues(context.Background(), defs, map[string]interface{}{}, "resolved", "")
	assert.Error(t, err)

	// Should pass for "resolved" status with value
	err = svc.ValidateFieldValues(context.Background(), defs, map[string]interface{}{"f1": "Fixed"}, "resolved", "")
	assert.NoError(t, err)
}

func TestCustomFieldService_ValidateFieldValues_ConditionalOnPriority(t *testing.T) {
	svc := &CustomFieldService{}
	defs := []CustomFieldDefinition{
		{
			ID:                 "f1",
			Name:               "Justification",
			IsActive:           true,
			MandatoryRule:      MandatoryConditionalOnPriority,
			MandatoryCondition: map[string]interface{}{
				"priorities": []interface{}{"critical"},
			},
		},
	}

	err := svc.ValidateFieldValues(context.Background(), defs, map[string]interface{}{}, "", "low")
	assert.NoError(t, err)

	err = svc.ValidateFieldValues(context.Background(), defs, map[string]interface{}{}, "", "critical")
	assert.Error(t, err)
}

func TestCustomFieldService_ValidateFieldValues_InactiveFieldSkipped(t *testing.T) {
	svc := &CustomFieldService{}
	defs := []CustomFieldDefinition{
		{
			ID:            "f1",
			Name:          "Deprecated",
			IsActive:      false,
			MandatoryRule: MandatoryAlways,
		},
	}

	err := svc.ValidateFieldValues(context.Background(), defs, map[string]interface{}{}, "", "")
	assert.NoError(t, err)
}

func TestCustomFieldService_ValidateFieldValues_NilValueFails(t *testing.T) {
	svc := &CustomFieldService{}
	defs := []CustomFieldDefinition{
		{ID: "f1", Name: "Required", IsActive: true, MandatoryRule: MandatoryAlways},
	}

	err := svc.ValidateFieldValues(context.Background(), defs, map[string]interface{}{"f1": nil}, "", "")
	assert.Error(t, err)
}

func TestCustomFieldService_ValidateFieldValues_EmptyStringFails(t *testing.T) {
	svc := &CustomFieldService{}
	defs := []CustomFieldDefinition{
		{ID: "f1", Name: "Required", IsActive: true, MandatoryRule: MandatoryAlways},
	}

	err := svc.ValidateFieldValues(context.Background(), defs, map[string]interface{}{"f1": ""}, "", "")
	assert.Error(t, err)
}

func TestValidationError_ErrorFormat(t *testing.T) {
	ve := &ValidationError{Field: "name", Reason: "is required"}
	assert.Equal(t, "validation: name is required", ve.Error())
}
