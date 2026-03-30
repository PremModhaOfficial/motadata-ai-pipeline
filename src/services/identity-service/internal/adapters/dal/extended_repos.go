// Package dal provides DAL adapter repositories for the identity service.
// [traces-to: US-FND-02.2.01, US-FND-02.2.03, US-FND-02.2.04, US-FND-03.1.01]
// [traces-to: US-FND-07.1.01, US-FND-07.2.01]
package dal

import (
	"context"
	"fmt"
	"time"

	"github.com/motadata/platform/pkg/cache"
	"github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/pkg/errors"
)

// PermissionDALRepo implements ports.PermissionRepository using the DAL client.
type PermissionDALRepo struct {
	client *dal.Client
}

// NewPermissionDALRepo creates a new PermissionDALRepo.
func NewPermissionDALRepo(client *dal.Client) *PermissionDALRepo {
	return &PermissionDALRepo{client: client}
}

// List returns all permissions for a tenant.
// [traces-to: US-FND-03.1.01]
func (r *PermissionDALRepo) List(ctx context.Context, tenantID string) ([]byte, error) {
	qs := dal.NewSelect("permissions", "id", "module", "resource", "action", "description").
		WithLimit(1000).
		OrderByAsc("module")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("permission list: %w", err)
	}
	return marshalResult(result)
}

// ResolveForUser resolves effective permissions for a user.
// [traces-to: US-FND-03.1.04]
func (r *PermissionDALRepo) ResolveForUser(ctx context.Context, tenantID, userID string) ([]byte, error) {
	// Get direct role assignments
	qs := dal.NewSelect("user_role_assignments", "role_id").
		Where("user_id", "eq", userID).
		WithLimit(100)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("resolve permissions: %w", err)
	}
	return marshalResult(result)
}

// UserRoleDALRepo implements ports.UserRoleRepository using the DAL client.
type UserRoleDALRepo struct {
	client *dal.Client
}

// NewUserRoleDALRepo creates a new UserRoleDALRepo.
func NewUserRoleDALRepo(client *dal.Client) *UserRoleDALRepo {
	return &UserRoleDALRepo{client: client}
}

// Assign creates a user-role assignment.
// [traces-to: US-FND-02.2.01]
func (r *UserRoleDALRepo) Assign(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert("user_role_assignments", data).
		WithReturning("id", "user_id", "role_id")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("user role assign: %w", err)
	}
	return marshalResult(result)
}

// Remove deletes a user-role assignment.
// [traces-to: US-FND-02.2.02]
func (r *UserRoleDALRepo) Remove(ctx context.Context, tenantID, userID, roleID string) ([]byte, error) {
	qs := &dal.QueryStruct{
		Operation: "delete",
		Table:     "user_role_assignments",
		Filters: []dal.Filter{
			{Field: "user_id", Operator: "eq", Value: userID},
			{Field: "role_id", Operator: "eq", Value: roleID},
		},
		Returning: []string{"id"},
	}

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("user role remove: %w", err)
	}
	return marshalResult(result)
}

// ListByUser lists roles assigned to a user.
// [traces-to: US-FND-02.2.01]
func (r *UserRoleDALRepo) ListByUser(ctx context.Context, tenantID, userID string) ([]byte, error) {
	qs := dal.NewSelect("user_role_assignments", "id", "role_id", "created_at").
		Where("user_id", "eq", userID).
		WithLimit(100)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("user role list by user: %w", err)
	}
	return marshalResult(result)
}

// ListByRole lists users assigned to a role.
// [traces-to: US-FND-03.1.05]
func (r *UserRoleDALRepo) ListByRole(ctx context.Context, tenantID, roleID string) ([]byte, error) {
	qs := dal.NewSelect("user_role_assignments", "id", "user_id", "created_at").
		Where("role_id", "eq", roleID).
		WithLimit(1000)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("user role list by role: %w", err)
	}
	return marshalResult(result)
}

// GroupDALRepo implements ports.GroupRepository using the DAL client.
type GroupDALRepo struct {
	client *dal.Client
	l1     *cache.Cache
}

// NewGroupDALRepo creates a new GroupDALRepo.
func NewGroupDALRepo(client *dal.Client, l1 *cache.Cache) *GroupDALRepo {
	return &GroupDALRepo{client: client, l1: l1}
}

