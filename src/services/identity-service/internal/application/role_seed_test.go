// Package application tests seed role creation and permission assignment.
// [traces-to: US-FND-03.0.01]
// [traces-to: US-FND-03.0.02]
package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/identity-service/internal/domain"
)

// mockRoleRepo is a test double for ports.RoleRepository.
type mockRoleRepo struct {
	createdRoles []map[string]interface{}
	listResult   []byte
	listErr      error
}

func (m *mockRoleRepo) Create(_ context.Context, _ string, data map[string]interface{}) ([]byte, error) {
	m.createdRoles = append(m.createdRoles, data)
	return nil, nil
}

func (m *mockRoleRepo) GetByID(_ context.Context, _, _ string) ([]byte, error) {
	return nil, nil
}

func (m *mockRoleRepo) Update(_ context.Context, _, _ string, _ map[string]interface{}, _ int) ([]byte, error) {
	return nil, nil
}

func (m *mockRoleRepo) List(_ context.Context, _ string, _, _ int) ([]byte, error) {
	return m.listResult, m.listErr
}

// mockPermRepo is a test double for ports.PermissionRepository.
type mockPermRepo struct{}

func (m *mockPermRepo) List(_ context.Context, _ string) ([]byte, error) {
	return nil, nil
}

func (m *mockPermRepo) ResolveForUser(_ context.Context, _, _ string) ([]byte, error) {
	return nil, nil
}

// mockUserRoleRepo is a test double for ports.UserRoleRepository.
type mockUserRoleRepo struct{}

func (m *mockUserRoleRepo) Assign(_ context.Context, _ string, _ map[string]interface{}) ([]byte, error) {
	return nil, nil
}

func (m *mockUserRoleRepo) Remove(_ context.Context, _, _, _ string) ([]byte, error) {
	return nil, nil
}

func (m *mockUserRoleRepo) ListByUser(_ context.Context, _, _ string) ([]byte, error) {
	return nil, nil
}

func (m *mockUserRoleRepo) ListByRole(_ context.Context, _, _ string) ([]byte, error) {
	return nil, nil
}

// seedMockPublisher tracks published events for seed tests.
type seedMockPublisher struct {
	events []*publishedEvent
}

func (m *seedMockPublisher) PublishEvent(_ context.Context, subject string, event *natspkg.NATSEvent) error {
	m.events = append(m.events, &publishedEvent{Subject: subject, Event: event})
	return nil
}

// mockSeedRepo is a test double for ports.SeedRepository.
type mockSeedRepo struct {
	existingRoleNames map[string]bool
	createdPerms      []map[string]interface{}
}

func (m *mockSeedRepo) CreateRoleBatch(_ context.Context, _ string, roles []map[string]interface{}) ([]byte, error) {
	return nil, nil
}

func (m *mockSeedRepo) CreatePermissionBatch(_ context.Context, _ string, perms []map[string]interface{}) ([]byte, error) {
	m.createdPerms = append(m.createdPerms, perms...)
	return nil, nil
}

func (m *mockSeedRepo) RoleExistsByName(_ context.Context, _ string, name string) (bool, error) {
	return m.existingRoleNames[name], nil
}

// mockRolePermRepo is a test double for ports.RolePermissionRepository.
type mockRolePermRepo struct {
	assignments map[string][]string // roleID -> permIDs
}

func (m *mockRolePermRepo) BatchAssign(_ context.Context, _ string, roleID string, permIDs []string) error {
	if m.assignments == nil {
		m.assignments = make(map[string][]string)
	}
	m.assignments[roleID] = append(m.assignments[roleID], permIDs...)
	return nil
}

func (m *mockRolePermRepo) ListByRole(_ context.Context, _, _ string) ([]byte, error) {
	return nil, nil
}

