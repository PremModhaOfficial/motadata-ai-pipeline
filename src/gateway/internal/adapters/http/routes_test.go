// Package http provides tests for the route table.
// [traces-to: api-gateway]
package http

import (
	"strings"
	"testing"
)

func TestRoutes_NotEmpty(t *testing.T) {
	if len(Routes) == 0 {
		t.Fatal("expected non-empty route table")
	}
}

func TestRoutes_AllHaveMethod(t *testing.T) {
	validMethods := map[string]bool{
		"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true,
	}
	for i, r := range Routes {
		if !validMethods[r.Method] {
			t.Errorf("route %d (%s %s): invalid method %q", i, r.Method, r.Path, r.Method)
		}
	}
}

func TestRoutes_AllHavePath(t *testing.T) {
	for i, r := range Routes {
		if r.Path == "" {
			t.Errorf("route %d: empty path", i)
		}
		if !strings.HasPrefix(r.Path, "/v1/") {
			t.Errorf("route %d (%s): path %q does not start with /v1/", i, r.Method, r.Path)
		}
	}
}

func TestRoutes_AllHaveSubjectTemplate(t *testing.T) {
	for i, r := range Routes {
		if r.SubjectTemplate == "" {
			t.Errorf("route %d (%s %s): empty subject template", i, r.Method, r.Path)
		}
	}
}

func TestRoutes_AllHaveTargetService(t *testing.T) {
	for i, r := range Routes {
		if r.TargetService == "" {
			t.Errorf("route %d (%s %s): empty target service", i, r.Method, r.Path)
		}
	}
}

func TestRoutes_AllHaveTimeout(t *testing.T) {
	for i, r := range Routes {
		if r.Timeout <= 0 {
			t.Errorf("route %d (%s %s): zero or negative timeout", i, r.Method, r.Path)
		}
	}
}

func TestRoutes_AllHaveSuccessStatus(t *testing.T) {
	validStatuses := map[int]bool{200: true, 201: true, 202: true, 204: true}
	for i, r := range Routes {
		if !validStatuses[r.SuccessStatus] {
			t.Errorf("route %d (%s %s): unexpected success status %d", i, r.Method, r.Path, r.SuccessStatus)
		}
	}
}

func TestRoutes_NoDuplicates(t *testing.T) {
	seen := make(map[string]bool)
	for _, r := range Routes {
		key := r.Method + " " + r.Path
		if seen[key] {
			t.Errorf("duplicate route: %s", key)
		}
		seen[key] = true
	}
}

func TestRoutes_SubjectTemplateFormat(t *testing.T) {
	for i, r := range Routes {
		// Most routes should follow tenant.{tenant_id}.service.entity.request.action pattern
		// Platform routes use platform. prefix
		if !strings.HasPrefix(r.SubjectTemplate, "tenant.{tenant_id}.") && !strings.HasPrefix(r.SubjectTemplate, "platform.") {
			t.Errorf("route %d (%s %s): subject %q doesn't match expected patterns", i, r.Method, r.Path, r.SubjectTemplate)
		}
	}
}

func TestDefaultTimeout(t *testing.T) {
	if DefaultTimeout.Seconds() != 30 {
		t.Errorf("DefaultTimeout = %v, want 30s", DefaultTimeout)
	}
}
