//go:build testing

// Package testutil provides factory functions, fixtures, and helpers for tests.
// Factories build plain map[string]interface{} payloads that match the MsgPack
// wire format used for DAL QueryStruct.Data and NATS event payloads. These can
// be used by any test regardless of service boundaries.
//
// For service-specific factories that return typed domain structs, see the
// per-service testutil packages:
//   - services/identity-service/internal/testutil/
//   - services/incident-service/internal/testutil/
//   - services/sla-service/internal/testutil/
//
// [traces-to: ALL]
package testutil

import (
	"fmt"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// Tenant IDs used across all test factories.
// ─────────────────────────────────────────────────────────────────────────────

const (
	// TestTenantA is the primary test tenant (t_{8hex} pattern).
	TestTenantA = "t_aabbccdd"
	// TestTenantB is the secondary tenant for isolation verification.
	TestTenantB = "t_11223344"
)

// ─────────────────────────────────────────────────────────────────────────────
// User wire-format factories
// ─────────────────────────────────────────────────────────────────────────────

// UserFields contains all field names for the users table.
var UserFields = []string{
	"id", "tenant_id", "email", "first_name", "last_name", "display_name",
	"phone", "status", "password_hash", "must_reset_pwd", "location_id",
	"department_id", "timezone", "locale", "version", "is_deleted",
	"created_at", "updated_at", "created_by", "updated_by",
}

// UserOption is a functional option for user map factories.
type UserOption func(map[string]interface{})

// WithUserTenantID overrides the tenant_id field.
func WithUserTenantID(id string) UserOption {
	return func(m map[string]interface{}) { m["tenant_id"] = id }
}

// WithUserEmail overrides the email field.
func WithUserEmail(email string) UserOption {
	return func(m map[string]interface{}) { m["email"] = email }
}

// WithUserID overrides the id field.
func WithUserID(id string) UserOption {
	return func(m map[string]interface{}) { m["id"] = id }
}

// WithUserStatus overrides the status field.
func WithUserStatus(status string) UserOption {
	return func(m map[string]interface{}) { m["status"] = status }
}

// WithUserFirstName overrides the first_name field.
func WithUserFirstName(name string) UserOption {
	return func(m map[string]interface{}) {
		m["first_name"] = name
		m["display_name"] = fmt.Sprintf("%s %s", name, m["last_name"])
	}
}

// WithUserDeactivated sets status to "deactivated".
func WithUserDeactivated() UserOption {
	return func(m map[string]interface{}) { m["status"] = "deactivated" }
}

// NewTestUserMap builds a valid user map with sensible defaults.
// Returns a new map on every call — never shared state.
func NewTestUserMap(opts ...UserOption) map[string]interface{} {
	rng := NewDeterministicRand(42)
	now := time.Now().UTC().Format(time.RFC3339)
	m := map[string]interface{}{
		"id":             rng.UUID(),
		"tenant_id":      TestTenantA,
		"email":          rng.Email(),
		"first_name":     "Test",
		"last_name":      "User",
		"display_name":   "Test User",
		"phone":          "",
		"status":         "active",
		"password_hash":  "$argon2id$v=19$m=65536,t=1,p=4$dGVzdHNhbHQ$hashedpassword",
		"must_reset_pwd": false,
		"location_id":    "",
		"department_id":  "",
		"timezone":       "UTC",
		"locale":         "en",
		"version":        1,
		"is_deleted":     false,
		"created_at":     now,
		"updated_at":     now,
		"created_by":     "system",
		"updated_by":     "system",
	}
	for _, o := range opts {
		o(m)
	}
	return m
}

// ─────────────────────────────────────────────────────────────────────────────
// Role wire-format factories
// ─────────────────────────────────────────────────────────────────────────────

// RoleOption is a functional option for role map factories.
type RoleOption func(map[string]interface{})

// WithRoleTenantID overrides the tenant_id field.
func WithRoleTenantID(id string) RoleOption {
	return func(m map[string]interface{}) { m["tenant_id"] = id }
}

// WithRoleName overrides the name field.
func WithRoleName(name string) RoleOption {
	return func(m map[string]interface{}) { m["name"] = name }
}

// WithRoleID overrides the id field.
func WithRoleID(id string) RoleOption {
	return func(m map[string]interface{}) { m["id"] = id }
}

// NewTestRoleMap builds a valid role map with sensible defaults.
func NewTestRoleMap(opts ...RoleOption) map[string]interface{} {
	rng := NewDeterministicRand(43)
	now := time.Now().UTC().Format(time.RFC3339)
	m := map[string]interface{}{
		"id":          rng.UUID(),
		"tenant_id":   TestTenantA,
		"name":        "test-role",
		"description": "Test role for automated tests",
		"status":      "active",
		"is_seed":     false,
		"version":     1,
		"is_deleted":  false,
		"created_at":  now,
		"updated_at":  now,
		"created_by":  "system",
		"updated_by":  "system",
	}
	for _, o := range opts {
		o(m)
	}
	return m
}

// ─────────────────────────────────────────────────────────────────────────────
// Group wire-format factories
// ─────────────────────────────────────────────────────────────────────────────

// GroupOption is a functional option for group map factories.
type GroupOption func(map[string]interface{})

// WithGroupTenantID overrides the tenant_id field.
func WithGroupTenantID(id string) GroupOption {
	return func(m map[string]interface{}) { m["tenant_id"] = id }
}

// WithGroupName overrides the name field.
func WithGroupName(name string) GroupOption {
	return func(m map[string]interface{}) { m["name"] = name }
}

// WithGroupID overrides the id field.
func WithGroupID(id string) GroupOption {
	return func(m map[string]interface{}) { m["id"] = id }
}

// NewTestGroupMap builds a valid group map with sensible defaults.
func NewTestGroupMap(opts ...GroupOption) map[string]interface{} {
	rng := NewDeterministicRand(44)
	now := time.Now().UTC().Format(time.RFC3339)
	m := map[string]interface{}{
		"id":          rng.UUID(),
		"tenant_id":   TestTenantA,
		"name":        "test-group",
		"description": "Test group for automated tests",
		"version":     1,
		"is_deleted":  false,
		"created_at":  now,
		"updated_at":  now,
		"created_by":  "system",
		"updated_by":  "system",
	}
	for _, o := range opts {
		o(m)
	}
	return m
}

// ─────────────────────────────────────────────────────────────────────────────
// Incident wire-format factories
// ─────────────────────────────────────────────────────────────────────────────

// IncidentOption is a functional option for incident map factories.
type IncidentOption func(map[string]interface{})

// WithIncidentTenantID overrides the tenant_id field.
func WithIncidentTenantID(id string) IncidentOption {
	return func(m map[string]interface{}) { m["tenant_id"] = id }
}

// WithIncidentID overrides the id field.
func WithIncidentID(id string) IncidentOption {
	return func(m map[string]interface{}) { m["id"] = id }
}

// WithIncidentStatus overrides the status field.
func WithIncidentStatus(status string) IncidentOption {
	return func(m map[string]interface{}) { m["status"] = status }
}

// WithIncidentPriority overrides the priority field.
func WithIncidentPriority(priority string) IncidentOption {
	return func(m map[string]interface{}) { m["priority"] = priority }
}

// WithIncidentSubject overrides the subject field.
func WithIncidentSubject(subject string) IncidentOption {
	return func(m map[string]interface{}) { m["subject"] = subject }
}

// WithIncidentRequester overrides the requester_id field.
func WithIncidentRequester(requesterID string) IncidentOption {
	return func(m map[string]interface{}) {
		m["requester_id"] = requesterID
		m["created_by"] = requesterID
	}
}

// WithIncidentCategory overrides the category_id field.
func WithIncidentCategory(categoryID string) IncidentOption {
	return func(m map[string]interface{}) { m["category_id"] = categoryID }
}

// NewTestIncidentMap builds a valid incident map with sensible defaults.
func NewTestIncidentMap(opts ...IncidentOption) map[string]interface{} {
	rng := NewDeterministicRand(50)
	now := time.Now().UTC().Format(time.RFC3339)
	requesterID := rng.UUID()
	m := map[string]interface{}{
		"id":            rng.UUID(),
		"tenant_id":     TestTenantA,
		"subject":       "Test incident subject",
		"description":   "Test incident description for automated tests",
		"status":        "open",
		"priority":      "medium",
		"urgency":       "medium",
		"impact":        "medium",
		"category_id":   "",
		"assignee_id":   "",
		"assignee_type": "",
		"requester_id":  requesterID,
		"source":        "portal",
		"version":       1,
		"is_deleted":    false,
		"created_at":    now,
		"updated_at":    now,
		"created_by":    requesterID,
		"updated_by":    requesterID,
	}
	for _, o := range opts {
		o(m)
	}
	return m
}

// ─────────────────────────────────────────────────────────────────────────────
// Category wire-format factories
// ─────────────────────────────────────────────────────────────────────────────

// CategoryOption is a functional option for category map factories.
type CategoryOption func(map[string]interface{})

// WithCategoryTenantID overrides the tenant_id field.
func WithCategoryTenantID(id string) CategoryOption {
	return func(m map[string]interface{}) { m["tenant_id"] = id }
}

// WithCategoryID overrides the id field.
func WithCategoryID(id string) CategoryOption {
	return func(m map[string]interface{}) { m["id"] = id }
}

// WithCategoryName overrides the name field.
func WithCategoryName(name string) CategoryOption {
	return func(m map[string]interface{}) { m["name"] = name }
}

// NewTestCategoryMap builds a valid category map with sensible defaults.
func NewTestCategoryMap(opts ...CategoryOption) map[string]interface{} {
	rng := NewDeterministicRand(51)
	now := time.Now().UTC().Format(time.RFC3339)
	m := map[string]interface{}{
		"id":         rng.UUID(),
		"tenant_id":  TestTenantA,
		"name":       "Hardware",
		"is_active":  true,
		"is_default": false,
		"sort_order": 1,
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

// ─────────────────────────────────────────────────────────────────────────────
// SLA Policy wire-format factories
// ─────────────────────────────────────────────────────────────────────────────

// SLAPolicyOption is a functional option for SLA policy map factories.
type SLAPolicyOption func(map[string]interface{})

// WithSLATenantID overrides the tenant_id field.
func WithSLATenantID(id string) SLAPolicyOption {
	return func(m map[string]interface{}) { m["tenant_id"] = id }
}

// WithSLAPolicyID overrides the id field.
func WithSLAPolicyID(id string) SLAPolicyOption {
	return func(m map[string]interface{}) { m["id"] = id }
}

// WithSLAPolicyName overrides the name field.
func WithSLAPolicyName(name string) SLAPolicyOption {
	return func(m map[string]interface{}) { m["name"] = name }
}

// NewTestSLAPolicyMap builds a valid SLA policy map with sensible defaults.
func NewTestSLAPolicyMap(opts ...SLAPolicyOption) map[string]interface{} {
	rng := NewDeterministicRand(60)
	now := time.Now().UTC().Format(time.RFC3339)
	m := map[string]interface{}{
		"id":                rng.UUID(),
		"tenant_id":         TestTenantA,
		"name":              "Standard SLA",
		"description":       "Default test SLA policy",
		"schedule_type":     "24x7",
		"business_hours_id": "",
		"is_default":        true,
		"is_active":         true,
		"version":           1,
		"is_deleted":        false,
		"created_at":        now,
		"updated_at":        now,
	}
	for _, o := range opts {
		o(m)
	}
	return m
}

// ─────────────────────────────────────────────────────────────────────────────
// Tenant wire-format factories
// ─────────────────────────────────────────────────────────────────────────────

// TenantOption is a functional option for tenant map factories.
type TenantOption func(map[string]interface{})

// WithTenantID overrides the id field.
func WithTenantID(id string) TenantOption {
	return func(m map[string]interface{}) { m["id"] = id }
}

// WithTenantName overrides the name field.
func WithTenantName(name string) TenantOption {
	return func(m map[string]interface{}) { m["name"] = name }
}

// WithTenantStatus overrides the status field.
func WithTenantStatus(status string) TenantOption {
	return func(m map[string]interface{}) { m["status"] = status }
}

// NewTestTenantMap builds a valid tenant map with sensible defaults.
func NewTestTenantMap(opts ...TenantOption) map[string]interface{} {
	rng := NewDeterministicRand(70)
	now := time.Now().UTC().Format(time.RFC3339)
	m := map[string]interface{}{
		"id":          TestTenantA,
		"name":        "Test Corp",
		"subdomain":   "testcorp",
		"status":      "active",
		"plan":        "standard",
		"schema_name": "t_" + rng.HexString(8),
		"admin_email": "admin@testcorp.example.com",
		"version":     1,
		"created_at":  now,
		"updated_at":  now,
	}
	for _, o := range opts {
		o(m)
	}
	return m
}

// ─────────────────────────────────────────────────────────────────────────────
// Notification wire-format factories
// ─────────────────────────────────────────────────────────────────────────────

// NotificationOption is a functional option for email template map factories.
type NotificationOption func(map[string]interface{})

// WithNotificationTenantID overrides the tenant_id field.
func WithNotificationTenantID(id string) NotificationOption {
	return func(m map[string]interface{}) { m["tenant_id"] = id }
}

// WithNotificationEventType overrides the event_type field.
func WithNotificationEventType(eventType string) NotificationOption {
	return func(m map[string]interface{}) { m["event_type"] = eventType }
}

// NewTestEmailTemplateMap builds a valid email template map with sensible defaults.
func NewTestEmailTemplateMap(opts ...NotificationOption) map[string]interface{} {
	rng := NewDeterministicRand(80)
	now := time.Now().UTC().Format(time.RFC3339)
	m := map[string]interface{}{
		"id":          rng.UUID(),
		"tenant_id":   TestTenantA,
		"event_type":  "incident.created",
		"name":        "Incident Created Notification",
		"subject":     "New Incident: {{.Subject}}",
		"body_html":   "<p>A new incident has been created: {{.Subject}}</p>",
		"body_text":   "A new incident has been created: {{.Subject}}",
		"is_active":   true,
		"version":     1,
		"created_at":  now,
		"updated_at":  now,
	}
	for _, o := range opts {
		o(m)
	}
	return m
}

// ─────────────────────────────────────────────────────────────────────────────
// Multi-tenant fixture helper
// ─────────────────────────────────────────────────────────────────────────────

// TenantMapFixture holds wire-format maps for a complete tenant data set.
type TenantMapFixture struct {
	TenantID  string
	Tenant    map[string]interface{}
	AdminUser map[string]interface{}
	StaffUser map[string]interface{}
	AdminRole map[string]interface{}
	StaffRole map[string]interface{}
	Group     map[string]interface{}
	Incident  map[string]interface{}
	Category  map[string]interface{}
	SLAPolicy map[string]interface{}
}

// NewTenantMapFixture builds a complete wire-format fixture for tenantID.
// Use tenantA=TestTenantA and tenantB=TestTenantB for isolation tests.
func NewTenantMapFixture(tenantID, subdomain string) TenantMapFixture {
	rng := NewDeterministicRand(int64(len(tenantID)) * 100)
	now := time.Now().UTC().Format(time.RFC3339)

	tenant := NewTestTenantMap(
		WithTenantID(tenantID),
		WithTenantName("Corp "+tenantID),
	)
	adminRole := NewTestRoleMap(
		WithRoleTenantID(tenantID),
		WithRoleName("admin"),
		WithRoleID(rng.UUID()),
	)
	staffRole := NewTestRoleMap(
		WithRoleTenantID(tenantID),
		WithRoleName("staff"),
		WithRoleID(rng.UUID()),
	)
	adminUserID := rng.UUID()
	adminUser := NewTestUserMap(
		WithUserTenantID(tenantID),
		WithUserEmail("admin@"+subdomain+".example.com"),
		WithUserID(adminUserID),
	)
	adminUser["created_at"] = now
	staffUser := NewTestUserMap(
		WithUserTenantID(tenantID),
		WithUserEmail("staff@"+subdomain+".example.com"),
		WithUserID(rng.UUID()),
	)
	group := NewTestGroupMap(
		WithGroupTenantID(tenantID),
		WithGroupID(rng.UUID()),
	)
	category := NewTestCategoryMap(
		WithCategoryTenantID(tenantID),
		WithCategoryID(rng.UUID()),
	)
	incident := NewTestIncidentMap(
		WithIncidentTenantID(tenantID),
		WithIncidentID(rng.UUID()),
		WithIncidentRequester(adminUserID),
	)
	slaPolicy := NewTestSLAPolicyMap(
		WithSLATenantID(tenantID),
		WithSLAPolicyID(rng.UUID()),
	)

	return TenantMapFixture{
		TenantID:  tenantID,
		Tenant:    tenant,
		AdminUser: adminUser,
		StaffUser: staffUser,
		AdminRole: adminRole,
		StaffRole: staffRole,
		Group:     group,
		Category:  category,
		Incident:  incident,
		SLAPolicy: slaPolicy,
	}
}
