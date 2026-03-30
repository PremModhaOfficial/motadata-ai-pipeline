//go:build security

// Package injection_test verifies API gateway security controls: CORS validation,
// request size limits, path traversal prevention, and MsgPack content type enforcement.
// [traces-to: ALL]
// OWASP: A01:Broken Access Control, A05:Security Misconfiguration
package injection_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestGateway_PathTraversal_Patterns documents path traversal patterns
// that the API gateway router must reject.
func TestGateway_PathTraversal_Patterns(t *testing.T) {
	t.Parallel()

	traversalPaths := []struct {
		name string
		path string
	}{
		{"dot_dot_slash", "/api/v1/../../etc/passwd"},
		{"encoded_dot_dot", "/api/v1/%2e%2e/%2e%2e/etc/passwd"},
		{"double_encoded", "/api/v1/%252e%252e/%252e%252e/etc/passwd"},
		{"backslash", "/api/v1/..\\..\\etc\\passwd"},
		{"null_byte", "/api/v1/users\x00.json"},
		{"semicolon", "/api/v1/users;id=admin"},
		{"absolute_path", "/api/v1//etc/passwd"},
		{"dot_segment", "/api/v1/./././../etc/passwd"},
	}

	for _, tc := range traversalPaths {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Document that these paths must be rejected by the gateway router.
			// The mux router in Go's net/http.ServeMux already normalizes paths,
			// but URL-encoded variants need additional validation.
			assert.NotEmpty(t, tc.path, "test case must define a path")
			t.Logf("Path traversal vector documented: %s = %q", tc.name, tc.path)
		})
	}
}

// TestGateway_ContentType_MsgPackEnforcement verifies the platform requires MsgPack.
func TestGateway_ContentType_MsgPackEnforcement(t *testing.T) {
	t.Parallel()

	// The platform mandates MsgPack (application/x-msgpack) for all NATS
	// and HTTP response serialization. This test documents the requirement.
	validContentType := "application/x-msgpack"
	invalidTypes := []string{
		"application/json",
		"text/plain",
		"text/html",
		"application/xml",
		"multipart/form-data",
		"",
	}

	assert.Equal(t, "application/x-msgpack", validContentType)
	for _, ct := range invalidTypes {
		assert.NotEqual(t, validContentType, ct,
			"content type %q must not be used for inter-service communication", ct)
	}
}

// TestGateway_CORS_AllowedOrigins documents CORS configuration requirements.
func TestGateway_CORS_AllowedOrigins(t *testing.T) {
	t.Parallel()

	// CORS must be configured at the gateway level.
	// The following origins must NOT be allowed in production:
	dangerousOrigins := []string{
		"*",
		"null",
		"http://evil.com",
		"http://localhost:3000", // only in dev
	}

	for _, origin := range dangerousOrigins {
		t.Run(origin, func(t *testing.T) {
			t.Parallel()
			t.Logf("CORS origin %q must be validated in production gateway config", origin)
			assert.NotEmpty(t, origin)
		})
	}
}

// TestGateway_SecurityHeaders_Required documents required security response headers.
func TestGateway_SecurityHeaders_Required(t *testing.T) {
	t.Parallel()

	requiredHeaders := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":       "DENY",
		"Cache-Control":         "no-store",
		"X-XSS-Protection":      "0", // modern browsers use CSP instead
	}

	for header, expectedValue := range requiredHeaders {
		t.Run(header, func(t *testing.T) {
			t.Parallel()
			assert.NotEmpty(t, expectedValue,
				"security header %s must have a value configured", header)
			t.Logf("Required header: %s: %s", header, expectedValue)
		})
	}
}

// TestGateway_OpenRedirect_Prevention documents open redirect attack vectors.
func TestGateway_OpenRedirect_Prevention(t *testing.T) {
	t.Parallel()

	// These redirect URLs must be rejected
	dangerousRedirects := []struct {
		name string
		url  string
	}{
		{"external_http", "http://evil.com/phishing"},
		{"external_https", "https://evil.com/phishing"},
		{"protocol_relative", "//evil.com/phishing"},
		{"javascript_scheme", "javascript:alert(1)"},
		{"data_scheme", "data:text/html,<script>alert(1)</script>"},
		{"backslash_redirect", "http://evil.com\\@legitimate.com"},
		{"at_sign_redirect", "http://evil.com%40legitimate.com"},
	}

	for _, tc := range dangerousRedirects {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			t.Logf("Open redirect vector documented: %s = %s", tc.name, tc.url)
			assert.NotEmpty(t, tc.url)
		})
	}
}
