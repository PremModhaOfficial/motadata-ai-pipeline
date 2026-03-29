//go:build e2e

package e2e

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"
)

// ─────────────────────────────────────────────────────────────────────────────
// HTTP client wrapper with auth and MsgPack support.
// ─────────────────────────────────────────────────────────────────────────────

// apiClient wraps an HTTP client with tenant context and optional auth token.
type apiClient struct {
	baseURL  string
	tenantID string
	token    string
	http     *http.Client
}

// newAPIClient creates a client targeting the gateway for a specific tenant.
func newAPIClient(t *testing.T, tenantID string) *apiClient {
	t.Helper()
	return &apiClient{
		baseURL:  cfg.GatewayURL,
		tenantID: tenantID,
		http:     &http.Client{Timeout: 30 * time.Second},
	}
}

// withToken returns a copy of the client with the given auth token set.
func (c *apiClient) withToken(token string) *apiClient {
	return &apiClient{
		baseURL:  c.baseURL,
		tenantID: c.tenantID,
		token:    token,
		http:     c.http,
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Request helpers — all payloads are MsgPack.
// ─────────────────────────────────────────────────────────────────────────────

// apiResponse holds the raw HTTP response data for assertions.
type apiResponse struct {
	StatusCode int
	Body       []byte
	Headers    http.Header
}

// doRequest performs an HTTP request with MsgPack body and returns the response.
func (c *apiClient) doRequest(t *testing.T, method, path string, payload interface{}) apiResponse {
	t.Helper()

	var body io.Reader
	if payload != nil {
		data, err := msgpack.Marshal(payload)
		require.NoError(t, err, "marshal request payload")
		body = bytes.NewReader(data)
	}

	url := c.baseURL + path
	req, err := http.NewRequest(method, url, body)
	require.NoError(t, err, "build request")

	if payload != nil {
		req.Header.Set("Content-Type", "application/x-msgpack")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	// Public endpoints use X-Tenant-Id header for tenant resolution.
	if c.tenantID != "" {
		req.Header.Set("X-Tenant-Id", c.tenantID)
	}
	req.Header.Set("X-Request-Id", uuid.New().String())

	resp, err := c.http.Do(req)
	require.NoError(t, err, "execute request %s %s", method, path)
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err, "read response body")

	return apiResponse{
		StatusCode: resp.StatusCode,
		Body:       respBody,
		Headers:    resp.Header,
	}
}

// post sends a POST request and returns the response.
func (c *apiClient) post(t *testing.T, path string, payload interface{}) apiResponse {
	t.Helper()
	return c.doRequest(t, http.MethodPost, path, payload)
}

// get sends a GET request and returns the response.
func (c *apiClient) get(t *testing.T, path string) apiResponse {
	t.Helper()
	return c.doRequest(t, http.MethodGet, path, nil)
}

// patch sends a PATCH request and returns the response.
func (c *apiClient) patch(t *testing.T, path string, payload interface{}) apiResponse {
	t.Helper()
	return c.doRequest(t, http.MethodPatch, path, payload)
}

// put sends a PUT request and returns the response.
func (c *apiClient) put(t *testing.T, path string, payload interface{}) apiResponse {
	t.Helper()
	return c.doRequest(t, http.MethodPut, path, payload)
}

// del sends a DELETE request and returns the response.
func (c *apiClient) del(t *testing.T, path string) apiResponse {
	t.Helper()
	return c.doRequest(t, http.MethodDelete, path, nil)
}

// ─────────────────────────────────────────────────────────────────────────────
// Response parsing helpers.
// ─────────────────────────────────────────────────────────────────────────────

// unmarshalResponse decodes a MsgPack response body into the target struct.
func unmarshalResponse(t *testing.T, resp apiResponse, dst interface{}) {
	t.Helper()
	require.NotEmpty(t, resp.Body, "response body should not be empty")
	err := msgpack.Unmarshal(resp.Body, dst)
	require.NoError(t, err, "unmarshal MsgPack response")
}

// successEnvelope is the standard response envelope for success responses.
type successEnvelope struct {
	Success bool        `msgpack:"success"`
	Data    interface{} `msgpack:"data"`
}

// errorEnvelope is the standard response envelope for error responses.
type errorEnvelope struct {
	Success bool `msgpack:"success"`
	Error   struct {
		Code    string `msgpack:"code"`
		Message string `msgpack:"message"`
	} `msgpack:"error"`
}

// requireStatus asserts the HTTP status code matches expected.
func requireStatus(t *testing.T, resp apiResponse, expected int) {
	t.Helper()
	require.Equal(t, expected, resp.StatusCode,
		"expected HTTP %d, got %d; body: %s", expected, resp.StatusCode, string(resp.Body))
}

// requireErrorCode asserts the response is an error with the given code.
func requireErrorCode(t *testing.T, resp apiResponse, code string) {
	t.Helper()
	var env errorEnvelope
	unmarshalResponse(t, resp, &env)
	require.Equal(t, code, env.Error.Code,
		"expected error code %q, got %q", code, env.Error.Code)
}

// ─────────────────────────────────────────────────────────────────────────────
// Polling helper for eventual consistency.
// ─────────────────────────────────────────────────────────────────────────────

// pollUntil retries fn every interval until it returns true or timeout expires.
func pollUntil(t *testing.T, timeout, interval time.Duration, fn func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(interval)
	}
	t.Fatal("pollUntil: condition not met within timeout")
}

// ─────────────────────────────────────────────────────────────────────────────
// Unique name generators to ensure test idempotency.
// ─────────────────────────────────────────────────────────────────────────────

// uniqueEmail generates a unique email for test isolation.
func uniqueEmail(prefix string) string {
	return fmt.Sprintf("%s+%s@e2e-test.example.com", prefix, uuid.New().String()[:8])
}

// uniqueName generates a unique name for test resources.
func uniqueName(prefix string) string {
	return fmt.Sprintf("%s-%s", prefix, uuid.New().String()[:8])
}

// ─────────────────────────────────────────────────────────────────────────────
// Auth helper — sign in and return token.
// ─────────────────────────────────────────────────────────────────────────────

// signIn performs a sign-in and returns the session token.
// Returns the token string and the full response data.
func signIn(t *testing.T, client *apiClient, email, password string) (string, map[string]interface{}) {
	t.Helper()
	resp := client.post(t, "/v1/auth/sign-in", map[string]interface{}{
		"email":    email,
		"password": password,
	})
	requireStatus(t, resp, http.StatusOK)

	var result map[string]interface{}
	unmarshalResponse(t, resp, &result)

	// Extract token from response data.
	data, ok := result["data"].(map[string]interface{})
	if !ok {
		t.Fatal("sign-in response missing data field")
	}
	token, ok := data["session_token"].(string)
	if !ok {
		t.Fatal("sign-in response missing session_token")
	}
	return token, result
}
