// Package domain provides domain-specific error types for the identity service.
// [traces-to: ALL]
package domain

import "github.com/motadata/platform/pkg/errors"

// Domain-specific sentinel errors for identity operations.
var (
	ErrUserNotFound          = errors.New("USER_NOT_FOUND", "user not found")
	ErrEmailAlreadyExists    = errors.New("EMAIL_ALREADY_EXISTS", "email already in use")
	ErrUserDeactivated       = errors.New("USER_DEACTIVATED", "user account is deactivated")
	ErrInvalidCredentials    = errors.New("INVALID_CREDENTIALS", "invalid email or password")
	ErrSessionExpired        = errors.New("SESSION_EXPIRED", "session has expired")
	ErrSessionNotFound       = errors.New("SESSION_NOT_FOUND", "session not found")
	ErrRoleNotFound          = errors.New("ROLE_NOT_FOUND", "role not found")
	ErrRoleNameExists        = errors.New("ROLE_NAME_EXISTS", "role name already exists")
	ErrSeedRoleImmutable     = errors.New("SEED_ROLE_IMMUTABLE", "seed roles cannot be modified")
	ErrPermissionNotFound    = errors.New("PERMISSION_NOT_FOUND", "permission not found")
	ErrGroupNotFound         = errors.New("GROUP_NOT_FOUND", "group not found")
	ErrGroupNameExists       = errors.New("GROUP_NAME_EXISTS", "group name already exists")
	ErrLocationNotFound      = errors.New("LOCATION_NOT_FOUND", "location not found")
	ErrDepartmentNotFound    = errors.New("DEPARTMENT_NOT_FOUND", "department not found")
	ErrResetTokenInvalid     = errors.New("RESET_TOKEN_INVALID", "password reset token is invalid or expired")
	ErrAccountSettingsNotFound = errors.New("ACCOUNT_NOT_FOUND", "account settings not found")
	ErrPasswordTooWeak       = errors.New("PASSWORD_TOO_WEAK", "password does not meet complexity requirements")
	ErrInvalidEmail          = errors.New("INVALID_EMAIL", "email address format is invalid")
	ErrUserAlreadyActive     = errors.New("USER_ALREADY_ACTIVE", "user account is already active")
	ErrMissingRequiredField  = errors.New("MISSING_REQUIRED_FIELD", "a required field is missing")
)