// Create inserts a new group via DAL.
// [traces-to: US-FND-02.2.03]
func (r *GroupDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert("groups", data).
		WithReturning("id", "name", "created_at")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("group create: %w", err)
	}
	return marshalResult(result)
}

// GetByID retrieves a group by ID.
// [traces-to: US-FND-02.2.03]
func (r *GroupDALRepo) GetByID(ctx context.Context, tenantID, groupID string) ([]byte, error) {
	if cached, ok := r.l1.Get(tenantID, "groups", groupID); ok {
		return cached, nil
	}

	qs := dal.NewSelect("groups", "id", "name", "description", "version", "created_at", "updated_at").
		Where("id", "eq", groupID).
		Where("is_deleted", "eq", false).
		WithLimit(1)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("group get by id: %w", err)
	}
	if result.Total == 0 {
		return nil, errors.ErrNotFound
	}

	data, err := marshalResult(result)
	if err != nil {
		return nil, err
	}
	_ = r.l1.Set(tenantID, "groups", groupID, data, cache.DefaultTTL)
	return data, nil
}

// Update modifies group fields.
// [traces-to: US-FND-02.2.03]
func (r *GroupDALRepo) Update(ctx context.Context, tenantID, groupID string, data map[string]interface{}, version int) ([]byte, error) {
	data["updated_at"] = time.Now().UTC().Format(time.RFC3339)
	qs := dal.NewUpdate("groups", data).
		Where("id", "eq", groupID).
		Where("version", "eq", version).
		WithReturning("id", "name", "version")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("group update: %w", err)
	}
	r.l1.Delete(tenantID, "groups", groupID)
	return marshalResult(result)
}

// Delete soft-deletes a group.
// [traces-to: US-FND-02.2.03]
func (r *GroupDALRepo) Delete(ctx context.Context, tenantID, groupID string) ([]byte, error) {
	qs := dal.NewSoftDelete("groups").
		Where("id", "eq", groupID).
		WithReturning("id")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("group delete: %w", err)
	}
	r.l1.Delete(tenantID, "groups", groupID)
	return marshalResult(result)
}

// List returns paginated groups.
// [traces-to: US-FND-02.2.03]
func (r *GroupDALRepo) List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	qs := dal.NewSelect("groups", "id", "name", "description", "created_at").
		Where("is_deleted", "eq", false).
		Page(page, pageSize).
		OrderByAsc("name")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("group list: %w", err)
	}
	return marshalResult(result)
}

// GroupMembershipDALRepo implements ports.GroupMembershipRepository.
type GroupMembershipDALRepo struct {
	client *dal.Client
}

// NewGroupMembershipDALRepo creates a new GroupMembershipDALRepo.
func NewGroupMembershipDALRepo(client *dal.Client) *GroupMembershipDALRepo {
	return &GroupMembershipDALRepo{client: client}
}

// Add adds a member to a group.
// [traces-to: US-FND-02.2.04]
func (r *GroupMembershipDALRepo) Add(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert("group_memberships", data).
		WithReturning("id", "group_id", "user_id")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("membership add: %w", err)
	}
	return marshalResult(result)
}

// Remove removes a member from a group.
// [traces-to: US-FND-02.2.04]
func (r *GroupMembershipDALRepo) Remove(ctx context.Context, tenantID, groupID, userID string) ([]byte, error) {
	qs := &dal.QueryStruct{
		Operation: "delete",
		Table:     "group_memberships",
		Filters: []dal.Filter{
			{Field: "group_id", Operator: "eq", Value: groupID},
			{Field: "user_id", Operator: "eq", Value: userID},
		},
		Returning: []string{"id"},
	}

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("membership remove: %w", err)
	}
	return marshalResult(result)
}

// ListByGroup lists members of a group.
// [traces-to: US-FND-02.2.04]
func (r *GroupMembershipDALRepo) ListByGroup(ctx context.Context, tenantID, groupID string) ([]byte, error) {
	qs := dal.NewSelect("group_memberships", "id", "user_id", "created_at").
		Where("group_id", "eq", groupID).
		WithLimit(1000)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("membership list by group: %w", err)
	}
	return marshalResult(result)
}

// GroupRoleDALRepo implements ports.GroupRoleRepository.
type GroupRoleDALRepo struct {
	client *dal.Client
}

// NewGroupRoleDALRepo creates a new GroupRoleDALRepo.
func NewGroupRoleDALRepo(client *dal.Client) *GroupRoleDALRepo {
	return &GroupRoleDALRepo{client: client}
}