// TestSeedRoles_NewTenant_CreatesThreeRoles verifies that SeedDefaultRoles creates
// exactly 3 roles for a new tenant.
// TS-01 from US-FND-03.0.01
func TestSeedRoles_NewTenant_CreatesThreeRoles(t *testing.T) {
	roleRepo := &mockRoleRepo{}
	seedRepo := &mockSeedRepo{existingRoleNames: map[string]bool{}}
	permRepo := &mockRolePermRepo{}
	pub := &seedMockPublisher{}

	svc := NewRoleService(roleRepo, &mockPermRepo{}, &mockUserRoleRepo{}, pub,
		WithSeedRepo(seedRepo),
		WithRolePermRepo(permRepo),
	)

	err := svc.SeedDefaultRoles(context.Background(), "tenant-new-1")
	require.NoError(t, err)

	// Verify 3 roles were created
	assert.Len(t, roleRepo.createdRoles, 3, "should create exactly 3 seed roles")

	// Verify role names
	names := make(map[string]bool)
	for _, r := range roleRepo.createdRoles {
		name, _ := r["name"].(string)
		names[name] = true
		// All seed roles should be marked as seed
		assert.Equal(t, true, r["is_seed"], "role %s should be marked as seed", name)
		assert.Equal(t, "active", r["status"], "role %s should be active", name)
		assert.Equal(t, 1, r["version"], "role %s should have version 1", name)
	}

	assert.True(t, names[domain.RoleAdmin], "should create Admin role")
	assert.True(t, names[domain.RoleAgent], "should create Agent role")
	assert.True(t, names[domain.RoleRequester], "should create Requester role")
}

// TestSeedRoles_ExistingRoles_Idempotent verifies idempotency -- if roles already
// exist, SeedDefaultRoles should not create duplicates.
// TS-02 from US-FND-03.0.01
func TestSeedRoles_ExistingRoles_Idempotent(t *testing.T) {
	roleRepo := &mockRoleRepo{}
	seedRepo := &mockSeedRepo{existingRoleNames: map[string]bool{
		domain.RoleAdmin:     true,
		domain.RoleAgent:     true,
		domain.RoleRequester: true,
	}}
	pub := &seedMockPublisher{}

	svc := NewRoleService(roleRepo, &mockPermRepo{}, &mockUserRoleRepo{}, pub,
		WithSeedRepo(seedRepo),
	)

	err := svc.SeedDefaultRoles(context.Background(), "tenant-existing-1")
	require.NoError(t, err)

	// No roles should be created because all exist
	assert.Len(t, roleRepo.createdRoles, 0, "should not create roles when they already exist")
	// No events should be published
	assert.Len(t, pub.events, 0, "should not publish events when roles already exist")
}

// TestSeedRoles_PartialExisting_CreatesOnlyMissing verifies that only missing
// roles are created when some already exist.
func TestSeedRoles_PartialExisting_CreatesOnlyMissing(t *testing.T) {
	roleRepo := &mockRoleRepo{}
	seedRepo := &mockSeedRepo{existingRoleNames: map[string]bool{
		domain.RoleAdmin: true, // Admin already exists
	}}
	permRepo := &mockRolePermRepo{}
	pub := &seedMockPublisher{}

	svc := NewRoleService(roleRepo, &mockPermRepo{}, &mockUserRoleRepo{}, pub,
		WithSeedRepo(seedRepo),
		WithRolePermRepo(permRepo),
	)

	err := svc.SeedDefaultRoles(context.Background(), "tenant-partial-1")
	require.NoError(t, err)

	// Only Agent and Requester should be created
	assert.Len(t, roleRepo.createdRoles, 2, "should create only 2 missing roles")

	names := make([]string, 0)
	for _, r := range roleRepo.createdRoles {
		name, _ := r["name"].(string)
		names = append(names, name)
	}
	assert.Contains(t, names, domain.RoleAgent)
	assert.Contains(t, names, domain.RoleRequester)
	assert.NotContains(t, names, domain.RoleAdmin)
}

