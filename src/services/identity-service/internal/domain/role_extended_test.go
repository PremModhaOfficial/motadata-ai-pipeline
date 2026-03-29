// Package domain tests extended role domain logic.
// [traces-to: US-FND-03.1.01, US-FND-03.1.03, US-FND-03.1.04]
package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestValidateRoleName verifies role name validation rules.
// [traces-to: US-FND-03.1.01/TS-01]
func TestValidateRoleName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid name", "Custom Role", false},
		{"valid with hyphen", "Tier-1 Support", false},
		{"valid with underscore", "my_role", false},
		{"too short", "A", true},
		{"empty", "", true},
		{"too long", string(make([]byte, 101)), true},
		{"valid exactly 2 chars", "AB", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateRoleName(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestCanDeleteRole verifies delete protection logic.
// [traces-to: US-FND-03.1.03/TS-01]
func TestCanDeleteRole(t *testing.T) {
	tests := []struct {
		name      string
		isSeed    bool
		userCount int
		wantErr   bool
		errType   string
	}{
		{"custom role no users", false, 0, false, ""},
		{"custom role with users", false, 3, true, "ROLE_HAS_USERS"},
		{"seed role no users", true, 0, true, "SEED_ROLE_IMMUTABLE"},
		{"seed role with users", true, 5, true, "SEED_ROLE_IMMUTABLE"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CanDeleteRole(tt.isSeed, tt.userCount)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestMergePermissions verifies most-permissive-wins union strategy.
// [traces-to: US-FND-03.1.04/TS-01]
func TestMergePermissions(t *testing.T) {
	direct := []ResolvedPermission{
		{Module: "incident", Resource: "incident", Action: "create", Source: "direct"},
		{Module: "incident", Resource: "incident", Action: "read", Source: "direct"},
	}

	group := []ResolvedPermission{
		{Module: "incident", Resource: "incident", Action: "read", Source: "group-support"},  // duplicate
		{Module: "incident", Resource: "incident", Action: "delete", Source: "group-support"}, // new
		{Module: "admin", Resource: "user", Action: "manage", Source: "group-admin"},          // new
	}

	merged := MergePermissions(direct, group)

	// Should have 4 unique permissions (union)
	assert.Len(t, merged, 4, "merged should be union of all unique permissions")

	// Verify specific permissions exist
	permKeys := make(map[string]bool)
	for _, p := range merged {
		permKeys[p.Module+":"+p.Resource+":"+p.Action] = true
	}
	assert.True(t, permKeys["incident:incident:create"])
	assert.True(t, permKeys["incident:incident:read"])
	assert.True(t, permKeys["incident:incident:delete"])
	assert.True(t, permKeys["admin:user:manage"])
}

// TestMergePermissionsEmpty verifies merge with empty sets.
// [traces-to: US-FND-03.1.04/TS-02]
func TestMergePermissionsEmpty(t *testing.T) {
	// No permissions at all
	merged := MergePermissions(nil, nil)
	assert.Empty(t, merged)

	// Only direct
	direct := []ResolvedPermission{{Module: "a", Resource: "b", Action: "c", Source: "direct"}}
	merged = MergePermissions(direct, nil)
	assert.Len(t, merged, 1)

	// Only group
	group := []ResolvedPermission{{Module: "x", Resource: "y", Action: "z", Source: "group"}}
	merged = MergePermissions(nil, group)
	assert.Len(t, merged, 1)
}

// TestRoleToMap verifies role conversion for DAL.
// [traces-to: US-FND-03.1.01/TS-02]
func TestRoleToMap(t *testing.T) {
	role := NewRole("role-1", "t-001", "Custom Support")
	role.Description = "Support role"
	m := RoleToMap(role)

	assert.Equal(t, "role-1", m["id"])
	assert.Equal(t, "t-001", m["tenant_id"])
	assert.Equal(t, "Custom Support", m["name"])
	assert.Equal(t, "Support role", m["description"])
	assert.Equal(t, false, m["is_seed"])
	assert.Equal(t, "active", m["status"])
	assert.Equal(t, 1, m["version"])
}
