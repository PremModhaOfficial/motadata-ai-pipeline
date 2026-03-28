// Package auth tests.
// [traces-to: SDK]
package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthorize_Allowed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/data/authz/allow", r.URL.Path)
		resp := map[string]interface{}{
			"result": map[string]interface{}{
				"allow": true,
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	a := NewAuthorizer(server.URL)
	rc := &natspkg.RequestContext{
		TenantID: "t-1",
		UserID:   "u-1",
		Roles:    []string{"admin"},
	}
	err := a.Authorize(context.Background(), rc, "incidents", "create")
	require.NoError(t, err)
}

func TestAuthorize_Denied(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		resp := map[string]interface{}{
			"result": map[string]interface{}{
				"allow": false,
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	a := NewAuthorizer(server.URL)
	rc := &natspkg.RequestContext{
		TenantID: "t-1",
		UserID:   "u-1",
		Roles:    []string{"viewer"},
	}
	err := a.Authorize(context.Background(), rc, "incidents", "delete")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "access denied")
}

func TestAuthorize_NilContext(t *testing.T) {
	a := NewAuthorizer("http://localhost:8181")
	err := a.Authorize(context.Background(), nil, "incidents", "read")
	assert.Error(t, err)
}

func TestNewAuthorizer(t *testing.T) {
	a := NewAuthorizer("http://opa:8181")
	assert.NotNil(t, a)
	assert.Equal(t, "http://opa:8181", a.opaURL)
}
