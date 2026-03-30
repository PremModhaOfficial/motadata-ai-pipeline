// Package ports defines repository interfaces for the identity service.
// All repository methods return MsgPack columnar bytes from the DAL.
// [traces-to: ALL]
package ports

import "context"

// UserRepository defines data access operations for users.
type UserRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByID(ctx context.Context, tenantID, userID string) ([]byte, error)
	GetByEmail(ctx context.Context, tenantID, email string) ([]byte, error)
	Update(ctx context.Context, tenantID, userID string, data map[string]interface{}, version int) ([]byte, error)
	Deactivate(ctx context.Context, tenantID, userID string, version int) ([]byte, error)
	List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
	Search(ctx context.Context, tenantID, query string, page, pageSize int) ([]byte, error)
}

// SessionRepository defines data access operations for sessions.
type SessionRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByToken(ctx context.Context, tenantID, token string) ([]byte, error)
	Revoke(ctx context.Context, tenantID, sessionID string) ([]byte, error)
	RevokeAllForUser(ctx context.Context, tenantID, userID string) ([]byte, error)
}

// PasswordResetRepository defines data access operations for password reset tokens.
type PasswordResetRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByToken(ctx context.Context, tenantID, token string) ([]byte, error)
	MarkUsed(ctx context.Context, tenantID, tokenID string) ([]byte, error)
}

// RoleRepository defines data access operations for roles.
type RoleRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByID(ctx context.Context, tenantID, roleID string) ([]byte, error)
	Update(ctx context.Context, tenantID, roleID string, data map[string]interface{}, version int) ([]byte, error)
	List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
}

// PermissionRepository defines data access operations for permissions.
type PermissionRepository interface {
	List(ctx context.Context, tenantID string) ([]byte, error)
	ResolveForUser(ctx context.Context, tenantID, userID string) ([]byte, error)
}

// UserRoleRepository defines data access operations for user-role assignments.
type UserRoleRepository interface {
	Assign(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	Remove(ctx context.Context, tenantID, userID, roleID string) ([]byte, error)
	ListByUser(ctx context.Context, tenantID, userID string) ([]byte, error)
	ListByRole(ctx context.Context, tenantID, roleID string) ([]byte, error)
}

// GroupRepository defines data access operations for groups.
type GroupRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByID(ctx context.Context, tenantID, groupID string) ([]byte, error)
	Update(ctx context.Context, tenantID, groupID string, data map[string]interface{}, version int) ([]byte, error)
	Delete(ctx context.Context, tenantID, groupID string) ([]byte, error)
	List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
}

// GroupMembershipRepository defines data access operations for group memberships.
type GroupMembershipRepository interface {
	Add(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	Remove(ctx context.Context, tenantID, groupID, userID string) ([]byte, error)
	ListByGroup(ctx context.Context, tenantID, groupID string) ([]byte, error)
}

// GroupRoleRepository defines data access operations for group-role assignments.
type GroupRoleRepository interface {
	Set(ctx context.Context, tenantID, groupID string, roleIDs []string) ([]byte, error)
	ListByGroup(ctx context.Context, tenantID, groupID string) ([]byte, error)
}

// LocationRepository defines data access operations for locations.
type LocationRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByID(ctx context.Context, tenantID, locationID string) ([]byte, error)
	Update(ctx context.Context, tenantID, locationID string, data map[string]interface{}, version int) ([]byte, error)
	Delete(ctx context.Context, tenantID, locationID string) ([]byte, error)
	Tree(ctx context.Context, tenantID string) ([]byte, error)
}

// DepartmentRepository defines data access operations for departments.
type DepartmentRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByID(ctx context.Context, tenantID, departmentID string) ([]byte, error)
	Update(ctx context.Context, tenantID, departmentID string, data map[string]interface{}, version int) ([]byte, error)
	Delete(ctx context.Context, tenantID, departmentID string) ([]byte, error)
	Tree(ctx context.Context, tenantID string) ([]byte, error)
}

// AccountSettingsRepository defines data access operations for account settings.
type AccountSettingsRepository interface {
	Get(ctx context.Context, tenantID string) ([]byte, error)
	Update(ctx context.Context, tenantID string, data map[string]interface{}, version int) ([]byte, error)
}