// TestSeedRoles_EmptyTenantID_ReturnsError verifies validation.
func TestSeedRoles_EmptyTenantID_ReturnsError(t *testing.T) {
	pub := &seedMockPublisher{}
	svc := NewRoleService(&mockRoleRepo{}, &mockPermRepo{}, &mockUserRoleRepo{}, pub)

	err := svc.SeedDefaultRoles(context.Background(), "")
	assert.Error(t, err, "should reject empty tenant_id")
}

// TestSeedRoles_PublishesEvents verifies domain events are published for created roles.
func TestSeedRoles_PublishesEvents(t *testing.T) {
	roleRepo := &mockRoleRepo{}
	seedRepo := &mockSeedRepo{existingRoleNames: map[string]bool{}}
	permRepo := &mockRolePermRepo{}
	pub := &seedMockPublisher{}

	svc := NewRoleService(roleRepo, &mockPermRepo{}, &mockUserRoleRepo{}, pub,
		WithSeedRepo(seedRepo),
		WithRolePermRepo(permRepo),
	)

	err := svc.SeedDefaultRoles(context.Background(), "tenant-events-1")
	require.NoError(t, err)

	// Should have: 3 role.created + 3 permission.seeded + 1 role.seeded = 7 events
	assert.GreaterOrEqual(t, len(pub.events), 4, "should publish events for created roles")

	// Check that role.seeded event was published
	hasSeededEvent := false
	for _, e := range pub.events {
		if e.Event.EventType == "identity.role.seeded" {
			hasSeededEvent = true
		}
	}
	assert.True(t, hasSeededEvent, "should publish role.seeded aggregate event")
}

// TestSeedPermissions_AdminRole_HasAllPermissions verifies admin gets full perms.
// TS-01 from US-FND-03.0.02
func TestSeedPermissions_AdminRole_HasAllPermissions(t *testing.T) {
	roleRepo := &mockRoleRepo{}
	seedRepo := &mockSeedRepo{existingRoleNames: map[string]bool{}}
	permRepo := &mockRolePermRepo{}
	pub := &seedMockPublisher{}

	svc := NewRoleService(roleRepo, &mockPermRepo{}, &mockUserRoleRepo{}, pub,
		WithSeedRepo(seedRepo),
		WithRolePermRepo(permRepo),
	)

	err := svc.SeedDefaultRoles(context.Background(), "tenant-admin-perms")
	require.NoError(t, err)

	// Find the Admin role ID
	var adminRoleID string
	for _, r := range roleRepo.createdRoles {
		if r["name"] == domain.RoleAdmin {
			adminRoleID, _ = r["id"].(string)
			break
		}
	}
	require.NotEmpty(t, adminRoleID, "Admin role should have been created")

	// Admin should have many permissions (full access)
	adminPerms := permRepo.assignments[adminRoleID]
	assert.NotEmpty(t, adminPerms, "Admin should have permissions assigned")
	// Admin has permissions for all modules * resources * actions
	assert.Greater(t, len(adminPerms), 50, "Admin should have comprehensive permissions")
}

