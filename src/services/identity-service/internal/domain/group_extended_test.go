// Package domain tests group domain logic.
// [traces-to: US-FND-02.2.03, US-FND-02.2.04]
package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestValidateGroupName verifies group name validation.
// [traces-to: US-FND-02.2.03/TS-01]
func TestValidateGroupName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid name", "Support Team", false},
		{"valid short", "IT", false},
		{"too short", "A", true},
		{"empty", "", true},
		{"too long", string(make([]byte, 101)), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateGroupName(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestGroupToMap verifies group map conversion.
// [traces-to: US-FND-02.2.03/TS-02]
func TestGroupToMap(t *testing.T) {
	group := NewGroup("grp-1", "t-001", "Engineering")
	group.Description = "Engineering team"
	m := GroupToMap(group)

	assert.Equal(t, "grp-1", m["id"])
	assert.Equal(t, "t-001", m["tenant_id"])
	assert.Equal(t, "Engineering", m["name"])
	assert.Equal(t, "Engineering team", m["description"])
	assert.Equal(t, 1, m["version"])
	assert.Equal(t, false, m["is_deleted"])
}
