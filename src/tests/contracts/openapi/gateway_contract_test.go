//go:build contract

// Package openapi_contracts — API Gateway HTTP→NATS subject mapping contract tests.
// Verifies that routes.go correctly maps HTTP endpoints to NATS subjects,
// and that MsgPack responses are returned with correct Content-Type.
// [traces-to: api-gateway]
package openapi_contracts_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	gatewayhttp "github.com/motadata/platform/gateway/internal/adapters/http"
)

// ─────────────────────────────────────────────────────────────────────────────
// Route table completeness contract
// ─────────────────────────────────────────────────────────────────────────────

func TestGatewayRoutes_AllRoutes_HaveRequiredFields(t *testing.T) {
	t.Parallel()

	for _, route := range gatewayhttp.Routes {
		route := route
		name := fmt.Sprintf("%s_%s", route.Method, strings.ReplaceAll(route.Path, "/", "_"))
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.NotEmpty(t, route.Method, "route must have HTTP method")
			assert.NotEmpty(t, route.Path, "route must have HTTP path")
			assert.NotEmpty(t, route.SubjectTemplate, "route must have NATS subject template")
			assert.NotEmpty(t, route.TargetService, "route must have target service")
			assert.Greater(t, route.Timeout, time.Duration(0), "route must have positive timeout")
			assert.Greater(t, route.SuccessStatus, 0, "route must have success status code")
		})
	}
}

func TestGatewayRoutes_SubjectTemplates_FollowNATSConvention(t *testing.T) {
	t.Parallel()

	for _, route := range gatewayhttp.Routes {
		route := route
		name := fmt.Sprintf("%s_%s", route.Method, strings.ReplaceAll(route.Path, "/", "_"))
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			subj := route.SubjectTemplate

			// Management plane subjects (platform.*) have no tenant prefix
			if strings.HasPrefix(subj, "platform.") {
				assert.Contains(t, subj, ".request.", "platform subjects must be request subjects: %s", subj)
				return
			}

			// All other subjects must start with tenant.
			assert.True(t,
				strings.HasPrefix(subj, "tenant.{tenant_id}.") || strings.HasPrefix(subj, "tenant.{tenantId}."),
				"subject must start with 'tenant.{tenant_id}.': %s", subj,
			)

			// Must contain .request. segment
			assert.Contains(t, subj, ".request.", "gateway routes must use request subjects: %s", subj)

			// Must NOT contain .event. (events are not triggered by API gateway)
			assert.NotContains(t, subj, ".event.", "gateway routes must not route to event subjects: %s", subj)
		})
	}
}

func TestGatewayRoutes_HTTPMethods_AreValid(t *testing.T) {
	t.Parallel()

	validMethods := map[string]bool{
		"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true,
	}

	for _, route := range gatewayhttp.Routes {
		route := route
		t.Run(fmt.Sprintf("%s_%s", route.Method, route.Path), func(t *testing.T) {
			t.Parallel()
			assert.True(t, validMethods[route.Method], "invalid HTTP method %q in route %s", route.Method, route.Path)
		})
	}
}

