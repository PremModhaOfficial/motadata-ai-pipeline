//go:build testing

// Package testutil — test cleanup and teardown helpers.
// All cleanup functions are idempotent, use t.Helper(), and log what they clean up.
// Use t.Cleanup() to register deferred cleanup so it runs even on test failure.
// [traces-to: ALL]
package testutil

import (
	"context"
	"database/sql"
	"os"
	"testing"

	gonats "github.com/nats-io/nats.go"
)

// ─────────────────────────────────────────────────────────────────────────────
// Database cleanup
// ─────────────────────────────────────────────────────────────────────────────

// TestTable represents a table to truncate with its schema.
type TestTable struct {
	Schema string
	Name   string
}

// DefaultTestTables returns tables in truncation order (FK dependency order).
// No FK constraints exist (per architecture), but ordering respects logical deps.
func DefaultTestTables(schema string) []TestTable {
	// Order: dependents before parents to avoid any runtime ref-integrity checks
	tables := []string{
		"audit_entries",
		"incident_custom_field_values",
		"watchlist_entries",
		"worklog_entries",
		"conversation_entries",
		"entity_links",
		"tasks",
		"incidents",
		"filter_presets",
		"sla_timers",
		"sla_targets",
		"escalation_levels",
		"escalation_rules",
		"sla_policies",
		"holidays",
		"business_hours_schedules",
		"email_deliveries",
		"email_templates",
		"smtp_configurations",
		"group_memberships",
		"group_roles",
		"user_role_assignments",
		"groups",
		"permissions",
		"roles",
		"custom_field_definitions",
		"categories",
		"users",
		"sessions",
		"password_reset_tokens",
		"account_settings",
	}
	result := make([]TestTable, len(tables))
	for i, t := range tables {
		result[i] = TestTable{Schema: schema, Name: t}
	}
	return result
}

// CleanupDatabase truncates test tables in the correct order.
// It is idempotent — safe to call multiple times.
// Uses TRUNCATE ... RESTART IDENTITY CASCADE per table.
func CleanupDatabase(t *testing.T, db *sql.DB, tables []TestTable) {
	t.Helper()
	ctx := context.Background()
	for _, tbl := range tables {
		query := "TRUNCATE TABLE " + tbl.Schema + "." + tbl.Name + " RESTART IDENTITY CASCADE"
		if _, err := db.ExecContext(ctx, query); err != nil {
			// Non-fatal: table may not exist in this schema
			t.Logf("CleanupDatabase: TRUNCATE %s.%s: %v (ignored)", tbl.Schema, tbl.Name, err)
		}
	}
	t.Logf("CleanupDatabase: truncated %d tables in schema(s)", len(tables))
}

// RegisterDatabaseCleanup registers a t.Cleanup handler to truncate tables
// after the test completes (including on failure).
func RegisterDatabaseCleanup(t *testing.T, db *sql.DB, schema string) {
	t.Helper()
	tables := DefaultTestTables(schema)
	t.Cleanup(func() {
		CleanupDatabase(t, db, tables)
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// NATS cleanup
// ─────────────────────────────────────────────────────────────────────────────

// CleanupNATSStream purges all messages from a JetStream stream.
// Idempotent — if stream doesn't exist, logs and returns.
func CleanupNATSStream(t *testing.T, nc *gonats.Conn, streamName string) {
	t.Helper()
	js, err := nc.JetStream()
	if err != nil {
		t.Logf("CleanupNATSStream: JetStream error: %v (ignored)", err)
		return
	}
	if err := js.PurgeStream(streamName); err != nil {
		t.Logf("CleanupNATSStream: PurgeStream %s: %v (ignored)", streamName, err)
		return
	}
	t.Logf("CleanupNATSStream: purged stream %s", streamName)
}

// CleanupNATSStreams purges all messages from a list of JetStream streams.
func CleanupNATSStreams(t *testing.T, nc *gonats.Conn, streams ...string) {
	t.Helper()
	for _, s := range streams {
		CleanupNATSStream(t, nc, s)
	}
}

// RegisterNATSStreamCleanup registers t.Cleanup to purge NATS streams after test.
func RegisterNATSStreamCleanup(t *testing.T, nc *gonats.Conn, streams ...string) {
	t.Helper()
	t.Cleanup(func() {
		CleanupNATSStreams(t, nc, streams...)
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// File cleanup
// ─────────────────────────────────────────────────────────────────────────────

// CleanupFiles removes temporary test files.
// Idempotent — missing files are silently ignored.
func CleanupFiles(t *testing.T, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			t.Logf("CleanupFiles: remove %s: %v (ignored)", p, err)
		} else if err == nil {
			t.Logf("CleanupFiles: removed %s", p)
		}
	}
}

// RegisterFileCleanup registers t.Cleanup to remove files after test.
func RegisterFileCleanup(t *testing.T, paths ...string) {
	t.Helper()
	t.Cleanup(func() {
		CleanupFiles(t, paths...)
	})
}

// CleanupDir removes a directory and all its contents.
// Idempotent — missing directories are silently ignored.
func CleanupDir(t *testing.T, path string) {
	t.Helper()
	if err := os.RemoveAll(path); err != nil && !os.IsNotExist(err) {
		t.Logf("CleanupDir: remove %s: %v (ignored)", path, err)
	} else if err == nil {
		t.Logf("CleanupDir: removed directory %s", path)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Context and tenant isolation helpers
// ─────────────────────────────────────────────────────────────────────────────

// AssertTenantIsolation verifies that a list of entity IDs do NOT appear in
// another tenant's query results. Uses a check function per entity ID.
// checkFn should return true if the entityID is visible in the tenant context.
func AssertTenantIsolation(
	t *testing.T,
	entityIDs []string,
	tenantID string,
	checkFn func(entityID, tenantID string) bool,
) {
	t.Helper()
	for _, id := range entityIDs {
		if checkFn(id, tenantID) {
			t.Errorf("AssertTenantIsolation: entity %s is visible to tenant %s (isolation breach)", id, tenantID)
		}
	}
}
