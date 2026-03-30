// Package domain provides extended group domain logic for the identity service.
// [traces-to: US-FND-02.2.01, US-FND-02.2.02, US-FND-02.2.03, US-FND-02.2.04]
package domain

import (
	"strings"
	"time"

	"github.com/motadata/platform/pkg/errors"
)

// Group validation constants.
const (
	GroupNameMinLen = 2
	GroupNameMaxLen = 100
)

// Domain errors for group operations.
var (
	ErrGroupNameTooShort       = errors.New("GROUP_NAME_TOO_SHORT", "group name must be at least 2 characters")
	ErrGroupNameTooLong        = errors.New("GROUP_NAME_TOO_LONG", "group name must be at most 100 characters")
	ErrMemberAlreadyInGroup    = errors.New("MEMBER_ALREADY_IN_GROUP", "user is already a member of this group")
	ErrMemberNotInGroup        = errors.New("MEMBER_NOT_IN_GROUP", "user is not a member of this group")
	ErrUserRoleAlreadyAssigned = errors.New("USER_ROLE_ALREADY_ASSIGNED", "role is already assigned to user")
	ErrUserRoleNotAssigned     = errors.New("USER_ROLE_NOT_ASSIGNED", "role is not assigned to user")
)

// ValidateGroupName validates a group name.
// [traces-to: US-FND-02.2.03]
func ValidateGroupName(name string) error {
	trimmed := strings.TrimSpace(name)
	if len(trimmed) < GroupNameMinLen {
		return ErrGroupNameTooShort
	}
	if len(trimmed) > GroupNameMaxLen {
		return ErrGroupNameTooLong
	}
	return nil
}

// GroupToMap converts group fields to a map for DAL insert.
// [traces-to: US-FND-02.2.03]
func GroupToMap(g *Group) map[string]interface{} {
	return map[string]interface{}{
		"id":          g.ID,
		"tenant_id":   g.TenantID,
		"name":        g.Name,
		"description": g.Description,
		"version":     g.Version,
		"is_deleted":  g.IsDeleted,
		"created_at":  g.CreatedAt.Format(time.RFC3339),
		"updated_at":  g.UpdatedAt.Format(time.RFC3339),
		"created_by":  g.CreatedBy,
		"updated_by":  g.UpdatedBy,
	}
}
