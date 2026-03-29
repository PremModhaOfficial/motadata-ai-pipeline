// Package application tests extended role service logic.
// [traces-to: US-FND-03.1.01, US-FND-03.1.02, US-FND-03.1.03]
package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/services/identity-service/internal/domain"
	"github.com/motadata/platform/services/identity-service/internal/ports"
)

const roleExtTestTenantID = "t-role-ext-001"

// --- Mocks for extended role tests (prefixed extT_ to avoid conflicts with seed mocks) ---

type extTRoleRepo struct {
	createFn  func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	getByIDFn func(ctx context.Context, tenantID, roleID string) ([]byte, error)
	updateFn  func(ctx context.Context, tenantID, roleID string, data map[string]interface{}, version int) ([]byte, error)
	listFn    func(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
}

func (m *extTRoleRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	if m.createFn != nil {
		return m.createFn(ctx, tenantID, data)
	}
	return nil, nil
}
func (m *extTRoleRepo) GetByID(ctx context.Context, tenantID, roleID string) ([]byte, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, tenantID, roleID)
	}
	return nil, errors.ErrNotFound
}
func (m *extTRoleRepo) Update(ctx context.Context, tenantID, roleID string, data map[string]interface{}, version int) ([]byte, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, tenantID, roleID, data, version)
	}
	return nil, nil
}
func (m *extTRoleRepo) List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	if m.listFn != nil {
		return m.listFn(ctx, tenantID, page, pageSize)
	}
	return nil, nil
}

type extTPermRepo struct{}

func (m *extTPermRepo) List(_ context.Context, _ string) ([]byte, error) {
	return nil, nil
}
func (m *extTPermRepo) ResolveForUser(_ context.Context, _, _ string) ([]byte, error) {
	return nil, nil
}

type extTUserRoleRepo struct{}

func (m *extTUserRoleRepo) Assign(_ context.Context, _ string, _ map[string]interface{}) ([]byte, error) {
	return nil, nil
}
func (m *extTUserRoleRepo) Remove(_ context.Context, _, _, _ string) ([]byte, error) {
	return nil, nil
}
func (m *extTUserRoleRepo) ListByUser(_ context.Context, _, _ string) ([]byte, error) {
	return nil, nil
}
func (m *extTUserRoleRepo) ListByRole(_ context.Context, _, _ string) ([]byte, error) {
	return nil, nil
}

type extTExtRoleRepo struct {
	getByNameFn         func(ctx context.Context, tenantID, name string) ([]byte, error)
	softDeleteFn        func(ctx context.Context, tenantID, roleID string, version int) ([]byte, error)
	listWithUserCountFn func(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
	countUsersForRoleFn func(ctx context.Context, tenantID, roleID string) (int, error)
}

func (m *extTExtRoleRepo) GetByName(ctx context.Context, tenantID, name string) ([]byte, error) {
	if m.getByNameFn != nil {
		return m.getByNameFn(ctx, tenantID, name)
	}
	return nil, errors.ErrNotFound
}
func (m *extTExtRoleRepo) SoftDelete(ctx context.Context, tenantID, roleID string, version int) ([]byte, error) {
	if m.softDeleteFn != nil {
		return m.softDeleteFn(ctx, tenantID, roleID, version)
	}
	return nil, nil
}
func (m *extTExtRoleRepo) ListWithUserCount(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	if m.listWithUserCountFn != nil {
		return m.listWithUserCountFn(ctx, tenantID, page, pageSize)
	}
	return nil, nil
}
func (m *extTExtRoleRepo) CountUsersForRole(ctx context.Context, tenantID, roleID string) (int, error) {
	if m.countUsersForRoleFn != nil {
		return m.countUsersForRoleFn(ctx, tenantID, roleID)
	}
	return 0, nil
}

type extTRolePermRepo struct {
	batchAssignFn func(ctx context.Context, tenantID, roleID string, permIDs []string) error
	listByRoleFn  func(ctx context.Context, tenantID, roleID string) ([]byte, error)
}

func (m *extTRolePermRepo) BatchAssign(ctx context.Context, tenantID, roleID string, permIDs []string) error {
	if m.batchAssignFn != nil {
		return m.batchAssignFn(ctx, tenantID, roleID, permIDs)
	}
	return nil
}
func (m *extTRolePermRepo) ListByRole(ctx context.Context, tenantID, roleID string) ([]byte, error) {
	if m.listByRoleFn != nil {
		return m.listByRoleFn(ctx, tenantID, roleID)
	}
	return nil, nil
}

func makeExtRoleBytes(t *testing.T, id, name string, isSeed bool) []byte {
	t.Helper()
	role := domain.Role{
		ID:       id,
		TenantID: roleExtTestTenantID,
		Name:     name,
		IsSeed:   isSeed,
		Status:   "active",
		Version:  1,
	}
	data, err := msgpack.Marshal(&role)
	require.NoError(t, err)
	return data
}

func newTestExtRoleSvc(
	roleRepo ports.RoleRepository,
	extRoleRepo ports.RoleExtendedRepository,
	rolePermRepo ports.RolePermissionRepository,
	pub ports.EventPublisher,
) *ExtendedRoleService {
	base := NewRoleService(roleRepo, &extTPermRepo{}, &extTUserRoleRepo{}, pub,
		WithRolePermRepo(rolePermRepo))
	return NewExtendedRoleService(base, extRoleRepo, nil)
}

// TestCreateCustomRole_Success creates a custom role with valid data.
// [traces-to: US-FND-03.1.01/TS-01]
func TestCreateCustomRole_Success(t *testing.T) {
	pub := &mockEventPublisherShared{}
	svc := newTestExtRoleSvc(
		&extTRoleRepo{
			createFn: func(_ context.Context, _ string, _ map[string]interface{}) ([]byte, error) {
				return []byte{}, nil
			},
		},
		&extTExtRoleRepo{}, // GetByName returns ErrNotFound (no duplicate)
		&extTRolePermRepo{},
		pub,
	)

	data := map[string]interface{}{
		"name":        "Custom Support",
		"description": "Custom support role",
	}
	_, err := svc.CreateCustomRole(context.Background(), roleExtTestTenantID, data)
	assert.NoError(t, err)

	found := false
	for _, e := range pub.publishedEvents {
		if e.Event.EventType == "identity.role.created" {
			found = true
		}
	}
	assert.True(t, found)
}

// TestCreateCustomRole_DuplicateName fails when name already exists.
// [traces-to: US-FND-03.1.01/TS-02]
func TestCreateCustomRole_DuplicateName(t *testing.T) {
	svc := newTestExtRoleSvc(
		&extTRoleRepo{},
		&extTExtRoleRepo{
			getByNameFn: func(_ context.Context, _, _ string) ([]byte, error) {
				return makeExtRoleBytes(t, "existing-id", "Duplicate", false), nil
			},
		},
		&extTRolePermRepo{},
		&mockEventPublisherShared{},
	)

	data := map[string]interface{}{"name": "Duplicate"}
	_, err := svc.CreateCustomRole(context.Background(), roleExtTestTenantID, data)
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrRoleNameExists)
}

