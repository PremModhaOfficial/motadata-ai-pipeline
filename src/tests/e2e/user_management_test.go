//go:build e2e

package e2e

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─────────────────────────────────────────────────────────────────────────────
// User Management E2E Tests
//
// Covers: create user, duplicate email, view profile, edit profile,
// deactivate user, role assignment, group membership, permission resolution.
// [traces-to: EP-FND-01, EP-FND-03, EP-FND-04]
// ─────────────────────────────────────────────────────────────────────────────

func TestUserManagement_CreateUser_FullProfile(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	email := uniqueEmail("user-create")
	payload := map[string]interface{}{
		"email":      email,
		"password":   "TestPass123!",
		"first_name": "E2E",
		"last_name":  "CreateTest",
		"timezone":   "America/New_York",
		"locale":     "en",
	}

	t.Run("create_user", func(t *testing.T) {
		resp := authed.post(t, "/v1/users", payload)
		requireStatus(t, resp, http.StatusCreated)

		var result map[string]interface{}
		unmarshalResponse(t, resp, &result)
		data := result["data"].(map[string]interface{})
		assert.Equal(t, email, data["email"])
		assert.NotEmpty(t, data["id"])
	})

	t.Run("duplicate_email_returns_conflict", func(t *testing.T) {
		resp := authed.post(t, "/v1/users", payload)
		assert.Equal(t, http.StatusConflict, resp.StatusCode,
			"duplicate email should return 409")
	})
}

func TestUserManagement_ViewAndEditProfile(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	email := uniqueEmail("user-profile")
	resp := authed.post(t, "/v1/users", map[string]interface{}{
		"email":      email,
		"password":   "TestPass123!",
		"first_name": "Profile",
		"last_name":  "ViewEdit",
	})
	requireStatus(t, resp, http.StatusCreated)
	userID := extractID(t, resp)

	t.Run("get_user_by_id", func(t *testing.T) {
		resp := authed.get(t, "/v1/users/"+userID)
		requireStatus(t, resp, http.StatusOK)

		var result map[string]interface{}
		unmarshalResponse(t, resp, &result)
		data := result["data"].(map[string]interface{})
		assert.Equal(t, email, data["email"])
		assert.Equal(t, "Profile", data["first_name"])
	})

	t.Run("update_user_partial", func(t *testing.T) {
		resp := authed.patch(t, "/v1/users/"+userID, map[string]interface{}{
			"first_name": "UpdatedProfile",
			"timezone":   "Europe/London",
		})
		requireStatus(t, resp, http.StatusOK)

		// Verify the update persisted.
		getResp := authed.get(t, "/v1/users/"+userID)
		requireStatus(t, getResp, http.StatusOK)
		var result map[string]interface{}
		unmarshalResponse(t, getResp, &result)
		data := result["data"].(map[string]interface{})
		assert.Equal(t, "UpdatedProfile", data["first_name"])
	})
}

func TestUserManagement_DeactivateUser_CannotLogin(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	email := uniqueEmail("user-deactivate")
	password := "TestPass123!"

	resp := authed.post(t, "/v1/users", map[string]interface{}{
		"email":      email,
		"password":   password,
		"first_name": "Deactivate",
		"last_name":  "Test",
	})
	requireStatus(t, resp, http.StatusCreated)
	userID := extractID(t, resp)

	// Verify the user can sign in before deactivation.
	_, _ = signIn(t, client, email, password)

	// Deactivate.
	resp = authed.post(t, "/v1/users/"+userID+"/deactivate", nil)
	require.True(t, resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusNoContent)

	// Attempt login should fail.
	resp = client.post(t, "/v1/auth/sign-in", map[string]interface{}{
		"email":    email,
		"password": password,
	})
	assert.True(t, resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden,
		"deactivated user should not be able to log in, got %d", resp.StatusCode)
}

func TestUserManagement_ListUsers(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	resp := authed.get(t, "/v1/users")
	requireStatus(t, resp, http.StatusOK)

	var result map[string]interface{}
	unmarshalResponse(t, resp, &result)
	assert.True(t, result["success"] == true, "list users should succeed")
}

