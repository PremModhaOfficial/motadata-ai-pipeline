// Package auth — mutation-kill tests for JWT validation and OPA authorization.
// [traces-to: ALL]
package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// NewJWTValidator — option application mutations
// ---------------------------------------------------------------------------

// TestNewJWTValidator_MutationKill_DevModeSkipsURLCheck kills devMode guard removal mutant.
// Kills: mutant that requires JWKS URL even in dev mode.
func TestNewJWTValidator_MutationKill_DevModeSkipsURLCheck(t *testing.T) {
	t.Parallel()
	// Dev mode with no JWKS URL must succeed
	v, err := NewJWTValidator(context.Background(), WithDevMode(true))
	if err != nil {
		t.Fatalf("dev mode without JWKS URL must succeed, got: %v", err)
	}
	if !v.devMode {
		t.Error("devMode must be true (kills WithDevMode application mutant)")
	}
}

// TestNewJWTValidator_MutationKill_ProductionRequiresURL kills !devMode guard mutant.
// Kills: mutant that removes the !devMode condition in the URL check.
func TestNewJWTValidator_MutationKill_ProductionRequiresURL(t *testing.T) {
	t.Parallel()
	// Production mode (devMode=false, no URL) must fail
	_, err := NewJWTValidator(context.Background(), WithDevMode(false))
	if err == nil {
		t.Error("production mode without JWKS URL must return error")
	}
	// Production mode with URL must succeed
	_, err = NewJWTValidator(context.Background(),
		WithDevMode(false),
		WithJWKSURL("https://example.com/.well-known/jwks.json"),
	)
	if err != nil {
		t.Errorf("production mode with JWKS URL must succeed, got: %v", err)
	}
}

// TestNewJWTValidator_MutationKill_CacheTTLDefault kills cacheTTL initialization mutant.
func TestNewJWTValidator_MutationKill_CacheTTLDefault(t *testing.T) {
	t.Parallel()
	v, err := NewJWTValidator(context.Background(),
		WithJWKSURL("https://example.com/.well-known/jwks.json"),
	)
	if err != nil {
		t.Fatalf("NewJWTValidator error: %v", err)
	}
	if v.cacheTTL <= 0 {
		t.Errorf("cacheTTL must be positive, got %v", v.cacheTTL)
	}
}

// ---------------------------------------------------------------------------
// Validate — dev mode path mutations
// ---------------------------------------------------------------------------

// TestValidate_MutationKill_DevModeReturnsNonNilClaims kills nil-return mutant.
func TestValidate_MutationKill_DevModeReturnsNonNilClaims(t *testing.T) {
	t.Parallel()
	v, _ := NewJWTValidator(context.Background(), WithDevMode(true))
	claims, err := v.Validate(context.Background(), "any-token-here")
	if err != nil {
		t.Fatalf("dev mode Validate must not error, got: %v", err)
	}
	if claims == nil {
		t.Fatal("dev mode Validate must return non-nil claims")
	}
	// Default dev claims must have non-empty TenantID
	if claims.TenantID == "" {
		t.Error("dev mode claims must have non-empty TenantID")
	}
	if claims.UserID == "" {
		t.Error("dev mode claims must have non-empty UserID")
	}
}

// TestValidate_MutationKill_DevModeExtractsTenantFromToken verifies token parsing path.
// Kills: mutant removing the c.TenantID != "" check before using parsed claims.
func TestValidate_MutationKill_DevModeExtractsTenantFromToken(t *testing.T) {
	t.Parallel()
	// Token with specific tenant_id — dev mode should extract it
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(
		`{"sub":"u-1","tenant_id":"specific-tenant-99","email":"x@y.com"}`,
	))
	token := header + "." + payload + "."

	v, _ := NewJWTValidator(context.Background(), WithDevMode(true))
	claims, err := v.Validate(context.Background(), token)
	if err != nil {
		t.Fatalf("dev mode Validate error: %v", err)
	}
	if claims.TenantID != "specific-tenant-99" {
		t.Errorf("TenantID = %q, want %q (kills TenantID fallback mutant)",
			claims.TenantID, "specific-tenant-99")
	}
}

// TestValidate_MutationKill_DevModeFallsBackToDefaultWhenNoTenantID verifies fallback.
// Kills: mutant that doesn't fall back to default dev claims when TenantID is empty.
func TestValidate_MutationKill_DevModeFallsBackToDefaultWhenNoTenantID(t *testing.T) {
	t.Parallel()
	// Token without tenant_id — dev mode must fall back to default claims
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(
		`{"sub":"u-1","email":"x@y.com"}`, // no tenant_id
	))
	token := header + "." + payload + "."

	v, _ := NewJWTValidator(context.Background(), WithDevMode(true))
	claims, err := v.Validate(context.Background(), token)
	if err != nil {
		t.Fatalf("dev mode Validate must not error on missing tenant_id: %v", err)
	}
	if claims == nil {
		t.Fatal("claims must not be nil")
	}
	if claims.TenantID == "" {
		t.Error("dev mode must fall back to default tenant when token has no tenant_id")
	}
}

// ---------------------------------------------------------------------------
// mapClaimsToClaims — field priority mutations
// ---------------------------------------------------------------------------

// TestMapClaimsToClaims_MutationKill_CustomTenantIDTakesPriority kills field order mutant.
// Kills: mutant swapping custom:tenant_id and tenant_id check order.
func TestMapClaimsToClaims_MutationKill_CustomTenantIDTakesPriority(t *testing.T) {
	t.Parallel()
	// When both custom:tenant_id and tenant_id present, custom: should win
	mc := map[string]interface{}{
		"sub":              "sub-1",
		"custom:tenant_id": "cognito-tenant",
		"tenant_id":        "platform-tenant",
	}
	claims := mapClaimsToClaims(mc)
	if claims.TenantID != "cognito-tenant" {
		t.Errorf("TenantID = %q, want cognito-tenant (custom: must take priority)", claims.TenantID)
	}
}

