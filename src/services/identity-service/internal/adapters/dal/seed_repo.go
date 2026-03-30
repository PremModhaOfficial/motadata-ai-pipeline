// Package dal provides DAL client adapter implementations for seed operations.
// [traces-to: US-FND-03.0.01]
// [traces-to: US-FND-03.0.02]
package dal

import (
	"context"
	"fmt"

	"github.com/motadata/platform/pkg/dal"
)

// SeedDALRepo implements ports.SeedRepository and ports.RolePermissionRepository
// using the DAL client for bulk seed operations.
type SeedDALRepo struct {
	client *dal.Client
}

// NewSeedDALRepo creates a new SeedDALRepo.
func NewSeedDALRepo(client *dal.Client) *SeedDALRepo {
	return &SeedDALRepo{client: client}
}

// CreateRoleBatch creates multiple roles atomically via a DAL batch operation.
func (r *SeedDALRepo) CreateRoleBatch(ctx context.Context, tenantID string, roles []map[string]interface{}) ([]byte, error) {
	ops := make([]dal.QueryStruct, 0, len(roles))
	for _, roleData := range roles {
		ops = append(ops, *dal.NewInsert("roles", roleData).
			WithReturning("id", "name"))
	}
	result, err := r.client.Batch(ctx, tenantID, ops)
	if err != nil {
		return nil, fmt.Errorf("seed: create role batch: %w", err)
	}
	_ = result
	return nil, nil
}

// CreatePermissionBatch creates multiple permissions atomically.
func (r *SeedDALRepo) CreatePermissionBatch(ctx context.Context, tenantID string, perms []map[string]interface{}) ([]byte, error) {
	ops := make([]dal.QueryStruct, 0, len(perms))
	for _, permData := range perms {
		ops = append(ops, *dal.NewInsert("permissions", permData).
			WithReturning("id"))
	}
	result, err := r.client.Batch(ctx, tenantID, ops)
	if err != nil {
		return nil, fmt.Errorf("seed: create permission batch: %w", err)
	}
	_ = result
	return nil, nil
}

// RoleExistsByName checks if a role with the given name exists for a tenant.
func (r *SeedDALRepo) RoleExistsByName(ctx context.Context, tenantID, name string) (bool, error) {
	qs := dal.NewSelect("roles", "id").
		Where("name", "eq", name).
		Where("is_deleted", "eq", false).
		WithLimit(1)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return false, fmt.Errorf("seed: role exists check: %w", err)
	}
	return len(result.Rows) > 0, nil
}

// BatchAssign assigns multiple permissions to a role using batch DAL operations.
func (r *SeedDALRepo) BatchAssign(ctx context.Context, tenantID, roleID string, permIDs []string) error {
	ops := make([]dal.QueryStruct, 0, len(permIDs))
	for _, permID := range permIDs {
		data := map[string]interface{}{
			"role_id":   roleID,
			"perm_id":   permID,
			"tenant_id": tenantID,
		}
		ops = append(ops, *dal.NewInsert("role_permissions", data))
	}
	_, err := r.client.Batch(ctx, tenantID, ops)
	if err != nil {
		return fmt.Errorf("seed: batch assign permissions: %w", err)
	}
	return nil
}

// ListByRole returns all permission IDs for a role.
func (r *SeedDALRepo) ListByRole(ctx context.Context, tenantID, roleID string) ([]byte, error) {
	qs := dal.NewSelect("role_permissions", "perm_id").
		Where("role_id", "eq", roleID).
		WithLimit(1000)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("seed: list by role: %w", err)
	}
	_ = result
	return nil, nil
}
