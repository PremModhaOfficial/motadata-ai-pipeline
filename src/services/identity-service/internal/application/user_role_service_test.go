// Package application tests user-role assignment service logic.
// [traces-to: US-FND-02.2.01, US-FND-02.2.02]
package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/services/identity-service/internal/domain"
)

const userRoleTestTenantID = "t-ur-001"

// --- Mocks for user-role tests (prefixed urT_ to avoid conflicts with seed mocks) ---

type urTUserRoleRepo struct {
	assignFn func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	removeFn func(ctx context.Context, tenantID, userID, roleID string) ([]byte, error)
}

func (m *urTUserRoleRepo) Assign(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	if m.assignFn != nil {
		return m.assignFn(ctx, tenantID, data)
	}
	return []byte{}, nil
}
func (m *urTUserRoleRepo) Remove(ctx context.Context, tenantID, userID, roleID string) ([]byte, error) {
	if m.removeFn != nil {
		return m.removeFn(ctx, tenantID, userID, roleID)
	}
	return []byte{}, nil
}
func (m *urTUserRoleRepo) ListByUser(_ context.Context, _, _ string) ([]byte, error) {
	return nil, nil
}
func (m *urTUserRoleRepo) ListByRole(_ context.Context, _, _ string) ([]byte, error) {
	return nil, nil
}

type urTRoleRepo struct {
	getByIDFn func(ctx context.Context, tenantID, roleID string) ([]byte, error)
}

func (m *urTRoleRepo) Create(_ context.Context, _ string, _ map[string]interface{}) ([]byte, error) {
	return nil, nil
}
func (m *urTRoleRepo) GetByID(ctx context.Context, tenantID, roleID string) ([]byte, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, tenantID, roleID)
	}
	return nil, errors.ErrNotFound
}
func (m *urTRoleRepo) Update(_ context.Context, _, _ string, _ map[string]interface{}, _ int) ([]byte, error) {
	return nil, nil
}
func (m *urTRoleRepo) List(_ context.Context, _ string, _, _ int) ([]byte, error) {
	return nil, nil
}

// TestAssignRoles_Success assigns roles to a user.
// [traces-to: US-FND-02.2.01/TS-01]
func TestAssignRoles_Success(t *testing.T) {
	pub := &mockEventPublisherShared{}
	assigned := []string{}

	svc := NewUserRoleService(
		&urTUserRoleRepo{
			assignFn: func(_ context.Context, _ string, data map[string]interface{}) ([]byte, error) {
				assigned = append(assigned, data["role_id"].(string))
				return []byte{}, nil
			},
		},
		&urTRoleRepo{
			getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
				return []byte{0x80}, nil // role exists
			},
		},
		pub,
	)

	err := svc.AssignRoles(context.Background(), userRoleTestTenantID, "user-1", []string{"role-1", "role-2"})
	assert.NoError(t, err)
	assert.Len(t, assigned, 2)

	found := false
	for _, e := range pub.publishedEvents {
		if e.Event.EventType == "identity.user.roles_assigned" {
			found = true
		}
	}
	assert.True(t, found)
}

// TestAssignRoles_RoleNotFound fails when role does not exist.
// [traces-to: US-FND-02.2.01/TS-02]
func TestAssignRoles_RoleNotFound(t *testing.T) {
	svc := NewUserRoleService(
		&urTUserRoleRepo{},
		&urTRoleRepo{}, // GetByID returns ErrNotFound by default
		&mockEventPublisherShared{},
	)

	err := svc.AssignRoles(context.Background(), userRoleTestTenantID, "user-1", []string{"nonexistent"})
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrRoleNotFound)
}

// TestAssignRoles_EmptyInputs fails with missing fields.
// [traces-to: US-FND-02.2.01/TS-03]
func TestAssignRoles_EmptyInputs(t *testing.T) {
	svc := NewUserRoleService(
		&urTUserRoleRepo{},
		&urTRoleRepo{},
		&mockEventPublisherShared{},
	)

	err := svc.AssignRoles(context.Background(), userRoleTestTenantID, "", []string{"role-1"})
	assert.Error(t, err)

	err = svc.AssignRoles(context.Background(), userRoleTestTenantID, "user-1", nil)
	assert.Error(t, err)
}

// TestRemoveRoles_Success removes roles from a user.
// [traces-to: US-FND-02.2.02/TS-01]
func TestRemoveRoles_Success(t *testing.T) {
	pub := &mockEventPublisherShared{}
	removed := []string{}

	svc := NewUserRoleService(
		&urTUserRoleRepo{
			removeFn: func(_ context.Context, _, _, roleID string) ([]byte, error) {
				removed = append(removed, roleID)
				return []byte{}, nil
			},
		},
		&urTRoleRepo{},
		pub,
	)

	err := svc.RemoveRoles(context.Background(), userRoleTestTenantID, "user-1", []string{"role-1", "role-2"})
	assert.NoError(t, err)
	assert.Len(t, removed, 2)
}

// TestRemoveRoles_NotAssigned silently skips roles that are not assigned.
// [traces-to: US-FND-02.2.02/TS-02]
func TestRemoveRoles_NotAssigned(t *testing.T) {
	pub := &mockEventPublisherShared{}
	svc := NewUserRoleService(
		&urTUserRoleRepo{
			removeFn: func(_ context.Context, _, _, _ string) ([]byte, error) {
				return nil, errors.ErrNotFound
			},
		},
		&urTRoleRepo{},
		pub,
	)

	err := svc.RemoveRoles(context.Background(), userRoleTestTenantID, "user-1", []string{"nonexistent-role"})
	assert.NoError(t, err, "should succeed even if roles are not assigned")
}
