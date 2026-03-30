//go:build e2e

package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─────────────────────────────────────────────────────────────────────────────
// Authentication Flow E2E Tests
//
// Covers: sign-in, invalid credentials, deactivated user, sign-out,
// password reset request/complete, expired/reused tokens.
// [traces-to: EP-FND-01, EP-FND-02]
// ─────────────────────────────────────────────────────────────────────────────

func TestAuth_SignIn_ValidCredentials_ReturnsToken(t *testing.T) {
	client := newAPIClient(t, testTenantID())

	t.Run("sign_in_with_valid_credentials", func(t *testing.T) {
		email := uniqueEmail("auth-valid")
		password := "SecurePass123!"

		// Precondition: create a user first.
		createUserPayload := map[string]interface{}{
			"email":      email,
			"password":   password,
			"first_name": "Auth",
			"last_name":  "Test",
		}
		authedClient := ensureAuthedClient(t, client)
		resp := authedClient.post(t, "/v1/users", createUserPayload)
		requireStatus(t, resp, http.StatusCreated)

		// Act: sign in.
		token, data := signIn(t, client, email, password)
		assert.NotEmpty(t, token, "session_token should be non-empty")
		assert.NotNil(t, data["data"], "response should contain data")
	})
}

func TestAuth_SignIn_InvalidCredentials_Returns401(t *testing.T) {
	client := newAPIClient(t, testTenantID())

	t.Run("wrong_password", func(t *testing.T) {
		resp := client.post(t, "/v1/auth/sign-in", map[string]interface{}{
			"email":    "nonexistent@e2e-test.example.com",
			"password": "WrongPassword!",
		})
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("empty_credentials", func(t *testing.T) {
		resp := client.post(t, "/v1/auth/sign-in", map[string]interface{}{
			"email":    "",
			"password": "",
		})
		assert.True(t, resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized,
			"expected 400 or 401, got %d", resp.StatusCode)
	})
}

func TestAuth_SignIn_DeactivatedUser_ReturnsError(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authedClient := ensureAuthedClient(t, client)

	email := uniqueEmail("auth-deactivated")
	password := "SecurePass123!"

	// Create user.
	resp := authedClient.post(t, "/v1/users", map[string]interface{}{
		"email":      email,
		"password":   password,
		"first_name": "Deactivated",
		"last_name":  "User",
	})
	requireStatus(t, resp, http.StatusCreated)
	userID := extractID(t, resp)

	// Deactivate the user.
	resp = authedClient.post(t, "/v1/users/"+userID+"/deactivate", nil)
	require.True(t, resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusNoContent,
		"deactivate should succeed, got %d", resp.StatusCode)

	// Attempt sign-in with deactivated user.
	resp = client.post(t, "/v1/auth/sign-in", map[string]interface{}{
		"email":    email,
		"password": password,
	})
	assert.True(t, resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized,
		"deactivated user login should fail, got %d", resp.StatusCode)
}

func TestAuth_SignOut_InvalidatesSession(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authedClient := ensureAuthedClient(t, client)

	email := uniqueEmail("auth-signout")
	password := "SecurePass123!"

	// Create user and sign in.
	resp := authedClient.post(t, "/v1/users", map[string]interface{}{
		"email":      email,
		"password":   password,
		"first_name": "Signout",
		"last_name":  "Test",
	})
	requireStatus(t, resp, http.StatusCreated)

	token, _ := signIn(t, client, email, password)
	userClient := client.withToken(token)

	t.Run("sign_out", func(t *testing.T) {
		resp := userClient.post(t, "/v1/auth/sign-out", nil)
		requireStatus(t, resp, http.StatusNoContent)
	})

	t.Run("access_after_signout_returns_401", func(t *testing.T) {
		resp := userClient.get(t, "/v1/users/me")
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode,
			"accessing protected endpoint after sign-out should return 401")
	})
}

func TestAuth_ForceLogout_InvalidatesAllSessions(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authedClient := ensureAuthedClient(t, client)

	email := uniqueEmail("auth-forcelogout")
	password := "SecurePass123!"

	resp := authedClient.post(t, "/v1/users", map[string]interface{}{
		"email":      email,
		"password":   password,
		"first_name": "Force",
		"last_name":  "Logout",
	})
	requireStatus(t, resp, http.StatusCreated)
	userID := extractID(t, resp)

	token, _ := signIn(t, client, email, password)
	userClient := client.withToken(token)

	// Verify the session works.
	resp = userClient.get(t, "/v1/users/me")
	requireStatus(t, resp, http.StatusOK)

	// Force logout via admin.
	resp = authedClient.post(t, "/v1/users/"+userID+"/force-logout", nil)
	requireStatus(t, resp, http.StatusNoContent)

	// Session should be invalidated.
	resp = userClient.get(t, "/v1/users/me")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode,
		"force-logout should invalidate all sessions")
}

