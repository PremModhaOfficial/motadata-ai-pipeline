// [traces-to: ALL]
package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewJWTValidator(t *testing.T) {
	v, err := NewJWTValidator(context.Background(),
		WithJWKSURL("https://cognito.example.com/.well-known/jwks.json"),
		WithIssuer("https://cognito-idp.us-east-1.amazonaws.com/pool1"),
		WithDevMode(false),
	)
	if err != nil {
		t.Fatalf("NewJWTValidator() error: %v", err)
	}
	if v.jwksURL != "https://cognito.example.com/.well-known/jwks.json" {
		t.Errorf("jwksURL = %q", v.jwksURL)
	}
	if v.issuer != "https://cognito-idp.us-east-1.amazonaws.com/pool1" {
		t.Errorf("issuer = %q", v.issuer)
	}
}

func TestValidate_DevMode(t *testing.T) {
	v, _ := NewJWTValidator(context.Background(), WithDevMode(true))
	claims, err := v.Validate(context.Background(), "any-token")
	if err != nil {
		t.Fatalf("Validate() error: %v", err)
	}
	if claims.TenantID == "" {
		t.Error("dev mode should return non-empty TenantID")
	}
	if claims.UserID == "" {
		t.Error("dev mode should return non-empty UserID")
	}
}

func TestValidate_DevModeWithRealToken(t *testing.T) {
	// Build a minimal unsigned JWT with custom claims
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"user-123","tenant_id":"tid-456","email":"test@test.com"}`))
	token := header + "." + payload + "."

	v, _ := NewJWTValidator(context.Background(), WithDevMode(true))
	claims, err := v.Validate(context.Background(), token)
	if err != nil {
		t.Fatalf("Validate() error: %v", err)
	}
	if claims.Sub != "user-123" {
		t.Errorf("Sub = %q, want user-123", claims.Sub)
	}
	if claims.TenantID != "tid-456" {
		t.Errorf("TenantID = %q, want tid-456", claims.TenantID)
	}
}

func TestNewJWTValidator_RequiresJWKSURL(t *testing.T) {
	_, err := NewJWTValidator(context.Background())
	if err == nil {
		t.Error("expected error when JWKS URL is missing and dev mode is disabled")
	}
}

func TestValidate_InvalidToken(t *testing.T) {
	// Use a test JWKS server that returns valid JWKS format
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"keys": []map[string]interface{}{},
		})
	}))
	defer server.Close()

	v, err := NewJWTValidator(context.Background(),
		WithJWKSURL(server.URL),
		WithIssuer("test-issuer"),
	)
	if err != nil {
		t.Fatalf("NewJWTValidator() error: %v", err)
	}
	_, err = v.Validate(context.Background(), "not-a-jwt")
	if err == nil {
		t.Error("expected error for invalid token")
	}
}

func TestMapClaimsToClaims(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]interface{}
		wantSub  string
		wantTID  string
		wantUID  string
	}{
		{
			name:    "cognito style",
			input:   map[string]interface{}{"sub": "sub-1", "custom:tenant_id": "tid-1", "email": "a@b.com"},
			wantSub: "sub-1",
			wantTID: "tid-1",
			wantUID: "sub-1",
		},
		{
			name:    "platform style",
			input:   map[string]interface{}{"sub": "sub-2", "tenant_id": "tid-2", "user_id": "uid-2"},
			wantSub: "sub-2",
			wantTID: "tid-2",
			wantUID: "uid-2",
		},
		{
			name:    "empty",
			input:   map[string]interface{}{},
			wantSub: "",
			wantTID: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Convert to jwt.MapClaims type
			mc := make(map[string]interface{})
			for k, v := range tt.input {
				mc[k] = v
			}
			// Use the internal function via exported Validate in dev mode
			// or test mapClaimsToClaims directly
			claims := mapClaimsToClaims(mc)
			if claims.Sub != tt.wantSub {
				t.Errorf("Sub = %q, want %q", claims.Sub, tt.wantSub)
			}
			if claims.TenantID != tt.wantTID {
				t.Errorf("TenantID = %q, want %q", claims.TenantID, tt.wantTID)
			}
		})
	}
}

func TestOPAClient_Authorize(t *testing.T) {
	// Mock OPA server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		ct := r.Header.Get("Content-Type")
		if !strings.Contains(ct, "application/json") {
			t.Errorf("Content-Type = %q, want application/json", ct)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"result": map[string]interface{}{"allow": true},
		})
	}))
	defer server.Close()

	client := NewOPAClient(server.URL)
	allowed, err := client.Authorize(context.Background(), &AuthzInput{
		TenantID: "tid-1",
		UserID:   "uid-1",
		Action:   "read",
		Resource: "incidents",
	})
	if err != nil {
		t.Fatalf("Authorize() error: %v", err)
	}
	if !allowed {
		t.Error("expected allowed=true")
	}
}

func TestOPAClient_AuthorizeDenied(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"result": map[string]interface{}{"allow": false},
		})
	}))
	defer server.Close()

	client := NewOPAClient(server.URL)
	allowed, err := client.Authorize(context.Background(), &AuthzInput{
		TenantID: "tid-1",
		UserID:   "uid-1",
		Action:   "delete",
		Resource: "users",
	})
	if err != nil {
		t.Fatalf("Authorize() error: %v", err)
	}
	if allowed {
		t.Error("expected allowed=false")
	}
}

func TestOPAClient_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewOPAClient(server.URL)
	_, err := client.Authorize(context.Background(), &AuthzInput{})
	if err == nil {
		t.Error("expected error for 500 response")
	}
}