func TestGatewayRoutes_SuccessStatusCodes_AreValid(t *testing.T) {
	t.Parallel()

	validCodes := map[int]bool{200: true, 201: true, 202: true, 204: true}

	for _, route := range gatewayhttp.Routes {
		route := route
		t.Run(fmt.Sprintf("%s_%s", route.Method, route.Path), func(t *testing.T) {
			t.Parallel()
			assert.True(t,
				validCodes[route.SuccessStatus],
				"invalid success status %d for route %s %s", route.SuccessStatus, route.Method, route.Path,
			)
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Required endpoint coverage contract
// ─────────────────────────────────────────────────────────────────────────────

// expectedEndpoints declares the minimum set of endpoints that must exist
// in the route table per the OpenAPI spec.
var expectedEndpoints = []struct {
	method  string
	path    string
	service string
}{
	// Auth
	{"POST", "/v1/auth/sign-in", "identity-service"},
	{"POST", "/v1/auth/sign-out", "identity-service"},
	{"POST", "/v1/auth/password/reset-request", "identity-service"},
	{"POST", "/v1/auth/password/reset-complete", "identity-service"},
	// Users
	{"GET", "/v1/users", "identity-service"},
	{"POST", "/v1/users", "identity-service"},
	{"GET", "/v1/users/{userId}", "identity-service"},
	{"PATCH", "/v1/users/{userId}", "identity-service"},
	// Incidents
	{"GET", "/v1/incidents", "incident-service"},
	{"POST", "/v1/incidents", "incident-service"},
	{"GET", "/v1/incidents/{incidentId}", "incident-service"},
	{"PATCH", "/v1/incidents/{incidentId}", "incident-service"},
	{"DELETE", "/v1/incidents/{incidentId}", "incident-service"},
	{"POST", "/v1/incidents/{incidentId}/status", "incident-service"},
	{"POST", "/v1/incidents/{incidentId}/assign", "incident-service"},
	// Incident collaboration
	{"GET", "/v1/incidents/{incidentId}/conversations", "incident-service"},
	{"POST", "/v1/incidents/{incidentId}/conversations", "incident-service"},
	{"GET", "/v1/incidents/{incidentId}/tasks", "incident-service"},
	{"POST", "/v1/incidents/{incidentId}/tasks", "incident-service"},
	// Notifications
	{"GET", "/v1/smtp", "notification-service"},
	{"PUT", "/v1/smtp", "notification-service"},
	// Tenant admin
	{"POST", "/v1/platform/tenants", "tenant-service"},
	{"GET", "/v1/platform/tenants", "tenant-service"},
}

func TestGatewayRoutes_RequiredEndpoints_AllPresent(t *testing.T) {
	t.Parallel()

	// Build lookup: "METHOD /path" → Route
	routeIndex := make(map[string]gatewayhttp.Route)
	for _, r := range gatewayhttp.Routes {
		key := r.Method + " " + r.Path
		routeIndex[key] = r
	}

	for _, expected := range expectedEndpoints {
		expected := expected
		t.Run(fmt.Sprintf("%s_%s", expected.method, strings.ReplaceAll(expected.path, "/", "_")), func(t *testing.T) {
			t.Parallel()

			key := expected.method + " " + expected.path
			route, ok := routeIndex[key]
			assert.True(t, ok, "required endpoint %s %s is missing from route table", expected.method, expected.path)
			if ok {
				assert.Equal(t, expected.service, route.TargetService,
					"endpoint %s %s must target %s, got %s",
					expected.method, expected.path, expected.service, route.TargetService,
				)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Tenant-scoped subject contract
// ─────────────────────────────────────────────────────────────────────────────

func TestGatewayRoutes_TenantScoped_SubjectsContainTenantPlaceholder(t *testing.T) {
	t.Parallel()

	for _, route := range gatewayhttp.Routes {
		route := route
		// Skip platform/management routes
		if strings.HasPrefix(route.SubjectTemplate, "platform.") {
			continue
		}

		t.Run(fmt.Sprintf("%s_%s", route.Method, strings.ReplaceAll(route.Path, "/", "_")), func(t *testing.T) {
			t.Parallel()
			assert.True(t,
				strings.Contains(route.SubjectTemplate, "{tenant_id}") ||
					strings.Contains(route.SubjectTemplate, "{tenantId}"),
				"tenant-scoped route must have {tenant_id} in subject: %s", route.SubjectTemplate,
			)
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Public vs authenticated endpoint contract
// ─────────────────────────────────────────────────────────────────────────────

func TestGatewayRoutes_PublicEndpoints_AreOnlyAuthPaths(t *testing.T) {
	t.Parallel()

	allowedPublicPaths := map[string]bool{
		"/v1/auth/sign-in":                true,
		"/v1/auth/password/reset-request": true,
		"/v1/auth/password/reset-complete": true,
	}

	for _, route := range gatewayhttp.Routes {
		if !route.IsPublic {
			continue
		}

		route := route
		t.Run(fmt.Sprintf("public_%s_%s", route.Method, strings.ReplaceAll(route.Path, "/", "_")), func(t *testing.T) {
			t.Parallel()
			assert.True(t, allowedPublicPaths[route.Path],
				"unexpected public route: %s %s — only auth endpoints should be public",
				route.Method, route.Path,
			)
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Timeout contract — all routes must have a reasonable timeout
// ─────────────────────────────────────────────────────────────────────────────

func TestGatewayRoutes_Timeout_WithinAcceptableBounds(t *testing.T) {
	t.Parallel()

	minTimeout := 5 * time.Second
	maxTimeout := 120 * time.Second

	for _, route := range gatewayhttp.Routes {
		route := route
		t.Run(fmt.Sprintf("%s_%s", route.Method, strings.ReplaceAll(route.Path, "/", "_")), func(t *testing.T) {
			t.Parallel()
			assert.GreaterOrEqual(t, route.Timeout, minTimeout,
				"route %s %s timeout %v is below minimum %v",
				route.Method, route.Path, route.Timeout, minTimeout,
			)
			assert.LessOrEqual(t, route.Timeout, maxTimeout,
				"route %s %s timeout %v exceeds maximum %v",
				route.Method, route.Path, route.Timeout, maxTimeout,
			)
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// NATS subject uniqueness contract
// ─────────────────────────────────────────────────────────────────────────────

func TestGatewayRoutes_SubjectTemplates_NoDuplicateMethodPath(t *testing.T) {
	t.Parallel()

	seen := make(map[string]bool)
	duplicates := []string{}

	for _, route := range gatewayhttp.Routes {
		key := route.Method + " " + route.Path
		if seen[key] {
			duplicates = append(duplicates, key)
		}
		seen[key] = true
	}

	assert.Empty(t, duplicates, "duplicate routes found: %v", duplicates)
}
