// Package domain provides extended role and permission domain logic for the identity service.
// [traces-to: US-FND-03.1.01, US-FND-03.1.02, US-FND-03.1.03, US-FND-03.1.04, US-FND-03.1.05]
package domain

import (
	"strings"
	"time"
	"unicode"

	"github.com/motadata/platform/pkg/errors"
)

// Role validation constants.
const (
	RoleNameMinLen = 2
	RoleNameMaxLen = 100
)

// Domain errors for extended role operations.
var (
	ErrRoleHasUsers    = errors.New("ROLE_HAS_USERS", "cannot delete role with assigned users")
	ErrRoleNameTooShort = errors.New("ROLE_NAME_TOO_SHORT", "role name must be at least 2 characters")
	ErrRoleNameTooLong  = errors.New("ROLE_NAME_TOO_LONG", "role name must be at most 100 characters")
	ErrRoleNameInvalid  = errors.New("ROLE_NAME_INVALID", "role name contains invalid characters")
)

// ValidateRoleName validates a role name for creation or update.
// [traces-to: US-FND-03.1.01]
func ValidateRoleName(name string) error {
	trimmed := strings.TrimSpace(name)
	if len(trimmed) < RoleNameMinLen {
		return ErrRoleNameTooShort
	}
	if len(trimmed) > RoleNameMaxLen {
		return ErrRoleNameTooLong
	}
	for _, r := range trimmed {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != ' ' && r != '-' && r != '_' {
			return ErrRoleNameInvalid
		}
	}
	return nil
}

// CanDeleteRole checks if a role can be deleted.
// Seed roles are immutable. Roles with assigned users cannot be deleted.
// [traces-to: US-FND-03.1.03]
func CanDeleteRole(isSeed bool, assignedUserCount int) error {
	if isSeed {
		return ErrSeedRoleImmutable
	}
	if assignedUserCount > 0 {
		return ErrRoleHasUsers
	}
	return nil
}

// RoleToMap converts role fields to a map for DAL insert.
// [traces-to: US-FND-03.1.01]
func RoleToMap(r *Role) map[string]interface{} {
	return map[string]interface{}{
		"id":          r.ID,
		"tenant_id":   r.TenantID,
		"name":        r.Name,
		"description": r.Description,
		"is_seed":     r.IsSeed,
		"status":      r.Status,
		"version":     r.Version,
		"is_deleted":  r.IsDeleted,
		"created_at":  r.CreatedAt.Format(time.RFC3339),
		"updated_at":  r.UpdatedAt.Format(time.RFC3339),
		"created_by":  r.CreatedBy,
		"updated_by":  r.UpdatedBy,
	}
}

// ResolvedPermission represents a permission with its source (direct role or group).
// [traces-to: US-FND-03.1.04]
type ResolvedPermission struct {
	Module   string `msgpack:"module"`
	Resource string `msgpack:"resource"`
	Action   string `msgpack:"action"`
	Source   string `msgpack:"source"` // "direct" or group name
}

// MergePermissions resolves effective permissions using most-permissive-wins
// (union of all permissions from direct roles and group-inherited roles).
// [traces-to: US-FND-03.1.04]
func MergePermissions(directPerms, groupPerms []ResolvedPermission) []ResolvedPermission {
	seen := make(map[string]bool)
	var result []ResolvedPermission

	for _, p := range directPerms {
		key := p.Module + ":" + p.Resource + ":" + p.Action
		if !seen[key] {
			seen[key] = true
			result = append(result, p)
		}
	}
	for _, p := range groupPerms {
		key := p.Module + ":" + p.Resource + ":" + p.Action
		if !seen[key] {
			seen[key] = true
			result = append(result, p)
		}
	}
	return result
}
