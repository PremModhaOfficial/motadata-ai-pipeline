// Package testutil provides shared test helpers, constants, and mock implementations
// for cross-cutting testing of the incident management module.
// NOTE: Cannot import service internal packages -- per-service factories are in each service's test files.
// [traces-to: SDK]
package testutil

import (
	"context"

	"github.com/motadata/platform/pkg/tenant"
)

// TestTenantID is the default tenant ID for tests.
const TestTenantID = "t_00000001"

// TestTenantID2 is a second tenant ID for multi-tenant isolation tests.
const TestTenantID2 = "t_00000002"

// TestUserID is the default user ID for tests.
const TestUserID = "user-001"

// TestUserID2 is a second user ID for tests.
const TestUserID2 = "user-002"

// TestRequestID is the default request ID for tests.
const TestRequestID = "req-test-001"

// ContextWithTenant returns a context with tenant ID set for testing.
func ContextWithTenant(tenantID string) context.Context {
	return tenant.WithTenantID(context.Background(), tenantID)
}

// ContextWithTenantAndUser returns a context with tenant and user IDs set.
func ContextWithTenantAndUser(tenantID, userID string) context.Context {
	ctx := tenant.WithTenantID(context.Background(), tenantID)
	return tenant.WithUserID(ctx, userID)
}
