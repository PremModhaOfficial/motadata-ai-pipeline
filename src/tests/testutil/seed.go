//go:build testing

// Package testutil — bulk seed data generators for performance and load tests.
// All generators are deterministic: same inputs produce the same data.
// GenerateMultiTenantSeed always creates at least 2 tenants for isolation coverage.
// All data is wire-format maps compatible with DAL QueryStruct.Data.
// [traces-to: ALL]
package testutil

import (
	"fmt"
	"strings"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// SeedDataSet — complete bulk dataset for one tenant
// ─────────────────────────────────────────────────────────────────────────────

// SeedDataSet holds bulk generated wire-format maps for a single tenant.
type SeedDataSet struct {
	TenantID    string
	Tenant      map[string]interface{}
	Users       []map[string]interface{}
	Roles       []map[string]interface{}
	Groups      []map[string]interface{}
	Incidents   []map[string]interface{}
	Categories  []map[string]interface{}
	SLAPolicies []map[string]interface{}
	SLATargets  []map[string]interface{}
}

// SeedConfig configures seed data generation entity counts.
type SeedConfig struct {
	UserCount      int
	RoleCount      int
	GroupCount     int
	IncidentCount  int
	CategoryCount  int
	SLAPolicyCount int
}

// DefaultSeedConfig returns a default seed configuration for unit/integration tests.
func DefaultSeedConfig() SeedConfig {
	return SeedConfig{
		UserCount:      10,
		RoleCount:      3,
		GroupCount:     2,
		IncidentCount:  20,
		CategoryCount:  5,
		SLAPolicyCount: 2,
	}
}

// LargeSeedConfig returns a larger seed configuration for performance tests.
func LargeSeedConfig() SeedConfig {
	return SeedConfig{
		UserCount:      500,
		RoleCount:      10,
		GroupCount:     20,
		IncidentCount:  1000,
		CategoryCount:  50,
		SLAPolicyCount: 5,
	}
}

// GenerateSeedData generates a SeedDataSet for a single tenant with the given config.
// Output is deterministic: same tenantID + same config → same data every time.
func GenerateSeedData(tenantID string, cfg SeedConfig) *SeedDataSet {
	seed := seedFromTenantID(tenantID)
	rng := NewDeterministicRand(seed)
	now := time.Now().UTC().Format(time.RFC3339)

	ds := &SeedDataSet{TenantID: tenantID}

	// Tenant
	ds.Tenant = map[string]interface{}{
		"id":          tenantID,
		"name":        "Seed Corp " + tenantID,
		"subdomain":   "seedcorp-" + tenantID[2:],
		"status":      "active",
		"plan":        "standard",
		"schema_name": tenantID,
		"admin_email": "admin@seedcorp.example.com",
		"version":     1,
		"created_at":  now,
		"updated_at":  now,
	}

	// Roles
	roleNames := []string{"admin", "manager", "staff", "read-only", "billing",
		"support", "devops", "analyst", "auditor", "guest"}
	for i := 0; i < cfg.RoleCount; i++ {
		name := fmt.Sprintf("role-%d", i)
		if i < len(roleNames) {
			name = roleNames[i]
		}
		ds.Roles = append(ds.Roles, map[string]interface{}{
			"id":        rng.UUID(),
			"tenant_id": tenantID,
			"name":      name,
			"status":    "active",
			"is_seed":   i == 0,
			"version":   1,
			"is_deleted": false,
			"created_at": now,
			"updated_at": now,
		})
	}

	// Groups
	for i := 0; i < cfg.GroupCount; i++ {
		ds.Groups = append(ds.Groups, map[string]interface{}{
			"id":          rng.UUID(),
			"tenant_id":   tenantID,
			"name":        fmt.Sprintf("group-%d", i),
			"description": fmt.Sprintf("Auto-generated group %d", i),
			"version":     1,
			"is_deleted":  false,
			"created_at":  now,
			"updated_at":  now,
		})
	}

	// Users
	for i := 0; i < cfg.UserCount; i++ {
		status := "active"
		if i%20 == 19 {
			status = "deactivated"
		}
		ds.Users = append(ds.Users, map[string]interface{}{
			"id":             rng.UUID(),
			"tenant_id":      tenantID,
			"email":          fmt.Sprintf("user%d@seedcorp.example.com", i),
			"first_name":     fmt.Sprintf("User%d", i),
			"last_name":      "Seed",
			"display_name":   fmt.Sprintf("User%d Seed", i),
			"status":         status,
			"password_hash":  "$argon2id$v=19$m=65536,t=1,p=4$dGVzdHNhbHQ$hashedpassword",
			"timezone":       "UTC",
			"locale":         "en",
			"version":        1,
			"is_deleted":     false,
			"created_at":     now,
			"updated_at":     now,
		})
	}

	// Categories
	catNames := []string{"Hardware", "Software", "Network", "Security", "Database",
		"Email", "Phone", "Printing", "Access", "Other"}
	for i := 0; i < cfg.CategoryCount; i++ {
		name := fmt.Sprintf("Category-%d", i)
		if i < len(catNames) {
			name = catNames[i]
		}
		ds.Categories = append(ds.Categories, map[string]interface{}{
			"id":         rng.UUID(),
			"tenant_id":  tenantID,
			"name":       name,
			"is_active":  true,
			"is_default": i == 0,
			"sort_order": i + 1,
			"version":    1,
			"is_deleted": false,
			"created_at": now,
			"updated_at": now,
		})
	}

	// SLA Policies and Targets
	for i := 0; i < cfg.SLAPolicyCount; i++ {
		policyID := rng.UUID()
		ds.SLAPolicies = append(ds.SLAPolicies, map[string]interface{}{
			"id":                policyID,
			"tenant_id":         tenantID,
			"name":              fmt.Sprintf("SLA Policy %d", i+1),
			"schedule_type":     "24x7",
			"business_hours_id": "",
			"is_default":        i == 0,
			"is_active":         true,
			"version":           1,
			"is_deleted":        false,
			"created_at":        now,
			"updated_at":        now,
		})
		for _, priority := range []string{"P1", "P2", "P3", "P4"} {
			ds.SLATargets = append(ds.SLATargets, map[string]interface{}{
				"id":                      rng.UUID(),
				"tenant_id":               tenantID,
				"policy_id":               policyID,
				"priority":                priority,
				"response_time_minutes":   slaPriorityResponseMins(priority),
				"resolution_time_minutes": slaPriorityResolutionMins(priority),
				"warning_threshold_pct":   80,
				"critical_threshold_pct":  90,
				"version":                 1,
				"is_deleted":              false,
			})
		}
	}

	// Incidents
	statuses := []string{"open", "in_progress", "on_hold", "resolved"}
	incPriorities := []string{"critical", "high", "medium", "low"}
	requesterID := ""
	if len(ds.Users) > 0 {
		if id, ok := ds.Users[0]["id"].(string); ok {
			requesterID = id
		}
	}
	for i := 0; i < cfg.IncidentCount; i++ {
		categoryID := ""
		if len(ds.Categories) > 0 {
			if id, ok := ds.Categories[i%len(ds.Categories)]["id"].(string); ok {
				categoryID = id
			}
		}
		catName := catNames[i%len(catNames)]
		ds.Incidents = append(ds.Incidents, map[string]interface{}{
			"id":           rng.UUID(),
			"tenant_id":    tenantID,
			"subject":      fmt.Sprintf("Seed incident %d: %s issue", i, catName),
			"description":  "Auto-generated seed incident for load testing",
			"status":       statuses[i%len(statuses)],
			"priority":     incPriorities[i%len(incPriorities)],
			"urgency":      "medium",
			"impact":       "medium",
			"category_id":  categoryID,
			"requester_id": requesterID,
			"source":       "portal",
			"version":      1,
			"is_deleted":   false,
			"created_at":   now,
			"updated_at":   now,
			"created_by":   requesterID,
		})
	}

	return ds
}

// GenerateMultiTenantSeed generates seed data for tenantCount tenants.
// Always generates at least 2 tenants for isolation coverage.
func GenerateMultiTenantSeed(tenantCount, entitiesPerTenant int) []*SeedDataSet {
	if tenantCount < 2 {
		tenantCount = 2
	}
	userCount := entitiesPerTenant / 5
	if userCount < 1 {
		userCount = 1
	}
	cfg := SeedConfig{
		UserCount:      userCount,
		RoleCount:      3,
		GroupCount:     2,
		IncidentCount:  entitiesPerTenant,
		CategoryCount:  5,
		SLAPolicyCount: 1,
	}

	datasets := make([]*SeedDataSet, tenantCount)
	for i := 0; i < tenantCount; i++ {
		rng := NewDeterministicRand(int64(i + 1000))
		tenantID := "t_" + rng.HexString(8)
		datasets[i] = GenerateSeedData(tenantID, cfg)
	}
	return datasets
}

// ─────────────────────────────────────────────────────────────────────────────
// SQL seed file generation
// ─────────────────────────────────────────────────────────────────────────────

// GenerateSeedSQL generates INSERT SQL statements for a SeedDataSet.
// The schema parameter is the PostgreSQL schema name (e.g., "t_aabbccdd").
func GenerateSeedSQL(ds *SeedDataSet, schema string) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("-- Seed data for tenant %s in schema %s\n", ds.TenantID, schema))
	sb.WriteString(fmt.Sprintf("SET search_path TO %s;\n\n", schema))

	for _, role := range ds.Roles {
		sb.WriteString(fmt.Sprintf(
			"INSERT INTO roles (id, tenant_id, name, status, is_seed, version, created_at, updated_at) VALUES ('%s', '%s', '%s', '%s', %v, %v, NOW(), NOW()) ON CONFLICT (id) DO NOTHING;\n",
			role["id"], role["tenant_id"], role["name"], role["status"], role["is_seed"], role["version"],
		))
	}

	for _, u := range ds.Users {
		sb.WriteString(fmt.Sprintf(
			"INSERT INTO users (id, tenant_id, email, first_name, last_name, display_name, status, password_hash, timezone, locale, version, created_at, updated_at) VALUES ('%s', '%s', '%s', '%s', '%s', '%s', '%s', 'HASHED', '%s', '%s', %v, NOW(), NOW()) ON CONFLICT (id) DO NOTHING;\n",
			u["id"], u["tenant_id"], u["email"], u["first_name"], u["last_name"],
			u["display_name"], u["status"], u["timezone"], u["locale"], u["version"],
		))
	}

	for _, c := range ds.Categories {
		sb.WriteString(fmt.Sprintf(
			"INSERT INTO categories (id, tenant_id, name, is_active, is_default, sort_order, version, created_at, updated_at) VALUES ('%s', '%s', '%s', %v, %v, %v, %v, NOW(), NOW()) ON CONFLICT (id) DO NOTHING;\n",
			c["id"], c["tenant_id"], c["name"], c["is_active"], c["is_default"], c["sort_order"], c["version"],
		))
	}

	for _, inc := range ds.Incidents {
		sb.WriteString(fmt.Sprintf(
			"INSERT INTO incidents (id, tenant_id, subject, description, status, priority, requester_id, source, version, created_at, updated_at, created_by) VALUES ('%s', '%s', '%s', '%s', '%s', '%s', '%s', '%s', %v, NOW(), NOW(), '%s') ON CONFLICT (id) DO NOTHING;\n",
			inc["id"], inc["tenant_id"], inc["subject"], inc["description"],
			inc["status"], inc["priority"], inc["requester_id"], inc["source"], inc["version"], inc["created_by"],
		))
	}

	return sb.String()
}

// ─────────────────────────────────────────────────────────────────────────────
// Internal helpers
// ─────────────────────────────────────────────────────────────────────────────

// seedFromTenantID converts a tenant ID string to an int64 seed for determinism.
func seedFromTenantID(tenantID string) int64 {
	var h int64 = 5381
	for _, c := range tenantID {
		h = ((h << 5) + h) + int64(c)
	}
	if h < 0 {
		h = -h
	}
	return h
}

// slaPriorityResponseMins returns standard response time minutes for a priority.
func slaPriorityResponseMins(priority string) int {
	switch priority {
	case "P1":
		return 15
	case "P2":
		return 60
	case "P3":
		return 240
	default:
		return 480
	}
}

// slaPriorityResolutionMins returns standard resolution time minutes for a priority.
func slaPriorityResolutionMins(priority string) int {
	switch priority {
	case "P1":
		return 240
	case "P2":
		return 480
	case "P3":
		return 1440
	default:
		return 2880
	}
}
