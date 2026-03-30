// Package dal provides DAL adapter implementations for Batch 2 identity stories.
// [traces-to: US-FND-02.2.01, US-FND-02.2.04, US-FND-02.3.01, US-FND-03.1.01]
// [traces-to: US-FND-07.1.01, US-FND-07.2.01]
package dal

import (
	"context"
	"fmt"
	"time"

	"github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/pkg/errors"
)

// --- UserDirectory Repository ---

// UserDirectoryDALRepo implements ports.UserDirectoryRepository.
// [traces-to: US-FND-02.3.01, US-FND-02.3.02, US-FND-02.3.03]
type UserDirectoryDALRepo struct {
	client *dal.Client
}

// NewUserDirectoryDALRepo creates a new UserDirectoryDALRepo.
func NewUserDirectoryDALRepo(client *dal.Client) *UserDirectoryDALRepo {
	return &UserDirectoryDALRepo{client: client}
}

// ListWithFilters lists users with advanced filtering.
func (r *UserDirectoryDALRepo) ListWithFilters(ctx context.Context, tenantID string, filters map[string]interface{}, page, pageSize int) ([]byte, error) {
	qs := dal.NewSelect("users",
		"id", "email", "first_name", "last_name", "display_name",
		"status", "department_id", "location_id", "created_at",
	).Where("is_deleted", "eq", false)

	// Apply filters
	if status, ok := filters["status"].(string); ok && status != "" {
		qs = qs.Where("status", "eq", status)
	}
	if deptID, ok := filters["department_id"].(string); ok && deptID != "" {
		qs = qs.Where("department_id", "eq", deptID)
	}
	if locID, ok := filters["location_id"].(string); ok && locID != "" {
		qs = qs.Where("location_id", "eq", locID)
	}
	if query, ok := filters["query"].(string); ok && query != "" {
		qs = qs.Where("display_name", "ilike", "%"+query+"%")
	}

	qs = qs.Page(page, pageSize).OrderByDesc("created_at")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("user directory list: %w", err)
	}
	return marshalResult(result)
}

// Export exports all users matching filters (no pagination limit).
func (r *UserDirectoryDALRepo) Export(ctx context.Context, tenantID string, filters map[string]interface{}) ([]byte, error) {
	qs := dal.NewSelect("users",
		"id", "email", "first_name", "last_name", "display_name",
		"phone", "status", "department_id", "location_id", "created_at",
	).Where("is_deleted", "eq", false).WithLimit(10000)

	if status, ok := filters["status"].(string); ok && status != "" {
		qs = qs.Where("status", "eq", status)
	}
	if deptID, ok := filters["department_id"].(string); ok && deptID != "" {
		qs = qs.Where("department_id", "eq", deptID)
	}

	qs = qs.OrderByDesc("created_at")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("user directory export: %w", err)
	}
	return marshalResult(result)
}

// --- RoleExtended Repository ---

// RoleExtendedDALRepo implements ports.RoleExtendedRepository.
// [traces-to: US-FND-03.1.01, US-FND-03.1.03, US-FND-03.1.05]
type RoleExtendedDALRepo struct {
	client *dal.Client
}

// NewRoleExtendedDALRepo creates a new RoleExtendedDALRepo.
func NewRoleExtendedDALRepo(client *dal.Client) *RoleExtendedDALRepo {
	return &RoleExtendedDALRepo{client: client}
}

// GetByName retrieves a role by name.
func (r *RoleExtendedDALRepo) GetByName(ctx context.Context, tenantID, name string) ([]byte, error) {
	qs := dal.NewSelect("roles", "id", "name", "is_seed", "status", "version").
		Where("name", "eq", name).
		Where("is_deleted", "eq", false).
		WithLimit(1)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("role get by name: %w", err)
	}
	if result.Total == 0 {
		return nil, errors.ErrNotFound
	}
	return marshalResult(result)
}

// SoftDelete performs a soft delete of a role.
func (r *RoleExtendedDALRepo) SoftDelete(ctx context.Context, tenantID, roleID string, version int) ([]byte, error) {
	qs := dal.NewUpdate("roles", map[string]interface{}{
		"is_deleted": true,
		"deleted_at": time.Now().UTC().Format(time.RFC3339),
		"updated_at": time.Now().UTC().Format(time.RFC3339),
	}).Where("id", "eq", roleID).
		Where("version", "eq", version).
		WithReturning("id")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("role soft delete: %w", err)
	}
	return marshalResult(result)
}

// ListWithUserCount lists roles with assigned user count.
func (r *RoleExtendedDALRepo) ListWithUserCount(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	// List roles first
	qs := dal.NewSelect("roles", "id", "name", "description", "is_seed", "status", "version").
		Where("is_deleted", "eq", false).
		Page(page, pageSize).
		OrderByAsc("name")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("role list with count: %w", err)
	}
	return marshalResult(result)
}

