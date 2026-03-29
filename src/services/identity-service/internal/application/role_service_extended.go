// Package application provides extended role management for Batch 2 identity stories.
// [traces-to: US-FND-03.1.01, US-FND-03.1.02, US-FND-03.1.03, US-FND-03.1.04, US-FND-03.1.05]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vmihailenco/msgpack/v5"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/identity-service/internal/domain"
	"github.com/motadata/platform/services/identity-service/internal/ports"
)

// ExtendedRoleService handles the Batch 2 role CRUD with validation,
// permission management, and delete protection.
type ExtendedRoleService struct {
	*RoleService
	extRoleRepo ports.RoleExtendedRepository
	extPermRepo ports.PermissionExtendedRepository
}

// NewExtendedRoleService wraps RoleService with extended repositories.
func NewExtendedRoleService(
	base *RoleService,
	extRoleRepo ports.RoleExtendedRepository,
	extPermRepo ports.PermissionExtendedRepository,
) *ExtendedRoleService {
	return &ExtendedRoleService{
		RoleService: base,
		extRoleRepo: extRoleRepo,
		extPermRepo: extPermRepo,
	}
}

// CreateCustomRole creates a custom role with validation and permission assignment.
// [traces-to: US-FND-03.1.01]
func (s *ExtendedRoleService) CreateCustomRole(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	name, _ := data["name"].(string)
	if err := domain.ValidateRoleName(name); err != nil {
		return nil, err
	}

	// Check name uniqueness
	existingBytes, err := s.extRoleRepo.GetByName(ctx, tenantID, name)
	if err == nil && existingBytes != nil {
		return nil, domain.ErrRoleNameExists
	}

	now := time.Now().UTC()
	role := domain.NewRole(uuid.New().String(), tenantID, name)
	if desc, ok := data["description"].(string); ok {
		role.Description = desc
	}
	role.IsSeed = false
	role.CreatedAt = now
	role.UpdatedAt = now
	if createdBy, ok := data["created_by"].(string); ok {
		role.CreatedBy = createdBy
		role.UpdatedBy = createdBy
	}

	result, err := s.roleRepo.Create(ctx, tenantID, domain.RoleToMap(role))
	if err != nil {
		return nil, fmt.Errorf("create custom role: %w", err)
	}

	// Assign permissions if provided
	if permIDs, ok := data["permission_ids"].([]interface{}); ok && len(permIDs) > 0 {
		ids := make([]string, 0, len(permIDs))
		for _, p := range permIDs {
			if id, ok := p.(string); ok {
				ids = append(ids, id)
			}
		}
		if s.rolePermRepo != nil && len(ids) > 0 {
			_ = s.rolePermRepo.BatchAssign(ctx, tenantID, role.ID, ids)
		}
	}

	// Publish event
	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "role", "created")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.role.created",
		TenantID:  tenantID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.RoleCreatedEvent{
			RoleID:   role.ID,
			TenantID: tenantID,
			Name:     role.Name,
		},
	})

	return result, nil
}

// UpdateRolePermissions updates the permissions assigned to a role.
// [traces-to: US-FND-03.1.02]
func (s *ExtendedRoleService) UpdateRolePermissions(ctx context.Context, tenantID, roleID string, permIDs []string) error {
	// Verify role exists and is not a seed role
	roleBytes, err := s.roleRepo.GetByID(ctx, tenantID, roleID)
	if err != nil {
		return domain.ErrRoleNotFound
	}

	var role domain.Role
	if err := msgpack.Unmarshal(roleBytes, &role); err != nil {
		return fmt.Errorf("update role permissions decode: %w", err)
	}

	if role.IsSeed {
		return domain.ErrSeedRoleImmutable
	}

	// Replace permissions using batch assign (delete existing + insert new)
	if s.rolePermRepo != nil {
		if err := s.rolePermRepo.BatchAssign(ctx, tenantID, roleID, permIDs); err != nil {
			return fmt.Errorf("update role permissions: %w", err)
		}
	}

	// Publish event
	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "role", "permissions_updated")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.role.permissions_updated",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.RolePermissionsUpdatedEvent{
			RoleID:   roleID,
			TenantID: tenantID,
		},
	})

	return nil
}

// DeleteRole soft-deletes a custom role, preventing deletion if users are assigned.
// [traces-to: US-FND-03.1.03]
func (s *ExtendedRoleService) DeleteRole(ctx context.Context, tenantID, roleID string) error {
	// Fetch role
	roleBytes, err := s.roleRepo.GetByID(ctx, tenantID, roleID)
	if err != nil {
		return domain.ErrRoleNotFound
	}

	var role domain.Role
	if err := msgpack.Unmarshal(roleBytes, &role); err != nil {
		return fmt.Errorf("delete role decode: %w", err)
	}

	// Check if role is seed
	if role.IsSeed {
		return domain.ErrSeedRoleImmutable
	}

	// Check assigned user count
	userCount, err := s.extRoleRepo.CountUsersForRole(ctx, tenantID, roleID)
	if err != nil {
		return fmt.Errorf("delete role check users: %w", err)
	}

	if err := domain.CanDeleteRole(role.IsSeed, userCount); err != nil {
		return err
	}

	// Soft delete
	if _, err := s.extRoleRepo.SoftDelete(ctx, tenantID, roleID, role.Version); err != nil {
		return fmt.Errorf("delete role: %w", err)
	}

	// Publish event
	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "role", "deleted")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.role.deleted",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.RoleDeletedEvent{
			RoleID:   roleID,
			TenantID: tenantID,
		},
	})

	return nil
}

// ResolveEffectivePermissions resolves all permissions for a user, merging direct and group-inherited.
// Uses most-permissive-wins (union) strategy.
// [traces-to: US-FND-03.1.04]
func (s *ExtendedRoleService) ResolveEffectivePermissions(ctx context.Context, tenantID, userID string) ([]byte, error) {
	if s.extPermRepo == nil {
		// Fallback to basic resolve
		return s.permRepo.ResolveForUser(ctx, tenantID, userID)
	}

	directBytes, groupBytes, err := s.extPermRepo.ResolveForUserDetailed(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("resolve permissions: %w", err)
	}

	var directPerms []domain.ResolvedPermission
	if directBytes != nil {
		_ = msgpack.Unmarshal(directBytes, &directPerms)
	}

	var groupPerms []domain.ResolvedPermission
	if groupBytes != nil {
		_ = msgpack.Unmarshal(groupBytes, &groupPerms)
	}

	merged := domain.MergePermissions(directPerms, groupPerms)
	result, err := msgpack.Marshal(merged)
	if err != nil {
		return nil, fmt.Errorf("resolve permissions marshal: %w", err)
	}
	return result, nil
}

// ListRolesWithUserCount lists roles with the count of assigned users.
// [traces-to: US-FND-03.1.05]
func (s *ExtendedRoleService) ListRolesWithUserCount(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	if s.extRoleRepo != nil {
		return s.extRoleRepo.ListWithUserCount(ctx, tenantID, page, pageSize)
	}
	return s.roleRepo.List(ctx, tenantID, page, pageSize)
}
