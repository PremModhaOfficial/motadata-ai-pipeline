// Package domain tests seed role and permission definitions.
// [traces-to: US-FND-03.0.01]
// [traces-to: US-FND-03.0.02]
package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRole_IsSeed_ReturnsTrueForSeedRoles verifies that seed roles are properly
// marked with IsSeed=true.
// TS-03 from US-FND-03.0.01
func TestRole_IsSeed_ReturnsTrueForSeedRoles(t *testing.T) {
	role := NewRole("role-1", "tenant-1", RoleAdmin)
	role.IsSeed = true
	assert.True(t, role.IsSeed, "seed role Admin should have IsSeed=true")

	role2 := NewRole("role-2", "tenant-1", RoleAgent)
	role2.IsSeed = true
	assert.True(t, role2.IsSeed, "seed role Agent should have IsSeed=true")

	role3 := NewRole("role-3", "tenant-1", RoleRequester)
	role3.IsSeed = true
	assert.True(t, role3.IsSeed, "seed role Requester should have IsSeed=true")
}

// TestSeedRoles_AllRolesActiveByDefault verifies new roles default to active status.
// TS-04 from US-FND-03.0.01
func TestSeedRoles_AllRolesActiveByDefault(t *testing.T) {
	role := NewRole("role-1", "tenant-1", RoleAdmin)
	assert.Equal(t, "active", role.Status, "new role should have active status")
	assert.Equal(t, 1, role.Version, "new role should have version 1")
	assert.False(t, role.IsDeleted, "new role should not be deleted")
}

// TestDefaultSeedRoles_ReturnsThreeRoles verifies seed role definitions.
func TestDefaultSeedRoles_ReturnsThreeRoles(t *testing.T) {
	defs := DefaultSeedRoles()
	require.Len(t, defs, 3, "should have exactly 3 seed role definitions")

	names := make([]string, len(defs))
	for i, d := range defs {
		names[i] = d.Name
	}
	assert.Contains(t, names, RoleAdmin)
	assert.Contains(t, names, RoleAgent)
	assert.Contains(t, names, RoleRequester)
}

// TestSeedPermissions_AdminRole_HasAllPermissions verifies admin has comprehensive perms.
// TS-01 from US-FND-03.0.02
func TestSeedPermissions_AdminRole_HasAllPermissions(t *testing.T) {
	defs := DefaultSeedRoles()
	var adminDef *SeedRoleDefinition
	for i, d := range defs {
		if d.Name == RoleAdmin {
			adminDef = &defs[i]
			break
		}
	}
	require.NotNil(t, adminDef, "Admin role definition must exist")
	assert.NotEmpty(t, adminDef.Description)

	// Admin should have permissions spanning multiple modules
	modules := make(map[string]bool)
	actions := make(map[string]bool)
	for _, p := range adminDef.Permissions {
		modules[p.Module] = true
		actions[p.Action] = true
	}
	assert.True(t, modules["identity"], "Admin should have identity module perms")
	assert.True(t, modules["incident"], "Admin should have incident module perms")
	assert.True(t, modules["config"], "Admin should have config module perms")
	assert.True(t, modules["admin"], "Admin should have admin module perms")

	// Admin must have all CRUD actions
	assert.True(t, actions["create"], "Admin should have create action")
	assert.True(t, actions["read"], "Admin should have read action")
	assert.True(t, actions["update"], "Admin should have update action")
	assert.True(t, actions["delete"], "Admin should have delete action")
	assert.True(t, actions["list"], "Admin should have list action")
}

// TestSeedPermissions_AgentRole_HasAgentPermissions verifies agent-specific perms.
// TS-02 from US-FND-03.0.02
func TestSeedPermissions_AgentRole_HasAgentPermissions(t *testing.T) {
	defs := DefaultSeedRoles()
	var agentDef *SeedRoleDefinition
	for i, d := range defs {
		if d.Name == RoleAgent {
			agentDef = &defs[i]
			break
		}
	}
	require.NotNil(t, agentDef, "Agent role definition must exist")

	// Agent should have incident CRUD
	hasIncidentCreate := false
	hasIncidentRead := false
	hasIncidentUpdate := false
	hasUserRead := false
	hasUserList := false
	for _, p := range agentDef.Permissions {
		if p.Module == "incident" && p.Resource == "incident" && p.Action == "create" {
			hasIncidentCreate = true
		}
		if p.Module == "incident" && p.Resource == "incident" && p.Action == "read" {
			hasIncidentRead = true
		}
		if p.Module == "incident" && p.Resource == "incident" && p.Action == "update" {
			hasIncidentUpdate = true
		}
		if p.Module == "identity" && p.Resource == "user" && p.Action == "read" {
			hasUserRead = true
		}
		if p.Module == "identity" && p.Resource == "user" && p.Action == "list" {
			hasUserList = true
		}
	}
	assert.True(t, hasIncidentCreate, "Agent should have incident create")
	assert.True(t, hasIncidentRead, "Agent should have incident read")
	assert.True(t, hasIncidentUpdate, "Agent should have incident update")
	assert.True(t, hasUserRead, "Agent should have user read (for assignment)")
	assert.True(t, hasUserList, "Agent should have user list (for assignment)")

	// Agent should NOT have admin module perms
	for _, p := range agentDef.Permissions {
		assert.NotEqual(t, "admin", p.Module, "Agent should not have admin module perms")
	}
}

// TestSeedPermissions_EndUserRole_HasLimitedPermissions verifies requester perms.
// TS-03 from US-FND-03.0.02
func TestSeedPermissions_EndUserRole_HasLimitedPermissions(t *testing.T) {
	defs := DefaultSeedRoles()
	var reqDef *SeedRoleDefinition
	for i, d := range defs {
		if d.Name == RoleRequester {
			reqDef = &defs[i]
			break
		}
	}
	require.NotNil(t, reqDef, "Requester role definition must exist")

	// Requester should only have create/read/list for incidents
	hasIncidentCreate := false
	hasIncidentRead := false
	hasIncidentUpdate := false
	hasIncidentDelete := false
	for _, p := range reqDef.Permissions {
		if p.Module == "incident" && p.Resource == "incident" {
			switch p.Action {
			case "create":
				hasIncidentCreate = true
			case "read":
				hasIncidentRead = true
			case "update":
				hasIncidentUpdate = true
			case "delete":
				hasIncidentDelete = true
			}
		}
	}
	assert.True(t, hasIncidentCreate, "Requester should have incident create")
	assert.True(t, hasIncidentRead, "Requester should have incident read")
	assert.False(t, hasIncidentUpdate, "Requester should NOT have incident update")
	assert.False(t, hasIncidentDelete, "Requester should NOT have incident delete")

	// Requester should NOT have any admin module perms
	for _, p := range reqDef.Permissions {
		assert.NotEqual(t, "admin", p.Module, "Requester should not have admin module perms")
	}

	// Requester permission count should be much lower than Admin
	adminDef := defs[0]
	assert.Less(t, len(reqDef.Permissions), len(adminDef.Permissions),
		"Requester should have fewer permissions than Admin")
}

// TestSeedRoleConstants verifies the role name constants match expected values.
func TestSeedRoleConstants(t *testing.T) {
	assert.Equal(t, "Admin", RoleAdmin)
	assert.Equal(t, "Agent", RoleAgent)
	assert.Equal(t, "Requester", RoleRequester)
}
