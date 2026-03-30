//go:build testing

// Package testutil — multi-tenant fixture setup and unit-level fixtures.
// SetupTestTenants returns two isolated TenantMapFixtures for testing cross-tenant
// isolation. All fixtures use wire-format maps compatible with DAL QueryStruct.Data
// and NATS event payloads. No internal service package imports.
// [traces-to: ALL]
package testutil

import (
	"testing"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// SetupTestTenants — two isolated fixture sets
// ─────────────────────────────────────────────────────────────────────────────

// SetupTestTenants returns two isolated TenantMapFixtures for data isolation tests.
// tenantA uses TestTenantA ("t_aabbccdd"), tenantB uses TestTenantB ("t_11223344").
// All entity IDs are deterministic and unique per tenant.
func SetupTestTenants(t *testing.T) (tenantA, tenantB TenantMapFixture) {
	t.Helper()
	tenantA = NewTenantMapFixture(TestTenantA, "testcorpa")
	tenantB = NewTenantMapFixture(TestTenantB, "testcorpb")
	t.Cleanup(func() {
		t.Logf("SetupTestTenants: cleaned up fixtures for tenants %s and %s", TestTenantA, TestTenantB)
	})
	return tenantA, tenantB
}

// ─────────────────────────────────────────────────────────────────────────────
// Unit-level fixture variables — minimal, in-memory, no DB dependency
// ─────────────────────────────────────────────────────────────────────────────

// ValidUserMap is a pre-built valid user wire-format fixture for unit tests.
var ValidUserMap = NewTestUserMap()

// DeactivatedUserMap is a pre-built deactivated user wire-format fixture.
var DeactivatedUserMap = NewTestUserMap(WithUserDeactivated())

// TenantBUserMap is a pre-built user fixture for the secondary tenant.
var TenantBUserMap = NewTestUserMap(WithUserTenantID(TestTenantB))

// ValidIncidentMap is a pre-built valid incident wire-format fixture.
var ValidIncidentMap = NewTestIncidentMap()

// ResolvedIncidentMap is a pre-built resolved incident fixture.
var ResolvedIncidentMap = NewTestIncidentMap(WithIncidentStatus("resolved"))

// CriticalIncidentMap is a pre-built critical-priority incident fixture.
var CriticalIncidentMap = NewTestIncidentMap(WithIncidentPriority("critical"))

// ValidSLAPolicyMap is a pre-built valid SLA policy fixture.
var ValidSLAPolicyMap = NewTestSLAPolicyMap()

// ValidRoleMap is a pre-built valid role fixture.
var ValidRoleMap = NewTestRoleMap()

// ValidCategoryMap is a pre-built valid category fixture.
var ValidCategoryMap = NewTestCategoryMap()

// ─────────────────────────────────────────────────────────────────────────────
// Email validation fixtures
// ─────────────────────────────────────────────────────────────────────────────

// InvalidEmailStrings provides invalid email strings for validation tests.
var InvalidEmailStrings = []string{
	"",
	"notanemail",
	"missing@",
	"@nodomain",
	"double@@domain.com",
	"space in@email.com",
}

// ValidEmailStrings provides valid email strings for validation tests.
var ValidEmailStrings = []string{
	"user@example.com",
	"first.last@subdomain.example.org",
	"user+tag@test.io",
}

// ─────────────────────────────────────────────────────────────────────────────
// Incident status/priority fixtures
// ─────────────────────────────────────────────────────────────────────────────

// ValidIncidentPriorities is the list of valid incident priorities.
var ValidIncidentPriorities = []string{"critical", "high", "medium", "low"}

// ValidIncidentStatuses is the list of valid incident statuses.
var ValidIncidentStatuses = []string{"open", "in_progress", "on_hold", "resolved", "closed"}

// ValidSLAPriorities is the list of valid SLA priority levels.
var ValidSLAPriorities = []string{"P1", "P2", "P3", "P4"}

// ─────────────────────────────────────────────────────────────────────────────
// Time fixtures for expiry and deadline tests
// ─────────────────────────────────────────────────────────────────────────────

// ExpiredTime is a timestamp in the past for expiry tests.
var ExpiredTime = time.Now().UTC().Add(-24 * time.Hour)

// FutureTime is a timestamp in the future for deadline tests.
var FutureTime = time.Now().UTC().Add(72 * time.Hour)

// ─────────────────────────────────────────────────────────────────────────────
// SLA wire-format factories
// ─────────────────────────────────────────────────────────────────────────────

// SLATargetOption is a functional option for SLA target map factories.
type SLATargetOption func(map[string]interface{})

// WithSLATargetTenantID overrides the tenant_id field.
func WithSLATargetTenantID(id string) SLATargetOption {
	return func(m map[string]interface{}) { m["tenant_id"] = id }
}

// WithSLATargetPolicyID sets the policy_id field.
func WithSLATargetPolicyID(id string) SLATargetOption {
	return func(m map[string]interface{}) { m["policy_id"] = id }
}

// WithSLATargetPriority overrides the priority field.
func WithSLATargetPriority(priority string) SLATargetOption {
	return func(m map[string]interface{}) { m["priority"] = priority }
}

// WithSLATargetTimes overrides response and resolution time fields.
func WithSLATargetTimes(responseMins, resolutionMins int) SLATargetOption {
	return func(m map[string]interface{}) {
		m["response_time_minutes"] = responseMins
		m["resolution_time_minutes"] = resolutionMins
	}
}

// NewTestSLATargetMap builds a valid SLA target map.
func NewTestSLATargetMap(policyID string, opts ...SLATargetOption) map[string]interface{} {
	rng := NewDeterministicRand(61)
	m := map[string]interface{}{
		"id":                      rng.UUID(),
		"tenant_id":               TestTenantA,
		"policy_id":               policyID,
		"priority":                "P2",
		"response_time_minutes":   60,
		"resolution_time_minutes": 480,
		"warning_threshold_pct":   80,
		"critical_threshold_pct":  90,
		"version":                 1,
		"is_deleted":              false,
	}
	for _, o := range opts {
		o(m)
	}
	return m
}

// BusinessHoursOption is a functional option for business hours map factories.
type BusinessHoursOption func(map[string]interface{})

// WithBHSTenantID overrides the tenant_id field.
func WithBHSTenantID(id string) BusinessHoursOption {
	return func(m map[string]interface{}) { m["tenant_id"] = id }
}

// WithBHSID overrides the id field.
func WithBHSID(id string) BusinessHoursOption {
	return func(m map[string]interface{}) { m["id"] = id }
}

// NewTestBusinessHoursMap builds a valid business hours schedule map (Mon-Fri 09:00-17:00).
func NewTestBusinessHoursMap(opts ...BusinessHoursOption) map[string]interface{} {
	rng := NewDeterministicRand(62)
	now := time.Now().UTC().Format(time.RFC3339)
	m := map[string]interface{}{
		"id":        rng.UUID(),
		"tenant_id": TestTenantA,
		"name":      "Standard Business Hours",
		"timezone":  "UTC",
		"working_days": []map[string]interface{}{
			{"day": 1, "start": "09:00", "end": "17:00"},
			{"day": 2, "start": "09:00", "end": "17:00"},
			{"day": 3, "start": "09:00", "end": "17:00"},
			{"day": 4, "start": "09:00", "end": "17:00"},
			{"day": 5, "start": "09:00", "end": "17:00"},
		},
		"is_default": true,
		"version":    1,
		"is_deleted": false,
		"created_at": now,
		"updated_at": now,
	}
	for _, o := range opts {
		o(m)
	}
	return m
}

// TaskOption is a functional option for task map factories.
type TaskOption func(map[string]interface{})

// WithTaskTenantID overrides the tenant_id field.
func WithTaskTenantID(id string) TaskOption {
	return func(m map[string]interface{}) { m["tenant_id"] = id }
}

// WithTaskIncidentID sets the incident_id field.
func WithTaskIncidentID(id string) TaskOption {
	return func(m map[string]interface{}) { m["incident_id"] = id }
}

// NewTestTaskMap builds a valid task map with sensible defaults.
func NewTestTaskMap(incidentID string, opts ...TaskOption) map[string]interface{} {
	rng := NewDeterministicRand(52)
	now := time.Now().UTC().Format(time.RFC3339)
	m := map[string]interface{}{
		"id":          rng.UUID(),
		"tenant_id":   TestTenantA,
		"incident_id": incidentID,
		"title":       "Test task",
		"status":      "open",
		"assignee_id": "",
		"is_deleted":  false,
		"created_at":  now,
		"updated_at":  now,
	}
	for _, o := range opts {
		o(m)
	}
	return m
}
