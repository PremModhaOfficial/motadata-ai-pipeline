// Package application tests group service logic.
// [traces-to: US-FND-02.2.03, US-FND-02.2.04]
package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/services/identity-service/internal/domain"
)

const groupTestTenantID = "t-group-001"

// --- Mocks for group tests ---

type mockGroupRepo struct {
	createFn  func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	getByIDFn func(ctx context.Context, tenantID, groupID string) ([]byte, error)
	updateFn  func(ctx context.Context, tenantID, groupID string, data map[string]interface{}, version int) ([]byte, error)
	deleteFn  func(ctx context.Context, tenantID, groupID string) ([]byte, error)
	listFn    func(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
}

func (m *mockGroupRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	if m.createFn != nil {
		return m.createFn(ctx, tenantID, data)
	}
	return []byte{}, nil
}
func (m *mockGroupRepo) GetByID(ctx context.Context, tenantID, groupID string) ([]byte, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, tenantID, groupID)
	}
	return nil, errors.ErrNotFound
}
func (m *mockGroupRepo) Update(ctx context.Context, tenantID, groupID string, data map[string]interface{}, version int) ([]byte, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, tenantID, groupID, data, version)
	}
	return []byte{}, nil
}
func (m *mockGroupRepo) Delete(ctx context.Context, tenantID, groupID string) ([]byte, error) {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, tenantID, groupID)
	}
	return []byte{}, nil
}
func (m *mockGroupRepo) List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	if m.listFn != nil {
		return m.listFn(ctx, tenantID, page, pageSize)
	}
	return []byte{}, nil
}

type mockMembershipRepo struct {
	addFn         func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	removeFn      func(ctx context.Context, tenantID, groupID, userID string) ([]byte, error)
	listByGroupFn func(ctx context.Context, tenantID, groupID string) ([]byte, error)
}

func (m *mockMembershipRepo) Add(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	if m.addFn != nil {
		return m.addFn(ctx, tenantID, data)
	}
	return []byte{}, nil
}
func (m *mockMembershipRepo) Remove(ctx context.Context, tenantID, groupID, userID string) ([]byte, error) {
	if m.removeFn != nil {
		return m.removeFn(ctx, tenantID, groupID, userID)
	}
	return []byte{}, nil
}
func (m *mockMembershipRepo) ListByGroup(ctx context.Context, tenantID, groupID string) ([]byte, error) {
	if m.listByGroupFn != nil {
		return m.listByGroupFn(ctx, tenantID, groupID)
	}
	return []byte{}, nil
}

type mockGroupRoleRepo struct {
	setFn         func(ctx context.Context, tenantID, groupID string, roleIDs []string) ([]byte, error)
	listByGroupFn func(ctx context.Context, tenantID, groupID string) ([]byte, error)
}

func (m *mockGroupRoleRepo) Set(ctx context.Context, tenantID, groupID string, roleIDs []string) ([]byte, error) {
	if m.setFn != nil {
		return m.setFn(ctx, tenantID, groupID, roleIDs)
	}
	return nil, nil
}
func (m *mockGroupRoleRepo) ListByGroup(ctx context.Context, tenantID, groupID string) ([]byte, error) {
	if m.listByGroupFn != nil {
		return m.listByGroupFn(ctx, tenantID, groupID)
	}
	return nil, nil
}

// TestCreateGroup_Success creates a group with valid data.
// [traces-to: US-FND-02.2.03/TS-01]
func TestCreateGroup_Success(t *testing.T) {
	pub := &mockEventPublisherShared{}
	svc := NewGroupService(
		&mockGroupRepo{},
		&mockMembershipRepo{},
		&mockGroupRoleRepo{},
		pub,
	)

	data := map[string]interface{}{
		"name":        "Engineering",
		"description": "Engineering team",
	}
	_, err := svc.CreateGroup(context.Background(), groupTestTenantID, data)
	assert.NoError(t, err)

	// Check event published
	found := false
	for _, e := range pub.publishedEvents {
		if e.Event.EventType == "identity.group.created" {
			found = true
		}
	}
	assert.True(t, found)
}

// TestCreateGroup_InvalidName fails with too-short name.
// [traces-to: US-FND-02.2.03/TS-02]
func TestCreateGroup_InvalidName(t *testing.T) {
	svc := NewGroupService(
		&mockGroupRepo{},
		&mockMembershipRepo{},
		&mockGroupRoleRepo{},
		&mockEventPublisherShared{},
	)

	data := map[string]interface{}{"name": "X"}
	_, err := svc.CreateGroup(context.Background(), groupTestTenantID, data)
	assert.Error(t, err)
}

// TestDeleteGroup_Success deletes an existing group.
// [traces-to: US-FND-02.2.03/TS-03]
func TestDeleteGroup_Success(t *testing.T) {
	pub := &mockEventPublisherShared{}
	svc := NewGroupService(
		&mockGroupRepo{
			getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
				return []byte{0x80}, nil // minimal msgpack map
			},
		},
		&mockMembershipRepo{},
		&mockGroupRoleRepo{},
		pub,
	)

	err := svc.DeleteGroup(context.Background(), groupTestTenantID, "grp-1")
	assert.NoError(t, err)
}

// TestDeleteGroup_NotFound fails when group does not exist.
// [traces-to: US-FND-02.2.03/TS-04]
func TestDeleteGroup_NotFound(t *testing.T) {
	svc := NewGroupService(
		&mockGroupRepo{}, // GetByID returns ErrNotFound by default
		&mockMembershipRepo{},
		&mockGroupRoleRepo{},
		&mockEventPublisherShared{},
	)

	err := svc.DeleteGroup(context.Background(), groupTestTenantID, "nonexistent")
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrGroupNotFound)
}

// TestAddMember_Success adds a user to a group.
// [traces-to: US-FND-02.2.04/TS-01]
func TestAddMember_Success(t *testing.T) {
	pub := &mockEventPublisherShared{}
	svc := NewGroupService(
		&mockGroupRepo{},
		&mockMembershipRepo{},
		&mockGroupRoleRepo{},
		pub,
	)

	_, err := svc.AddMember(context.Background(), groupTestTenantID, "grp-1", "user-1")
	assert.NoError(t, err)

	found := false
	for _, e := range pub.publishedEvents {
		if e.Event.EventType == "identity.group.member_added" {
			found = true
		}
	}
	assert.True(t, found)
}

// TestRemoveMember_Success removes a user from a group.
// [traces-to: US-FND-02.2.04/TS-02]
func TestRemoveMember_Success(t *testing.T) {
	pub := &mockEventPublisherShared{}
	svc := NewGroupService(
		&mockGroupRepo{},
		&mockMembershipRepo{},
		&mockGroupRoleRepo{},
		pub,
	)

	err := svc.RemoveMember(context.Background(), groupTestTenantID, "grp-1", "user-1")
	assert.NoError(t, err)
}

// TestSetRoles_Success sets roles on a group.
// [traces-to: US-FND-02.2.03/TS-05]
func TestSetRoles_Success(t *testing.T) {
	pub := &mockEventPublisherShared{}
	svc := NewGroupService(
		&mockGroupRepo{},
		&mockMembershipRepo{},
		&mockGroupRoleRepo{},
		pub,
	)

	_, err := svc.SetRoles(context.Background(), groupTestTenantID, "grp-1", []string{"role-1", "role-2"})
	assert.NoError(t, err)

	found := false
	for _, e := range pub.publishedEvents {
		if e.Event.EventType == "identity.group.roles_updated" {
			found = true
		}
	}
	assert.True(t, found)
}
