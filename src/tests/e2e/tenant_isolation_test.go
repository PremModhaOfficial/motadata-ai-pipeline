//go:build e2e

package e2e

import (
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─────────────────────────────────────────────────────────────────────────────
// Multi-Tenant Isolation E2E Tests
//
// CRITICAL: Verifies that Tenant A data is completely invisible to Tenant B
// and vice versa. Tests use parallel operations to detect race conditions.
// [traces-to: EP-FND-08, EP-FND-09]
// ─────────────────────────────────────────────────────────────────────────────

func TestTenantIsolation_DataSeparation(t *testing.T) {
	tenantA := testTenantID()
	tenantB := testTenantIDB()

	clientA := newAPIClient(t, tenantA)
	clientB := newAPIClient(t, tenantB)
	authedA := ensureAuthedClient(t, clientA)
	authedB := ensureAuthedClientForTenant(t, clientB, tenantB)

	// Create identically-named resources in both tenants.
	sharedName := uniqueName("isolation-test")

	t.Run("create_users_in_both_tenants", func(t *testing.T) {
		emailA := uniqueEmail("iso-a")
		emailB := uniqueEmail("iso-b")

		respA := authedA.post(t, "/v1/users", map[string]interface{}{
			"email":      emailA,
			"password":   "TestPass123!",
			"first_name": sharedName,
			"last_name":  "TenantA",
		})
		requireStatus(t, respA, http.StatusCreated)
		userAID := extractID(t, respA)

		respB := authedB.post(t, "/v1/users", map[string]interface{}{
			"email":      emailB,
			"password":   "TestPass123!",
			"first_name": sharedName,
			"last_name":  "TenantB",
		})
		requireStatus(t, respB, http.StatusCreated)
		userBID := extractID(t, respB)

		// Tenant A cannot see Tenant B's user.
		t.Run("tenant_a_cannot_access_tenant_b_user", func(t *testing.T) {
			resp := authedA.get(t, "/v1/users/"+userBID)
			assert.True(t, resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden,
				"Tenant A should not see Tenant B user, got %d", resp.StatusCode)
		})

		// Tenant B cannot see Tenant A's user.
		t.Run("tenant_b_cannot_access_tenant_a_user", func(t *testing.T) {
			resp := authedB.get(t, "/v1/users/"+userAID)
			assert.True(t, resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden,
				"Tenant B should not see Tenant A user, got %d", resp.StatusCode)
		})
	})

	t.Run("list_users_only_returns_own_tenant_data", func(t *testing.T) {
		respA := authedA.get(t, "/v1/users")
		requireStatus(t, respA, http.StatusOK)

		respB := authedB.get(t, "/v1/users")
		requireStatus(t, respB, http.StatusOK)

		// Parse both results and verify no cross-tenant leakage.
		var resultA, resultB map[string]interface{}
		unmarshalResponse(t, respA, &resultA)
		unmarshalResponse(t, respB, &resultB)

		assertNoTenantLeakage(t, resultA, tenantB, "Tenant A user list")
		assertNoTenantLeakage(t, resultB, tenantA, "Tenant B user list")
	})
}

func TestTenantIsolation_Incidents(t *testing.T) {
	tenantA := testTenantID()
	tenantB := testTenantIDB()

	clientA := newAPIClient(t, tenantA)
	clientB := newAPIClient(t, tenantB)
	authedA := ensureAuthedClient(t, clientA)
	authedB := ensureAuthedClientForTenant(t, clientB, tenantB)

	// Create incidents in both tenants.
	respA := authedA.post(t, "/v1/incidents", map[string]interface{}{
		"subject":  uniqueName("iso-inc-a"),
		"priority": "high",
		"source":   "portal",
	})
	requireStatus(t, respA, http.StatusCreated)
	incidentAID := extractID(t, respA)

	respB := authedB.post(t, "/v1/incidents", map[string]interface{}{
		"subject":  uniqueName("iso-inc-b"),
		"priority": "medium",
		"source":   "portal",
	})
	requireStatus(t, respB, http.StatusCreated)
	incidentBID := extractID(t, respB)

	t.Run("tenant_a_cannot_access_tenant_b_incident", func(t *testing.T) {
		resp := authedA.get(t, "/v1/incidents/"+incidentBID)
		assert.True(t, resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden,
			"Tenant A should not see Tenant B incident, got %d", resp.StatusCode)
	})

	t.Run("tenant_b_cannot_access_tenant_a_incident", func(t *testing.T) {
		resp := authedB.get(t, "/v1/incidents/"+incidentAID)
		assert.True(t, resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden,
			"Tenant B should not see Tenant A incident, got %d", resp.StatusCode)
	})

	t.Run("list_incidents_scoped_to_tenant", func(t *testing.T) {
		respA := authedA.get(t, "/v1/incidents")
		requireStatus(t, respA, http.StatusOK)

		var resultA map[string]interface{}
		unmarshalResponse(t, respA, &resultA)
		assertNoTenantLeakage(t, resultA, tenantB, "Tenant A incidents list")
	})
}

func TestTenantIsolation_Roles(t *testing.T) {
	tenantA := testTenantID()
	tenantB := testTenantIDB()

	clientA := newAPIClient(t, tenantA)
	clientB := newAPIClient(t, tenantB)
	authedA := ensureAuthedClient(t, clientA)
	authedB := ensureAuthedClientForTenant(t, clientB, tenantB)

	// Same role name in both tenants — must be isolated.
	roleName := uniqueName("iso-role")

	respA := authedA.post(t, "/v1/roles", map[string]interface{}{"name": roleName, "description": "TenantA"})
	requireStatus(t, respA, http.StatusCreated)
	roleAID := extractID(t, respA)

	respB := authedB.post(t, "/v1/roles", map[string]interface{}{"name": roleName, "description": "TenantB"})
	requireStatus(t, respB, http.StatusCreated)

	t.Run("tenant_b_cannot_access_tenant_a_role", func(t *testing.T) {
		resp := authedB.get(t, "/v1/roles/"+roleAID)
		assert.True(t, resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden)
	})
}

func TestTenantIsolation_ConcurrentOperations(t *testing.T) {
	tenantA := testTenantID()
	tenantB := testTenantIDB()

	clientA := newAPIClient(t, tenantA)
	clientB := newAPIClient(t, tenantB)
	authedA := ensureAuthedClient(t, clientA)
	authedB := ensureAuthedClientForTenant(t, clientB, tenantB)

	// Run operations in both tenants concurrently to detect race conditions.
	var wg sync.WaitGroup
	errorsA := make(chan error, 10)
	errorsB := make(chan error, 10)

	iterations := 5
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			resp := authedA.post(t, "/v1/incidents", map[string]interface{}{
				"subject":  uniqueName("concurrent-a"),
				"priority": "low",
				"source":   "portal",
			})
			if resp.StatusCode != http.StatusCreated {
				errorsA <- assert.AnError
			}
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			resp := authedB.post(t, "/v1/incidents", map[string]interface{}{
				"subject":  uniqueName("concurrent-b"),
				"priority": "low",
				"source":   "portal",
			})
			if resp.StatusCode != http.StatusCreated {
				errorsB <- assert.AnError
			}
		}
	}()

	wg.Wait()
	close(errorsA)
	close(errorsB)

	for err := range errorsA {
		require.NoError(t, err, "Tenant A concurrent operation failed")
	}
	for err := range errorsB {
		require.NoError(t, err, "Tenant B concurrent operation failed")
	}

	// Verify each tenant sees only its own data.
	respA := authedA.get(t, "/v1/incidents")
	requireStatus(t, respA, http.StatusOK)
	var resultA map[string]interface{}
	unmarshalResponse(t, respA, &resultA)
	assertNoTenantLeakage(t, resultA, tenantB, "Tenant A after concurrent ops")
}

