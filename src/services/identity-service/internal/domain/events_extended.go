// Package domain provides extended event types for Batch 2 identity stories.
// [traces-to: US-FND-01.2.01, US-FND-01.2.04, US-FND-02.2.01, US-FND-02.2.03]
// [traces-to: US-FND-03.1.01, US-FND-03.1.02, US-FND-03.1.03]
// [traces-to: US-FND-07.1.01, US-FND-07.2.01]
package domain

// PasswordResetRequestedEventV2 is emitted when a password reset is requested.
// Matches CSC-001 contract for cross-service notification.
// [traces-to: US-FND-01.2.01, US-FND-01.2.04]
type PasswordResetRequestedEventV2 struct {
	UserID    string `msgpack:"user_id"`
	TenantID  string `msgpack:"tenant_id"`
	Email     string `msgpack:"email"`
	ResetToken string `msgpack:"reset_token"`
	ExpiresAt string `msgpack:"expires_at"`
}

// PasswordResetCompletedEvent is emitted when a password is successfully reset.
// [traces-to: US-FND-01.2.02]
type PasswordResetCompletedEvent struct {
	UserID   string `msgpack:"user_id"`
	TenantID string `msgpack:"tenant_id"`
}

// RoleDeletedEvent is emitted when a role is deleted.
// [traces-to: US-FND-03.1.03]
type RoleDeletedEvent struct {
	RoleID   string `msgpack:"role_id"`
	TenantID string `msgpack:"tenant_id"`
}

// RolePermissionsUpdatedEvent is emitted when role permissions are modified.
// [traces-to: US-FND-03.1.02]
type RolePermissionsUpdatedEvent struct {
	RoleID   string `msgpack:"role_id"`
	TenantID string `msgpack:"tenant_id"`
}

// UserRoleAssignedEvent is emitted when roles are assigned to a user.
// [traces-to: US-FND-02.2.01]
type UserRoleAssignedEvent struct {
	UserID   string   `msgpack:"user_id"`
	TenantID string   `msgpack:"tenant_id"`
	RoleIDs  []string `msgpack:"role_ids"`
}

// UserRoleRemovedEvent is emitted when roles are removed from a user.
// [traces-to: US-FND-02.2.02]
type UserRoleRemovedEvent struct {
	UserID   string   `msgpack:"user_id"`
	TenantID string   `msgpack:"tenant_id"`
	RoleIDs  []string `msgpack:"role_ids"`
}

// GroupMemberAddedEvent is emitted when a user is added to a group.
// [traces-to: US-FND-02.2.04]
type GroupMemberAddedEvent struct {
	GroupID  string `msgpack:"group_id"`
	UserID   string `msgpack:"user_id"`
	TenantID string `msgpack:"tenant_id"`
}

// GroupMemberRemovedEvent is emitted when a user is removed from a group.
// [traces-to: US-FND-02.2.04]
type GroupMemberRemovedEvent struct {
	GroupID  string `msgpack:"group_id"`
	UserID   string `msgpack:"user_id"`
	TenantID string `msgpack:"tenant_id"`
}

// GroupRolesUpdatedEvent is emitted when group roles are updated.
// [traces-to: US-FND-02.2.03]
type GroupRolesUpdatedEvent struct {
	GroupID  string   `msgpack:"group_id"`
	TenantID string   `msgpack:"tenant_id"`
	RoleIDs  []string `msgpack:"role_ids"`
}

// AccountBrandingUpdatedEvent is emitted when account branding is changed.
// [traces-to: US-FND-07.1.01, US-FND-07.1.02, US-FND-07.1.03]
type AccountBrandingUpdatedEvent struct {
	TenantID string `msgpack:"tenant_id"`
	Field    string `msgpack:"field"` // "name", "logo", "color"
}

// AccountLocaleUpdatedEvent is emitted when account locale settings are changed.
// [traces-to: US-FND-07.2.01, US-FND-07.2.02, US-FND-07.2.03]
type AccountLocaleUpdatedEvent struct {
	TenantID string `msgpack:"tenant_id"`
	Field    string `msgpack:"field"` // "timezone", "date_format", "language"
}
