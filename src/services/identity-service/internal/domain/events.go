// Package domain provides domain event types for the identity service.
// [traces-to: ALL]
package domain

// UserCreatedEvent is emitted when a new user is created.
type UserCreatedEvent struct {
	UserID   string `msgpack:"user_id"`
	TenantID string `msgpack:"tenant_id"`
	Email    string `msgpack:"email"`
}

// UserUpdatedEvent is emitted when a user is updated.
type UserUpdatedEvent struct {
	UserID   string `msgpack:"user_id"`
	TenantID string `msgpack:"tenant_id"`
}

// UserDeactivatedEvent is emitted when a user is deactivated.
type UserDeactivatedEvent struct {
	UserID   string `msgpack:"user_id"`
	TenantID string `msgpack:"tenant_id"`
	Status   string `msgpack:"status"`
}

// UserReactivatedEvent is emitted when a user is reactivated.
// [traces-to: US-FND-02.1.06]
type UserReactivatedEvent struct {
	UserID   string `msgpack:"user_id"`
	TenantID string `msgpack:"tenant_id"`
}

// PasswordResetRequestedEvent is emitted when a password reset is requested.
type PasswordResetRequestedEvent struct {
	UserID   string `msgpack:"user_id"`
	TenantID string `msgpack:"tenant_id"`
	Email    string `msgpack:"email"`
	Token    string `msgpack:"token"`
}

// RoleCreatedEvent is emitted when a new role is created.
type RoleCreatedEvent struct {
	RoleID   string `msgpack:"role_id"`
	TenantID string `msgpack:"tenant_id"`
	Name     string `msgpack:"name"`
}

// RoleUpdatedEvent is emitted when a role is updated.
type RoleUpdatedEvent struct {
	RoleID   string `msgpack:"role_id"`
	TenantID string `msgpack:"tenant_id"`
}

// RoleDeactivatedEvent is emitted when a role is deactivated.
type RoleDeactivatedEvent struct {
	RoleID   string `msgpack:"role_id"`
	TenantID string `msgpack:"tenant_id"`
}

// GroupCreatedEvent is emitted when a new group is created.
type GroupCreatedEvent struct {
	GroupID  string `msgpack:"group_id"`
	TenantID string `msgpack:"tenant_id"`
	Name     string `msgpack:"name"`
}

// GroupUpdatedEvent is emitted when a group is updated.
type GroupUpdatedEvent struct {
	GroupID  string `msgpack:"group_id"`
	TenantID string `msgpack:"tenant_id"`
}

// GroupDeletedEvent is emitted when a group is deleted.
type GroupDeletedEvent struct {
	GroupID  string `msgpack:"group_id"`
	TenantID string `msgpack:"tenant_id"`
}

// AccountUpdatedEvent is emitted when account settings are updated.
type AccountUpdatedEvent struct {
	TenantID string `msgpack:"tenant_id"`
}

// UserSignedInEvent is emitted on successful sign-in.
// [traces-to: US-FND-01.1.01]
type UserSignedInEvent struct {
	UserID    string `msgpack:"user_id"`
	TenantID  string `msgpack:"tenant_id"`
	Email     string `msgpack:"email"`
	SessionID string `msgpack:"session_id"`
}

// UserSignedOutEvent is emitted on sign-out.
// [traces-to: US-FND-01.1.06]
type UserSignedOutEvent struct {
	UserID    string `msgpack:"user_id"`
	TenantID  string `msgpack:"tenant_id"`
	SessionID string `msgpack:"session_id"`
}

// UserForceLogoutEvent is emitted when an admin force-logs-out a user.
// [traces-to: US-FND-01.1.07]
type UserForceLogoutEvent struct {
	TargetUserID    string `msgpack:"target_user_id"`
	TenantID        string `msgpack:"tenant_id"`
	InitiatedBy     string `msgpack:"initiated_by"`
	SessionsRevoked int    `msgpack:"sessions_revoked"`
}