func TestTenantIsolation_CrossTenantAuth(t *testing.T) {
	tenantA := testTenantID()
	tenantB := testTenantIDB()

	clientA := newAPIClient(t, tenantA)
	authedA := ensureAuthedClient(t, clientA)

	// Tenant A's token should not work when targeting Tenant B's resources.
	// Create a client that uses Tenant A's token but Tenant B's tenant ID.
	crossClient := &apiClient{
		baseURL:  cfg.GatewayURL,
		tenantID: tenantB,
		token:    authedA.token,
		http:     authedA.http,
	}

	t.Run("cross_tenant_token_rejected", func(t *testing.T) {
		resp := crossClient.get(t, "/v1/users")
		// The gateway should reject this because the JWT tenant_id does not
		// match the X-Tenant-Id header.
		assert.True(t, resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized,
			"cross-tenant token should be rejected, got %d", resp.StatusCode)
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Helpers for tenant isolation verification.
// ─────────────────────────────────────────────────────────────────────────────

// ensureAuthedClientForTenant creates an authed client for a specific tenant.
// Falls back to the same admin sign-in with the given tenant context.
func ensureAuthedClientForTenant(t *testing.T, client *apiClient, tenantID string) *apiClient {
	t.Helper()
	if token := envOrDefault("E2E_ADMIN_TOKEN_B", ""); token != "" {
		return client.withToken(token)
	}
	adminEmail := envOrDefault("E2E_ADMIN_EMAIL_B", "admin@testcorpb.example.com")
	adminPassword := envOrDefault("E2E_ADMIN_PASSWORD_B", "Admin123!")
	token, _ := signIn(t, client, adminEmail, adminPassword)
	return client.withToken(token)
}

// assertNoTenantLeakage checks that a response body does not contain
// references to the other tenant's ID. This is a heuristic check.
func assertNoTenantLeakage(t *testing.T, result map[string]interface{}, otherTenantID, context string) {
	t.Helper()
	// Check if the result contains a "data" field that is a list.
	data, ok := result["data"]
	if !ok {
		return
	}
	items, ok := data.([]interface{})
	if !ok {
		return
	}
	for _, item := range items {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if tid, ok := m["tenant_id"].(string); ok {
			assert.NotEqual(t, otherTenantID, tid,
				"%s: found other tenant's data in response", context)
		}
	}
}