// TestSeedPermissions_AgentRole_HasAgentPermissions verifies agent-specific perms.
// TS-02 from US-FND-03.0.02
func TestSeedPermissions_AgentRole_HasAgentPermissions(t *testing.T) {
	roleRepo := &mockRoleRepo{}
	seedRepo := &mockSeedRepo{existingRoleNames: map[string]bool{}}
	permRepo := &mockRolePermRepo{}
	pub := &seedMockPublisher{}

	svc := NewRoleService(roleRepo, &mockPermRepo{}, &mockUserRoleRepo{}, pub,
		WithSeedRepo(seedRepo),
		WithRolePermRepo(permRepo),
	)

	err := svc.SeedDefaultRoles(context.Background(), "tenant-agent-perms")
	require.NoError(t, err)

	// Find the Agent role ID
	var agentRoleID string
	for _, r := range roleRepo.createdRoles {
		if r["name"] == domain.RoleAgent {
			agentRoleID, _ = r["id"].(string)
			break
		}
	}
	require.NotEmpty(t, agentRoleID, "Agent role should have been created")

	agentPerms := permRepo.assignments[agentRoleID]
	assert.NotEmpty(t, agentPerms, "Agent should have permissions assigned")

	// Agent should have more perms than requester but fewer than admin
	var adminRoleID, requesterRoleID string
	for _, r := range roleRepo.createdRoles {
		if r["name"] == domain.RoleAdmin {
			adminRoleID, _ = r["id"].(string)
		}
		if r["name"] == domain.RoleRequester {
			requesterRoleID, _ = r["id"].(string)
		}
	}
	adminPerms := permRepo.assignments[adminRoleID]
	requesterPerms := permRepo.assignments[requesterRoleID]

	assert.Less(t, len(agentPerms), len(adminPerms), "Agent should have fewer perms than Admin")
	assert.Greater(t, len(agentPerms), len(requesterPerms), "Agent should have more perms than Requester")
}

// TestSeedPermissions_EndUserRole_HasLimitedPermissions verifies requester limitation.
// TS-03 from US-FND-03.0.02
func TestSeedPermissions_EndUserRole_HasLimitedPermissions(t *testing.T) {
	roleRepo := &mockRoleRepo{}
	seedRepo := &mockSeedRepo{existingRoleNames: map[string]bool{}}
	permRepo := &mockRolePermRepo{}
	pub := &seedMockPublisher{}

	svc := NewRoleService(roleRepo, &mockPermRepo{}, &mockUserRoleRepo{}, pub,
		WithSeedRepo(seedRepo),
		WithRolePermRepo(permRepo),
	)

	err := svc.SeedDefaultRoles(context.Background(), "tenant-requester-perms")
	require.NoError(t, err)

	var requesterRoleID string
	for _, r := range roleRepo.createdRoles {
		if r["name"] == domain.RoleRequester {
			requesterRoleID, _ = r["id"].(string)
			break
		}
	}
	require.NotEmpty(t, requesterRoleID, "Requester role should have been created")

	requesterPerms := permRepo.assignments[requesterRoleID]
	assert.NotEmpty(t, requesterPerms, "Requester should have some permissions")
	// Requester should have limited permissions (less than 20)
	assert.Less(t, len(requesterPerms), 20, "Requester should have limited permissions")
}

// TestSeedRoles_FallbackCheckRoleExists verifies the fallback path when seedRepo
// is nil -- it uses roleRepo.List to check for existing roles.
func TestSeedRoles_FallbackCheckRoleExists(t *testing.T) {
	// Create a columnar result that contains the Admin role
	type columnarResult struct {
		Columns []string        `msgpack:"columns"`
		Rows    [][]interface{} `msgpack:"rows"`
		Total   int             `msgpack:"total"`
	}
	result := columnarResult{
		Columns: []string{"id", "name", "status"},
		Rows: [][]interface{}{
			{"role-1", domain.RoleAdmin, "active"},
		},
		Total: 1,
	}
	listData, err := msgpack.Marshal(result)
	require.NoError(t, err)

	roleRepo := &mockRoleRepo{listResult: listData}
	pub := &seedMockPublisher{}

	svc := NewRoleService(roleRepo, &mockPermRepo{}, &mockUserRoleRepo{}, pub)

	err = svc.SeedDefaultRoles(context.Background(), "tenant-fallback")
	require.NoError(t, err)

	// Admin exists via list fallback, so only Agent and Requester should be created
	assert.Len(t, roleRepo.createdRoles, 2, "should only create missing roles via fallback")

	names := make([]string, 0)
	for _, r := range roleRepo.createdRoles {
		name, _ := r["name"].(string)
		names = append(names, name)
	}
	assert.Contains(t, names, domain.RoleAgent)
	assert.Contains(t, names, domain.RoleRequester)
}