// Set replaces all roles for a group using batch operations.
// [traces-to: US-FND-02.2.03]
func (r *GroupRoleDALRepo) Set(ctx context.Context, tenantID, groupID string, roleIDs []string) ([]byte, error) {
	now := time.Now().UTC().Format(time.RFC3339)

	// Delete existing role assignments
	deleteQS := dal.QueryStruct{
		Operation: "delete",
		Table:     "group_roles",
		Filters: []dal.Filter{
			{Field: "group_id", Operator: "eq", Value: groupID},
		},
	}

	// Create new role assignments
	ops := []dal.QueryStruct{deleteQS}
	for _, roleID := range roleIDs {
		data := map[string]interface{}{
			"tenant_id":  tenantID,
			"group_id":   groupID,
			"role_id":    roleID,
			"created_at": now,
		}
		ops = append(ops, *dal.NewInsert("group_roles", data))
	}

	result, err := r.client.Batch(ctx, tenantID, ops)
	if err != nil {
		return nil, fmt.Errorf("group role set: %w", err)
	}
	_ = result
	return nil, nil
}

// ListByGroup lists roles assigned to a group.
// [traces-to: US-FND-02.2.03]
func (r *GroupRoleDALRepo) ListByGroup(ctx context.Context, tenantID, groupID string) ([]byte, error) {
	qs := dal.NewSelect("group_roles", "role_id", "created_at").
		Where("group_id", "eq", groupID).
		WithLimit(100)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("group role list: %w", err)
	}
	return marshalResult(result)
}

// LocationDALRepo implements ports.LocationRepository using the DAL client.
type LocationDALRepo struct {
	client *dal.Client
	l1     *cache.Cache
}

// NewLocationDALRepo creates a new LocationDALRepo.
func NewLocationDALRepo(client *dal.Client, l1 *cache.Cache) *LocationDALRepo {
	return &LocationDALRepo{client: client, l1: l1}
}

// Create inserts a new location via DAL.
func (r *LocationDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert("locations", data).
		WithReturning("id", "name", "parent_id", "created_at")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("location create: %w", err)
	}
	return marshalResult(result)
}

// GetByID retrieves a location by ID.
func (r *LocationDALRepo) GetByID(ctx context.Context, tenantID, locationID string) ([]byte, error) {
	if cached, ok := r.l1.Get(tenantID, "locations", locationID); ok {
		return cached, nil
	}

	qs := dal.NewSelect("locations", "id", "name", "parent_id", "version", "created_at", "updated_at").
		Where("id", "eq", locationID).
		Where("is_deleted", "eq", false).
		WithLimit(1)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("location get by id: %w", err)
	}
	if result.Total == 0 {
		return nil, errors.ErrNotFound
	}
	data, err := marshalResult(result)
	if err != nil {
		return nil, err
	}
	_ = r.l1.Set(tenantID, "locations", locationID, data, cache.DefaultTTL)
	return data, nil
}

// Update modifies location fields.
func (r *LocationDALRepo) Update(ctx context.Context, tenantID, locationID string, data map[string]interface{}, version int) ([]byte, error) {
	data["updated_at"] = time.Now().UTC().Format(time.RFC3339)
	qs := dal.NewUpdate("locations", data).
		Where("id", "eq", locationID).
		Where("version", "eq", version).
		WithReturning("id", "name", "parent_id", "version")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("location update: %w", err)
	}
	r.l1.Delete(tenantID, "locations", locationID)
	return marshalResult(result)
}

// Delete soft-deletes a location.
func (r *LocationDALRepo) Delete(ctx context.Context, tenantID, locationID string) ([]byte, error) {
	qs := dal.NewSoftDelete("locations").
		Where("id", "eq", locationID).
		WithReturning("id")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("location delete: %w", err)
	}
	r.l1.Delete(tenantID, "locations", locationID)
	return marshalResult(result)
}

// Tree returns the location hierarchy ordered by parent_id for client-side tree building.
func (r *LocationDALRepo) Tree(ctx context.Context, tenantID string) ([]byte, error) {
	qs := dal.NewSelect("locations", "id", "name", "parent_id", "created_at").
		Where("is_deleted", "eq", false).
		WithLimit(10000).
		OrderByAsc("parent_id")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("location tree: %w", err)
	}
	return marshalResult(result)
}

