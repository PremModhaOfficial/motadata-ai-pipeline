// Package ports defines repository interfaces for seed operations.
// [traces-to: US-FND-03.0.01]
// [traces-to: US-FND-03.0.02]
package ports

import (
	"context"
)

// RolePermissionRepository defines data access for role-permission assignments.
type RolePermissionRepository interface {
	// BatchAssign assigns multiple permissions to a role in a single batch.
	BatchAssign(ctx context.Context, tenantID, roleID string, permIDs []string) error
	// ListByRole returns all permission IDs for a role.
	ListByRole(ctx context.Context, tenantID, roleID string) ([]byte, error)
}

// SeedRepository aggregates the repositories needed for seeding operations.
type SeedRepository interface {
	// CreateRoleBatch creates multiple roles atomically.
	CreateRoleBatch(ctx context.Context, tenantID string, roles []map[string]interface{}) ([]byte, error)
	// CreatePermissionBatch creates multiple permissions atomically.
	CreatePermissionBatch(ctx context.Context, tenantID string, perms []map[string]interface{}) ([]byte, error)
	// RoleExistsByName checks if a role with the given name exists.
	RoleExistsByName(ctx context.Context, tenantID, name string) (bool, error)
}