func TestUserManagement_SearchUsers(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	// Create a user with a distinctive name.
	uniqueName := uniqueName("searchable")
	email := uniqueEmail("user-search")
	resp := authed.post(t, "/v1/users", map[string]interface{}{
		"email":      email,
		"password":   "TestPass123!",
		"first_name": uniqueName,
		"last_name":  "Findable",
	})
	requireStatus(t, resp, http.StatusCreated)

	t.Run("search_by_name", func(t *testing.T) {
		resp := authed.post(t, "/v1/users/search", map[string]interface{}{
			"query": uniqueName,
		})
		requireStatus(t, resp, http.StatusOK)
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Role assignment and permission resolution.
// ─────────────────────────────────────────────────────────────────────────────

func TestUserManagement_RoleAssignment_PermissionResolution(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	// Create a custom role.
	roleName := uniqueName("e2e-role")
	resp := authed.post(t, "/v1/roles", map[string]interface{}{
		"name":        roleName,
		"description": "E2E test role for permission verification",
	})
	requireStatus(t, resp, http.StatusCreated)
	roleID := extractID(t, resp)

	// Assign permissions to the role.
	resp = authed.put(t, fmt.Sprintf("/v1/roles/%s/permissions", roleID), map[string]interface{}{
		"permission_ids": []string{"incident.view", "incident.create"},
	})
	requireStatus(t, resp, http.StatusOK)

	// Create a user.
	email := uniqueEmail("user-role-assign")
	resp = authed.post(t, "/v1/users", map[string]interface{}{
		"email":      email,
		"password":   "TestPass123!",
		"first_name": "RoleAssign",
		"last_name":  "Test",
	})
	requireStatus(t, resp, http.StatusCreated)
	userID := extractID(t, resp)

	// Assign role to user (PATCH user to add role).
	resp = authed.patch(t, "/v1/users/"+userID, map[string]interface{}{
		"role_ids": []string{roleID},
	})
	requireStatus(t, resp, http.StatusOK)

	t.Run("resolve_user_permissions", func(t *testing.T) {
		resp := authed.get(t, fmt.Sprintf("/v1/users/%s/permissions", userID))
		requireStatus(t, resp, http.StatusOK)

		var result map[string]interface{}
		unmarshalResponse(t, resp, &result)
		assert.True(t, result["success"] == true, "permission resolution should succeed")
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Group membership.
// ─────────────────────────────────────────────────────────────────────────────

func TestUserManagement_GroupMembership(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	// Create a group.
	groupName := uniqueName("e2e-group")
	resp := authed.post(t, "/v1/groups", map[string]interface{}{
		"name":        groupName,
		"description": "E2E test group",
	})
	requireStatus(t, resp, http.StatusCreated)
	groupID := extractID(t, resp)

	// Create a user.
	email := uniqueEmail("user-group")
	resp = authed.post(t, "/v1/users", map[string]interface{}{
		"email":      email,
		"password":   "TestPass123!",
		"first_name": "GroupMember",
		"last_name":  "Test",
	})
	requireStatus(t, resp, http.StatusCreated)
	userID := extractID(t, resp)

	t.Run("add_member_to_group", func(t *testing.T) {
		resp := authed.post(t, fmt.Sprintf("/v1/groups/%s/members", groupID), map[string]interface{}{
			"user_ids": []string{userID},
		})
		requireStatus(t, resp, http.StatusOK)
	})

	t.Run("list_group_members", func(t *testing.T) {
		resp := authed.get(t, fmt.Sprintf("/v1/groups/%s/members", groupID))
		requireStatus(t, resp, http.StatusOK)
	})

	t.Run("remove_member_from_group", func(t *testing.T) {
		resp := authed.doRequest(t, http.MethodDelete, fmt.Sprintf("/v1/groups/%s/members", groupID), map[string]interface{}{
			"user_ids": []string{userID},
		})
		requireStatus(t, resp, http.StatusOK)
	})
}