// TestCreateCustomRole_InvalidName fails with invalid name.
// [traces-to: US-FND-03.1.01/TS-03]
func TestCreateCustomRole_InvalidName(t *testing.T) {
	svc := newTestExtRoleSvc(
		&extTRoleRepo{},
		&extTExtRoleRepo{},
		&extTRolePermRepo{},
		&mockEventPublisherShared{},
	)

	data := map[string]interface{}{"name": "X"} // too short
	_, err := svc.CreateCustomRole(context.Background(), roleExtTestTenantID, data)
	assert.Error(t, err)
}

// TestDeleteRole_Success deletes a custom role with no users.
// [traces-to: US-FND-03.1.03/TS-01]
func TestDeleteRole_Success(t *testing.T) {
	pub := &mockEventPublisherShared{}
	svc := newTestExtRoleSvc(
		&extTRoleRepo{
			getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
				return makeExtRoleBytes(t, "role-1", "Custom", false), nil
			},
		},
		&extTExtRoleRepo{
			countUsersForRoleFn: func(_ context.Context, _, _ string) (int, error) {
				return 0, nil
			},
		},
		&extTRolePermRepo{},
		pub,
	)

	err := svc.DeleteRole(context.Background(), roleExtTestTenantID, "role-1")
	assert.NoError(t, err)
}

// TestDeleteRole_SeedRole fails for seed roles.
// [traces-to: US-FND-03.1.03/TS-02]
func TestDeleteRole_SeedRole(t *testing.T) {
	svc := newTestExtRoleSvc(
		&extTRoleRepo{
			getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
				return makeExtRoleBytes(t, "role-admin", "Admin", true), nil
			},
		},
		&extTExtRoleRepo{},
		&extTRolePermRepo{},
		&mockEventPublisherShared{},
	)

	err := svc.DeleteRole(context.Background(), roleExtTestTenantID, "role-admin")
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrSeedRoleImmutable)
}

// TestDeleteRole_HasUsers fails when users are assigned.
// [traces-to: US-FND-03.1.03/TS-03]
func TestDeleteRole_HasUsers(t *testing.T) {
	svc := newTestExtRoleSvc(
		&extTRoleRepo{
			getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
				return makeExtRoleBytes(t, "role-2", "Custom", false), nil
			},
		},
		&extTExtRoleRepo{
			countUsersForRoleFn: func(_ context.Context, _, _ string) (int, error) {
				return 3, nil
			},
		},
		&extTRolePermRepo{},
		&mockEventPublisherShared{},
	)

	err := svc.DeleteRole(context.Background(), roleExtTestTenantID, "role-2")
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrRoleHasUsers)
}

// TestUpdateRolePermissions_SeedRole fails for seed roles.
// [traces-to: US-FND-03.1.02/TS-01]
func TestUpdateRolePermissions_SeedRole(t *testing.T) {
	svc := newTestExtRoleSvc(
		&extTRoleRepo{
			getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
				return makeExtRoleBytes(t, "role-admin", "Admin", true), nil
			},
		},
		&extTExtRoleRepo{},
		&extTRolePermRepo{},
		&mockEventPublisherShared{},
	)

	err := svc.UpdateRolePermissions(context.Background(), roleExtTestTenantID, "role-admin", []string{"perm-1"})
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrSeedRoleImmutable)
}

// TestUpdateRolePermissions_Success updates permissions for a custom role.
// [traces-to: US-FND-03.1.02/TS-02]
func TestUpdateRolePermissions_Success(t *testing.T) {
	pub := &mockEventPublisherShared{}
	assigned := false
	svc := newTestExtRoleSvc(
		&extTRoleRepo{
			getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
				return makeExtRoleBytes(t, "role-custom", "Custom", false), nil
			},
		},
		&extTExtRoleRepo{},
		&extTRolePermRepo{
			batchAssignFn: func(_ context.Context, _, _ string, _ []string) error {
				assigned = true
				return nil
			},
		},
		pub,
	)

	err := svc.UpdateRolePermissions(context.Background(), roleExtTestTenantID, "role-custom", []string{"perm-1", "perm-2"})
	assert.NoError(t, err)
	assert.True(t, assigned)
}
