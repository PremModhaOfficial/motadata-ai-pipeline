// [traces-to: US-INC-02.1.01, US-INC-03.1.01]
package domain

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCategoryNode_Validate(t *testing.T) {
	tests := []struct {
		name    string
		node    CategoryNode
		wantErr bool
	}{
		{name: "valid", node: CategoryNode{Name: "Network", TenantID: "t-123"}, wantErr: false},
		{name: "empty name", node: CategoryNode{TenantID: "t-123"}, wantErr: true},
		{name: "empty tenant", node: CategoryNode{Name: "Network"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.node.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestCustomFieldDefinition_Validate(t *testing.T) {
	tests := []struct {
		name    string
		def     CustomFieldDefinition
		wantErr bool
	}{
		{name: "valid text", def: CustomFieldDefinition{Name: "Region", TenantID: "t-123", FieldType: FieldText}, wantErr: false},
		{name: "invalid type", def: CustomFieldDefinition{Name: "Region", TenantID: "t-123", FieldType: "Invalid"}, wantErr: true},
		{name: "empty name", def: CustomFieldDefinition{TenantID: "t-123", FieldType: FieldText}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.def.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestCategoryService_BuildTree(t *testing.T) {
	svc := &CategoryService{}
	nodes := []CategoryNode{
		{ID: "1", Name: "Hardware", ParentID: ""},
		{ID: "2", Name: "Laptop", ParentID: "1"},
		{ID: "3", Name: "Desktop", ParentID: "1"},
		{ID: "4", Name: "Software", ParentID: ""},
	}
	tree := svc.BuildTree(context.Background(), nodes, "")
	require.Len(t, tree, 2)
	assert.Equal(t, "Hardware", tree[0].Name)
	assert.Len(t, tree[0].Children, 2)
	assert.Equal(t, "Software", tree[1].Name)
	assert.Empty(t, tree[1].Children)
}

func TestCustomFieldService_ValidateFieldValues(t *testing.T) {
	svc := &CustomFieldService{}
	defs := []CustomFieldDefinition{
		{ID: "f1", Name: "Region", IsActive: true, MandatoryRule: MandatoryAlways},
		{ID: "f2", Name: "Cost", IsActive: true, MandatoryRule: MandatoryNever},
	}
	err := svc.ValidateFieldValues(context.Background(), defs, map[string]interface{}{"f1": "US"}, "", "")
	assert.NoError(t, err)

	err = svc.ValidateFieldValues(context.Background(), defs, map[string]interface{}{}, "", "")
	assert.Error(t, err)
}
