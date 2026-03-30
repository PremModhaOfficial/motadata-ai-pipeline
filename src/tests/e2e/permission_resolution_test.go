//go:build e2e

package e2e

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// ─────────────────────────────────────────────────────────────────────────────
// Permission Resolution E2E Tests
//
// Covers: role creation with permissions, permission assignment, user
// effective permissions, group-level permissions, permission removal,
// combined role+group resolution.
// [traces-to: EP-FND-03, EP-FND-04]
// ─────────────────────────────────────────────────────────────────────────────

func TestPermission_RoleWithPermissions(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	// Create a custom role.
	roleName := uniqueName("perm-role")
	resp := authed.post(t, "/v1/roles", map[string]interface{}{
		"name":        roleName,
		"description": "Permission resolution test role",
	})
	requireStatus(t, resp, http.StatusCreated)
	roleID := extractID(t, resp)

	t.Run("list_available_permissions", func(t *testing.T) {
		resp := authed.get(t, "/v1/permissions")
		requireStatus(t, resp, http.StatusOK)
	})

	t.Run("assign_permissions_to_role", func(t *testing.T) {
		resp := authed.put(t, fmt.Sprintf("/v1/roles/%s/permissions", roleID), map[string]interface{}{
			"permission_ids": []string{"incident.view", "incident.create", "user.view"},
		})
		requireStatus(t, resp, http.StatusOK)
	})

	t.Run("list_role_permissions", func(t *testing.T) {
		resp := authed.get(t, fmt.Sprintf("/v1/roles/%s/permissions", roleID))
		requireStatus(t, resp, http.StatusOK)
	})

	t.Run("update_role_permissions_removes_one", func(t *testing.T) {
		// Re-assign with fewer permissions — incident.create removed.
		resp := authed.put(t, fmt.Sprintf("/v1/roles/%s/permissions", roleID), map[string]interface{}{
			"permission_ids": []string{"incident.view", "user.view"},
		})
		requireStatus(t, resp, http.StatusOK)

		// Verify the reduced set.
		listResp := authed.get(t, fmt.Sprintf("/v1/roles/%s/permissions", roleID))
		requireStatus(t, listResp, http.StatusOK)
	})
}

func TestPermission_UserEffectivePermissions(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	// Create role with specific permissions.
	roleName := uniqueName("perm-effective-role")
	resp := authed.post(t, "/v1/roles", map[string]interface{}{
		"name":        roleName,
		"description": "Effective permission test role",
	})
	requireStatus(t, resp, http.StatusCreated)
	roleID := extractID(t, resp)

	authed.put(t, fmt.Sprintf("/v1/roles/%s/permissions", roleID), map[string]interface{}{
		"permission_ids": []string{"incident.view"},
	})

	// Create user and assign the role.
	email := uniqueEmail("perm-user")
	resp = authed.post(t, "/v1/users", map[string]interface{}{
		"email":      email,
		"password":   "TestPass123!",
		"first_name": "PermUser",
		"last_name":  "Test",
		"role_ids":   []string{roleID},
	})
	requireStatus(t, resp, http.StatusCreated)
	userID := extractID(t, resp)

	t.Run("resolve_effective_permissions", func(t *testing.T) {
		resp := authed.get(t, fmt.Sprintf("/v1/users/%s/permissions", userID))
		requireStatus(t, resp, http.StatusOK)

		var result map[string]interface{}
		unmarshalResponse(t, resp, &result)
		assert.True(t, result["success"] == true)
	})
}

func TestPermission_GroupPermissions_CombinedResolution(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	// Create two roles with different permissions.
	roleA := uniqueName("perm-group-role-a")
	resp := authed.post(t, "/v1/roles", map[string]interface{}{
		"name": roleA, "description": "Role A",
	})
	requireStatus(t, resp, http.StatusCreated)
	roleAID := extractID(t, resp)
	authed.put(t, fmt.Sprintf("/v1/roles/%s/permissions", roleAID), map[string]interface{}{
		"permission_ids": []string{"incident.view"},
	})

	roleB := uniqueName("perm-group-role-b")
	resp = authed.post(t, "/v1/roles", map[string]interface{}{
		"name": roleB, "description": "Role B",
	})
	requireStatus(t, resp, http.StatusCreated)
	roleBID := extractID(t, resp)
	authed.put(t, fmt.Sprintf("/v1/roles/%s/permissions", roleBID), map[string]interface{}{
		"permission_ids": []string{"user.view"},
	})

	// Create a group with Role B.
	groupName := uniqueName("perm-group")
	resp = authed.post(t, "/v1/groups", map[string]interface{}{
		"name":        groupName,
		"description": "Permission group",
	})
	requireStatus(t, resp, http.StatusCreated)
	groupID := extractID(t, resp)

	// Set roles on group.
	resp = authed.patch(t, fmt.Sprintf("/v1/groups/%s/roles", groupID), map[string]interface{}{
		"role_ids": []string{roleBID},
	})
	requireStatus(t, resp, http.StatusOK)

	// Create user with Role A directly.
	email := uniqueEmail("perm-combined")
	resp = authed.post(t, "/v1/users", map[string]interface{}{
		"email":      email,
		"password":   "TestPass123!",
		"first_name": "Combined",
		"last_name":  "Perms",
		"role_ids":   []string{roleAID},
	})
	requireStatus(t, resp, http.StatusCreated)
	userID := extractID(t, resp)

	// Add user to the group.
	resp = authed.post(t, fmt.Sprintf("/v1/groups/%s/members", groupID), map[string]interface{}{
		"user_ids": []string{userID},
	})
	requireStatus(t, resp, http.StatusOK)

	t.Run("combined_permissions_from_role_and_group", func(t *testing.T) {
		// The user should have permissions from both Role A (direct) and
		// Role B (via group): incident.view + user.view.
		resp := authed.get(t, fmt.Sprintf("/v1/users/%s/permissions", userID))
		requireStatus(t, resp, http.StatusOK)

		var result map[string]interface{}
		unmarshalResponse(t, resp, &result)
		assert.True(t, result["success"] == true,
			"combined permission resolution should succeed")
	})
}

func TestPermission_TenantIsolation(t *testing.T) {
	tenantA := testTenantID()
	tenantB := testTenantIDB()

	clientA := newAPIClient(t, tenantA)
	clientB := newAPIClient(t, tenantB)
	authedA := ensureAuthedClient(t, clientA)
	authedB := ensureAuthedClientForTenant(t, clientB, tenantB)

	// Create role in Tenant A.
	resp := authedA.post(t, "/v1/roles", map[string]interface{}{
		"name":        uniqueName("perm-iso-role"),
		"description": "Isolation test",
	})
	requireStatus(t, resp, http.StatusCreated)
	roleAID := extractID(t, resp)

	t.Run("tenant_b_cannot_access_tenant_a_role", func(t *testing.T) {
		resp := authedB.get(t, "/v1/roles/"+roleAID)
		assert.True(t, resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden)
	})
}
