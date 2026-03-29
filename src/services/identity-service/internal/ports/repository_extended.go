// Package ports defines extended repository interfaces for Batch 2 stories.
// [traces-to: US-FND-02.2.01, US-FND-02.2.03, US-FND-02.3.01, US-FND-03.1.01]
package ports

import "context"

// UserDirectoryRepository extends UserRepository with directory-specific queries.
// [traces-to: US-FND-02.3.01, US-FND-02.3.02, US-FND-02.3.03]
type UserDirectoryRepository interface {
	// ListWithFilters lists users with advanced filtering (status, role, dept, location).
	ListWithFilters(ctx context.Context, tenantID string, filters map[string]interface{}, page, pageSize int) ([]byte, error)
	// Export exports all users matching the given filters.
	Export(ctx context.Context, tenantID string, filters map[string]interface{}) ([]byte, error)
}

// RoleExtendedRepository extends RoleRepository with Batch 2 operations.
// [traces-to: US-FND-03.1.01, US-FND-03.1.03, US-FND-03.1.05]
type RoleExtendedRepository interface {
	// GetByName retrieves a role by name for uniqueness check.
	GetByName(ctx context.Context, tenantID, name string) ([]byte, error)
	// SoftDelete performs a soft delete of a role.
	SoftDelete(ctx context.Context, tenantID, roleID string, version int) ([]byte, error)
	// ListWithUserCount lists roles with the count of assigned users.
	ListWithUserCount(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
	// CountUsersForRole returns the number of users assigned to a role.
	CountUsersForRole(ctx context.Context, tenantID, roleID string) (int, error)
}

// PermissionExtendedRepository extends PermissionRepository for Batch 2.
// [traces-to: US-FND-03.1.02, US-FND-03.1.04]
type PermissionExtendedRepository interface {
	// ListByRole returns permissions assigned to a specific role.
	ListByRole(ctx context.Context, tenantID, roleID string) ([]byte, error)
	// ResolveForUserDetailed resolves permissions from direct roles and group roles.
	ResolveForUserDetailed(ctx context.Context, tenantID, userID string) ([]byte, []byte, error)
}

// GroupMembershipExtendedRepository extends GroupMembershipRepository.
// [traces-to: US-FND-02.2.04]
type GroupMembershipExtendedRepository interface {
	// Exists checks if a user is already a member of a group.
	Exists(ctx context.Context, tenantID, groupID, userID string) (bool, error)
	// ListGroupsForUser returns all groups a user belongs to.
	ListGroupsForUser(ctx context.Context, tenantID, userID string) ([]byte, error)
}

// UserRoleExtendedRepository extends UserRoleRepository.
// [traces-to: US-FND-02.2.01, US-FND-02.2.02]
type UserRoleExtendedRepository interface {
	// Exists checks if a user-role assignment already exists.
	Exists(ctx context.Context, tenantID, userID, roleID string) (bool, error)
}