// TestMapClaimsToClaims_MutationKill_FallbackTenantID kills else-branch removal mutant.
func TestMapClaimsToClaims_MutationKill_FallbackTenantID(t *testing.T) {
	t.Parallel()
	// Only platform-style tenant_id (no custom: prefix)
	mc := map[string]interface{}{
		"sub":       "sub-2",
		"tenant_id": "platform-tenant-2",
	}
	claims := mapClaimsToClaims(mc)
	if claims.TenantID != "platform-tenant-2" {
		t.Errorf("TenantID = %q, want platform-tenant-2 (kills fallback removal mutant)", claims.TenantID)
	}
}

// TestMapClaimsToClaims_MutationKill_UserIDOverridesSub kills user_id priority mutant.
// Kills: mutant where user_id doesn't override sub for UserID field.
func TestMapClaimsToClaims_MutationKill_UserIDOverridesSub(t *testing.T) {
	t.Parallel()
	mc := map[string]interface{}{
		"sub":     "cognito-sub",
		"user_id": "platform-uid",
	}
	claims := mapClaimsToClaims(mc)
	if claims.Sub != "cognito-sub" {
		t.Errorf("Sub must retain cognito sub, got %q", claims.Sub)
	}
	if claims.UserID != "platform-uid" {
		t.Errorf("UserID must be overridden by user_id claim, got %q (kills user_id override mutant)", claims.UserID)
	}
}

// TestMapClaimsToClaims_MutationKill_RolesExtracted kills roles extraction mutant.
func TestMapClaimsToClaims_MutationKill_RolesExtracted(t *testing.T) {
	t.Parallel()
	mc := map[string]interface{}{
		"sub":          "sub-1",
		"custom:roles": []interface{}{"admin", "agent"},
	}
	claims := mapClaimsToClaims(mc)
	if len(claims.Roles) != 2 {
		t.Errorf("Roles len = %d, want 2 (kills roles extraction mutant)", len(claims.Roles))
	}
	if claims.Roles[0] != "admin" {
		t.Errorf("Roles[0] = %q, want admin", claims.Roles[0])
	}
}

// ---------------------------------------------------------------------------
// JWKS refreshKeys — HTTP status check mutations
// ---------------------------------------------------------------------------

// TestRefreshKeys_MutationKill_NonOKStatusReturnsError kills != 200 check mutant.
func TestRefreshKeys_MutationKill_NonOKStatusReturnsError(t *testing.T) {
	t.Parallel()
	statuses := []int{400, 401, 403, 404, 500, 503}
	for _, status := range statuses {
		status := status
		t.Run("", func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
			}))
			t.Cleanup(server.Close)
			v, _ := NewJWTValidator(context.Background(),
				WithJWKSURL(server.URL),
				WithIssuer("test"),
			)
			err := v.refreshKeys(context.Background())
			if err == nil {
				t.Errorf("HTTP status %d must cause refreshKeys to return error", status)
			}
		})
	}
}

// TestRefreshKeys_MutationKill_FiltersNonRSAKeys kills kty != RSA check mutant.
func TestRefreshKeys_MutationKill_FiltersNonRSAKeys(t *testing.T) {
	t.Parallel()
	// JWKS response with EC key (non-RSA) — must be filtered out, not cause panic
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"keys": []map[string]interface{}{
				{"kid": "k1", "kty": "EC", "use": "sig"}, // not RSA
				{"kid": "k2", "kty": "RSA", "use": "enc"}, // not sig
				{"kid": "k3", "kty": "RSA", "use": "sig", "n": "AAAA", "e": "AQAB"},
			},
		})
	}))
	t.Cleanup(server.Close)

	v, _ := NewJWTValidator(context.Background(),
		WithJWKSURL(server.URL),
		WithIssuer("test"),
	)
	// refreshKeys must not panic even with malformed/non-RSA keys
	_ = v.refreshKeys(context.Background())
	// After refresh, EC and enc keys must not be in the cache
	v.mu.RLock()
	defer v.mu.RUnlock()
	if _, ok := v.keys["k1"]; ok {
		t.Error("EC key must be filtered out (kty != RSA)")
	}
	if _, ok := v.keys["k2"]; ok {
		t.Error("enc key must be filtered out (use != sig)")
	}
}

// ---------------------------------------------------------------------------
// getKey — cache expiry mutations
// ---------------------------------------------------------------------------

// TestGetKey_MutationKill_CacheExpiry kills time.Now().Before(keysExp) mutant.
// Verifies expired cache triggers a new JWKS fetch.
func TestGetKey_MutationKill_CacheExpiry(t *testing.T) {
	t.Parallel()
	fetchCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fetchCount++
		json.NewEncoder(w).Encode(map[string]interface{}{
			"keys": []map[string]interface{}{},
		})
	}))
	t.Cleanup(server.Close)

	v, _ := NewJWTValidator(context.Background(),
		WithJWKSURL(server.URL),
		WithIssuer("test"),
	)

	// Set cache as already expired
	v.mu.Lock()
	v.keysExp = time.Time{} // zero time = already expired
	v.mu.Unlock()

	// Requesting a key must trigger a refresh fetch
	_, _ = v.getKey(context.Background(), "unknown-kid")
	if fetchCount == 0 {
		t.Error("expired cache must trigger JWKS refresh (kills cache-expiry check mutant)")
	}
}