// CountUsersForRole returns the number of users assigned to a role.
func (r *RoleExtendedDALRepo) CountUsersForRole(ctx context.Context, tenantID, roleID string) (int, error) {
	qs := dal.NewSelect("user_role_assignments", "id").
		Where("role_id", "eq", roleID).
		WithLimit(1000)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return 0, fmt.Errorf("count users for role: %w", err)
	}
	return result.Total, nil
}

// --- PermissionExtended Repository ---

// PermissionExtendedDALRepo implements ports.PermissionExtendedRepository.
// [traces-to: US-FND-03.1.02, US-FND-03.1.04]
type PermissionExtendedDALRepo struct {
	client *dal.Client
}

// NewPermissionExtendedDALRepo creates a new PermissionExtendedDALRepo.
func NewPermissionExtendedDALRepo(client *dal.Client) *PermissionExtendedDALRepo {
	return &PermissionExtendedDALRepo{client: client}
}

// ListByRole returns permissions for a specific role.
func (r *PermissionExtendedDALRepo) ListByRole(ctx context.Context, tenantID, roleID string) ([]byte, error) {
	qs := dal.NewSelect("role_permissions", "perm_id").
		Where("role_id", "eq", roleID).
		WithLimit(1000)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("permissions list by role: %w", err)
	}
	return marshalResult(result)
}

// ResolveForUserDetailed resolves direct and group-inherited permissions.
func (r *PermissionExtendedDALRepo) ResolveForUserDetailed(ctx context.Context, tenantID, userID string) ([]byte, []byte, error) {
	// Get direct role permissions
	directQS := dal.NewSelect("user_role_assignments", "role_id").
		Where("user_id", "eq", userID).
		WithLimit(100)

	directResult, err := r.client.Execute(ctx, tenantID, directQS)
	if err != nil {
		return nil, nil, fmt.Errorf("resolve direct roles: %w", err)
	}
	directBytes, _ := marshalResult(directResult)

	// Get group-inherited role permissions
	groupQS := dal.NewSelect("group_memberships", "group_id").
		Where("user_id", "eq", userID).
		WithLimit(100)

	groupResult, err := r.client.Execute(ctx, tenantID, groupQS)
	if err != nil {
		return directBytes, nil, fmt.Errorf("resolve group memberships: %w", err)
	}
	groupBytes, _ := marshalResult(groupResult)

	return directBytes, groupBytes, nil
}

// --- GroupMembershipExtended Repository ---

// GroupMembershipExtendedDALRepo implements ports.GroupMembershipExtendedRepository.
// [traces-to: US-FND-02.2.04]
type GroupMembershipExtendedDALRepo struct {
	client *dal.Client
}

// NewGroupMembershipExtendedDALRepo creates a new instance.
func NewGroupMembershipExtendedDALRepo(client *dal.Client) *GroupMembershipExtendedDALRepo {
	return &GroupMembershipExtendedDALRepo{client: client}
}

// Exists checks if a user is already a member of a group.
func (r *GroupMembershipExtendedDALRepo) Exists(ctx context.Context, tenantID, groupID, userID string) (bool, error) {
	qs := dal.NewSelect("group_memberships", "id").
		Where("group_id", "eq", groupID).
		Where("user_id", "eq", userID).
		WithLimit(1)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return false, fmt.Errorf("membership exists: %w", err)
	}
	return result.Total > 0, nil
}

// ListGroupsForUser returns all groups a user belongs to.
func (r *GroupMembershipExtendedDALRepo) ListGroupsForUser(ctx context.Context, tenantID, userID string) ([]byte, error) {
	qs := dal.NewSelect("group_memberships", "group_id").
		Where("user_id", "eq", userID).
		WithLimit(100)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("list groups for user: %w", err)
	}
	return marshalResult(result)
}

// --- UserRoleExtended Repository ---

// UserRoleExtendedDALRepo implements ports.UserRoleExtendedRepository.
// [traces-to: US-FND-02.2.01]
type UserRoleExtendedDALRepo struct {
	client *dal.Client
}

// NewUserRoleExtendedDALRepo creates a new instance.
func NewUserRoleExtendedDALRepo(client *dal.Client) *UserRoleExtendedDALRepo {
	return &UserRoleExtendedDALRepo{client: client}
}

// Exists checks if a user-role assignment exists.
func (r *UserRoleExtendedDALRepo) Exists(ctx context.Context, tenantID, userID, roleID string) (bool, error) {
	qs := dal.NewSelect("user_role_assignments", "id").
		Where("user_id", "eq", userID).
		Where("role_id", "eq", roleID).
		WithLimit(1)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return false, fmt.Errorf("user role exists: %w", err)
	}
	return result.Total > 0, nil
}