// DepartmentDALRepo implements ports.DepartmentRepository using the DAL client.
type DepartmentDALRepo struct {
	client *dal.Client
	l1     *cache.Cache
}

// NewDepartmentDALRepo creates a new DepartmentDALRepo.
func NewDepartmentDALRepo(client *dal.Client, l1 *cache.Cache) *DepartmentDALRepo {
	return &DepartmentDALRepo{client: client, l1: l1}
}

// Create inserts a new department via DAL.
func (r *DepartmentDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert("departments", data).
		WithReturning("id", "name", "parent_id", "created_at")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("department create: %w", err)
	}
	return marshalResult(result)
}

// GetByID retrieves a department by ID.
func (r *DepartmentDALRepo) GetByID(ctx context.Context, tenantID, departmentID string) ([]byte, error) {
	if cached, ok := r.l1.Get(tenantID, "departments", departmentID); ok {
		return cached, nil
	}

	qs := dal.NewSelect("departments", "id", "name", "parent_id", "version", "created_at", "updated_at").
		Where("id", "eq", departmentID).
		Where("is_deleted", "eq", false).
		WithLimit(1)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("department get by id: %w", err)
	}
	if result.Total == 0 {
		return nil, errors.ErrNotFound
	}
	data, err := marshalResult(result)
	if err != nil {
		return nil, err
	}
	_ = r.l1.Set(tenantID, "departments", departmentID, data, cache.DefaultTTL)
	return data, nil
}

// Update modifies department fields.
func (r *DepartmentDALRepo) Update(ctx context.Context, tenantID, departmentID string, data map[string]interface{}, version int) ([]byte, error) {
	data["updated_at"] = time.Now().UTC().Format(time.RFC3339)
	qs := dal.NewUpdate("departments", data).
		Where("id", "eq", departmentID).
		Where("version", "eq", version).
		WithReturning("id", "name", "parent_id", "version")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("department update: %w", err)
	}
	r.l1.Delete(tenantID, "departments", departmentID)
	return marshalResult(result)
}

// Delete soft-deletes a department.
func (r *DepartmentDALRepo) Delete(ctx context.Context, tenantID, departmentID string) ([]byte, error) {
	qs := dal.NewSoftDelete("departments").
		Where("id", "eq", departmentID).
		WithReturning("id")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("department delete: %w", err)
	}
	r.l1.Delete(tenantID, "departments", departmentID)
	return marshalResult(result)
}

// Tree returns the department hierarchy ordered by parent_id for client-side tree building.
func (r *DepartmentDALRepo) Tree(ctx context.Context, tenantID string) ([]byte, error) {
	qs := dal.NewSelect("departments", "id", "name", "parent_id", "created_at").
		Where("is_deleted", "eq", false).
		WithLimit(10000).
		OrderByAsc("parent_id")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("department tree: %w", err)
	}
	return marshalResult(result)
}

// AccountSettingsDALRepo implements ports.AccountSettingsRepository.
type AccountSettingsDALRepo struct {
	client *dal.Client
}

// NewAccountSettingsDALRepo creates a new AccountSettingsDALRepo.
func NewAccountSettingsDALRepo(client *dal.Client) *AccountSettingsDALRepo {
	return &AccountSettingsDALRepo{client: client}
}

// Get retrieves account settings for a tenant.
// [traces-to: US-FND-07.1.04]
func (r *AccountSettingsDALRepo) Get(ctx context.Context, tenantID string) ([]byte, error) {
	qs := dal.NewSelect("account_settings",
		"id", "account_name", "timezone", "date_format", "language",
		"primary_color", "logo_url", "version", "updated_at", "updated_by",
	).Where("tenant_id", "eq", tenantID).
		WithLimit(1)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("account settings get: %w", err)
	}
	if result.Total == 0 {
		return nil, errors.ErrNotFound
	}
	return marshalResult(result)
}

// Update modifies account settings.
// [traces-to: US-FND-07.1.01, US-FND-07.2.01]
func (r *AccountSettingsDALRepo) Update(ctx context.Context, tenantID string, data map[string]interface{}, version int) ([]byte, error) {
	data["updated_at"] = time.Now().UTC().Format(time.RFC3339)
	qs := dal.NewUpdate("account_settings", data).
		Where("tenant_id", "eq", tenantID).
		Where("version", "eq", version).
		WithReturning("id", "account_name", "timezone", "date_format", "language", "primary_color", "version")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("account settings update: %w", err)
	}
	return marshalResult(result)
}