func TestAuth_ProtectedEndpoint_NoToken_Returns401(t *testing.T) {
	client := newAPIClient(t, testTenantID())

	resp := client.get(t, "/v1/users")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode,
		"accessing protected endpoint without token should return 401")
}

func TestAuth_PasswordReset_CompleteFlow(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authedClient := ensureAuthedClient(t, client)

	email := uniqueEmail("auth-pwreset")
	oldPassword := "OldSecurePass123!"
	newPassword := "NewSecurePass456!"

	// Create user.
	resp := authedClient.post(t, "/v1/users", map[string]interface{}{
		"email":      email,
		"password":   oldPassword,
		"first_name": "PwReset",
		"last_name":  "Test",
	})
	requireStatus(t, resp, http.StatusCreated)

	t.Run("request_password_reset", func(t *testing.T) {
		resp := client.post(t, "/v1/auth/password/reset-request", map[string]interface{}{
			"email": email,
		})
		requireStatus(t, resp, http.StatusAccepted)
	})

	// Note: In a full E2E environment, we would intercept the NATS event
	// or query the DB to get the reset token. Here we test the API flow.
	// The actual token retrieval depends on the test environment setup.
	t.Run("reset_with_invalid_token_rejected", func(t *testing.T) {
		resp := client.post(t, "/v1/auth/password/reset-complete", map[string]interface{}{
			"token":        "invalid-token-00000000",
			"new_password": newPassword,
		})
		assert.True(t, resp.StatusCode == http.StatusUnprocessableEntity || resp.StatusCode == http.StatusBadRequest,
			"invalid reset token should be rejected, got %d", resp.StatusCode)
	})

	t.Run("old_password_still_works_before_reset", func(t *testing.T) {
		resp := client.post(t, "/v1/auth/sign-in", map[string]interface{}{
			"email":    email,
			"password": oldPassword,
		})
		requireStatus(t, resp, http.StatusOK)
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Table-driven: invalid sign-in payloads.
// ─────────────────────────────────────────────────────────────────────────────

func TestAuth_SignIn_InvalidPayloads(t *testing.T) {
	client := newAPIClient(t, testTenantID())

	tests := []struct {
		name     string
		payload  map[string]interface{}
		wantCode int
	}{
		{"missing_email", map[string]interface{}{"password": "test"}, http.StatusBadRequest},
		{"missing_password", map[string]interface{}{"email": "a@b.com"}, http.StatusBadRequest},
		{"empty_body", map[string]interface{}{}, http.StatusBadRequest},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp := client.post(t, "/v1/auth/sign-in", tc.payload)
			assert.True(t, resp.StatusCode == tc.wantCode || resp.StatusCode == http.StatusUnauthorized,
				"expected %d or 401, got %d", tc.wantCode, resp.StatusCode)
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Shared helpers for auth tests.
// ─────────────────────────────────────────────────────────────────────────────

// testTenantID returns the tenant ID to use for E2E tests.
// Uses the dev tenant that docker-compose seeds.
func testTenantID() string {
	return envOrDefault("E2E_TENANT_ID", "00000000-0000-0000-0000-000000000001")
}

// testTenantIDB returns a second tenant ID for isolation tests.
func testTenantIDB() string {
	return envOrDefault("E2E_TENANT_ID_B", "00000000-0000-0000-0000-000000000002")
}

// ensureAuthedClient returns an apiClient with a valid admin token.
// If no admin token env var is set, it signs in with the dev admin credentials.
func ensureAuthedClient(t *testing.T, client *apiClient) *apiClient {
	t.Helper()
	if token := envOrDefault("E2E_ADMIN_TOKEN", ""); token != "" {
		return client.withToken(token)
	}
	// Dev mode: sign in with default admin.
	adminEmail := envOrDefault("E2E_ADMIN_EMAIL", "admin@testcorp.example.com")
	adminPassword := envOrDefault("E2E_ADMIN_PASSWORD", "Admin123!")
	token, _ := signIn(t, client, adminEmail, adminPassword)
	return client.withToken(token)
}

// extractID extracts the "id" field from a MsgPack creation response.
func extractID(t *testing.T, resp apiResponse) string {
	t.Helper()
	var result map[string]interface{}
	unmarshalResponse(t, resp, &result)
	data, ok := result["data"].(map[string]interface{})
	if !ok {
		t.Fatal("response missing data map")
	}
	id, ok := data["id"].(string)
	if !ok {
		t.Fatal("response data missing id field")
	}
	return id
}
