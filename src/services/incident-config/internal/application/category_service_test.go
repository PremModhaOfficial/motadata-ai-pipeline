// Package application tests for incident-config category operations.
// [traces-to: US-INC-02.1.01, US-INC-02.1.02, US-INC-02.1.03, US-INC-02.1.04, US-INC-02.1.05, US-INC-02.1.06, US-INC-02.2.04]
package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "github.com/motadata/platform/pkg/errors"
	dalclient "github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-config/internal/domain"
)

// --- Mock Category Repo ---

type mockCategoryRepo struct {
	nodes    map[string]*domain.CategoryNode
	allNodes []domain.CategoryNode
	settings map[string]*domain.CategorySetting
}

func newMockCategoryRepo() *mockCategoryRepo {
	return &mockCategoryRepo{
		nodes:    make(map[string]*domain.CategoryNode),
		settings: make(map[string]*domain.CategorySetting),
	}
}

func (m *mockCategoryRepo) Create(_ context.Context, node *domain.CategoryNode) error {
	m.nodes[node.ID] = node
	m.allNodes = append(m.allNodes, *node)
	return nil
}

func (m *mockCategoryRepo) GetByID(_ context.Context, id string) (*domain.CategoryNode, error) {
	n, ok := m.nodes[id]
	if !ok {
		return nil, apperrors.NewNotFound("category", id)
	}
	return n, nil
}

func (m *mockCategoryRepo) Update(_ context.Context, node *domain.CategoryNode) error {
	m.nodes[node.ID] = node
	return nil
}

func (m *mockCategoryRepo) List(_ context.Context, _ *domain.CategoryFilter) (*dalclient.Result, error) {
	return &dalclient.Result{Total: int64(len(m.nodes))}, nil
}

func (m *mockCategoryRepo) ListAll(_ context.Context) ([]domain.CategoryNode, error) {
	return m.allNodes, nil
}

func (m *mockCategoryRepo) HasChildren(_ context.Context, id string) (bool, error) {
	for _, n := range m.allNodes {
		if n.ParentID == id {
			return true, nil
		}
	}
	return false, nil
}

func (m *mockCategoryRepo) Reorder(_ context.Context, _ []domain.ReorderItem) error {
	return nil
}

func (m *mockCategoryRepo) GetSetting(_ context.Context, key string) (*domain.CategorySetting, error) {
	s, ok := m.settings[key]
	if !ok {
		return nil, apperrors.NewNotFound("setting", key)
	}
	return s, nil
}

func (m *mockCategoryRepo) UpdateSetting(_ context.Context, key, value, updatedBy string) error {
	m.settings[key] = &domain.CategorySetting{Key: key, Value: value, UpdatedBy: updatedBy}
	return nil
}

// --- Mock Config Publisher ---

type mockConfigPublisher struct {
	categoryCreated  int
	categoryUpdated  int
	categoryArchived int
	settingChanged   int
}

func (m *mockConfigPublisher) PublishCategoryCreated(_ context.Context, _ *domain.CategoryNode) error {
	m.categoryCreated++
	return nil
}

func (m *mockConfigPublisher) PublishCategoryUpdated(_ context.Context, _ *domain.CategoryNode) error {
	m.categoryUpdated++
	return nil
}

func (m *mockConfigPublisher) PublishCategoryArchived(_ context.Context, _, _ string) error {
	m.categoryArchived++
	return nil
}

func (m *mockConfigPublisher) PublishFieldCreated(_ context.Context, _ *domain.CustomFieldDefinition) error {
	return nil
}
func (m *mockConfigPublisher) PublishFieldUpdated(_ context.Context, _ *domain.CustomFieldDefinition) error {
	return nil
}
func (m *mockConfigPublisher) PublishFieldDeactivated(_ context.Context, _, _ string) error {
	return nil
}
func (m *mockConfigPublisher) PublishSettingChanged(_ context.Context, _, _, _ string) error {
	m.settingChanged++
	return nil
}

// --- Helpers ---

func configTestCtx() context.Context {
	ctx := context.Background()
	ctx = tenant.WithTenantID(ctx, "a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	ctx = tenant.WithUserID(ctx, "user-001")
	return ctx
}

// --- Tests ---

// TestCategoryCreate_HappyPath verifies category creation.
// [traces-to: US-INC-02.1.01]
func TestCategoryCreate_HappyPath(t *testing.T) {
	repo := newMockCategoryRepo()
	pub := &mockConfigPublisher{}
	svc := NewCategoryService(repo, pub)

	node := &domain.CategoryNode{Name: "Hardware"}
	result, err := svc.Create(configTestCtx(), node)
	require.NoError(t, err)
	assert.NotEmpty(t, result.ID)
	assert.Equal(t, "Hardware", result.Name)
	assert.Equal(t, 1, result.Version)
	assert.Equal(t, 1, pub.categoryCreated)
}

// TestCategoryCreate_MissingName verifies validation for missing name.
// [traces-to: US-INC-02.1.01]
func TestCategoryCreate_MissingName(t *testing.T) {
	repo := newMockCategoryRepo()
	svc := NewCategoryService(repo, nil)

	node := &domain.CategoryNode{}
	_, err := svc.Create(configTestCtx(), node)
	require.Error(t, err)
	assert.True(t, apperrors.Is(err, apperrors.ErrValidation))
}

// TestCategoryCreate_NoTenant verifies error when tenant missing.
// [traces-to: US-INC-02.1.01]
func TestCategoryCreate_NoTenant(t *testing.T) {
	repo := newMockCategoryRepo()
	svc := NewCategoryService(repo, nil)

	node := &domain.CategoryNode{Name: "Test"}
	_, err := svc.Create(context.Background(), node)
	require.Error(t, err)
}

// TestCategoryUpdate_HappyPath verifies category name update.
// [traces-to: US-INC-02.1.02]
func TestCategoryUpdate_HappyPath(t *testing.T) {
	repo := newMockCategoryRepo()
	pub := &mockConfigPublisher{}
	svc := NewCategoryService(repo, pub)

	node := &domain.CategoryNode{Name: "Hardware"}
	created, err := svc.Create(configTestCtx(), node)
	require.NoError(t, err)

	updated, err := svc.Update(configTestCtx(), created.ID, "Software")
	require.NoError(t, err)
	assert.Equal(t, "Software", updated.Name)
	assert.Equal(t, 2, updated.Version)
	assert.Equal(t, 1, pub.categoryUpdated)
}

// TestCategoryUpdate_NotFound verifies error for missing category.
// [traces-to: US-INC-02.1.02]
func TestCategoryUpdate_NotFound(t *testing.T) {
	repo := newMockCategoryRepo()
	svc := NewCategoryService(repo, nil)

	_, err := svc.Update(configTestCtx(), "nonexistent", "New Name")
	require.Error(t, err)
}

// TestCategoryArchive_HappyPath verifies category archival.
// [traces-to: US-INC-02.1.04]
func TestCategoryArchive_HappyPath(t *testing.T) {
	repo := newMockCategoryRepo()
	pub := &mockConfigPublisher{}
	svc := NewCategoryService(repo, pub)

	node := &domain.CategoryNode{Name: "Old Category"}
	created, err := svc.Create(configTestCtx(), node)
	require.NoError(t, err)

	err = svc.Archive(configTestCtx(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, pub.categoryArchived)

	// Verify it is now archived
	archived := repo.nodes[created.ID]
	assert.True(t, archived.IsArchived)
}

// TestCategoryArchive_WithChildren verifies error when archiving parent.
// [traces-to: US-INC-02.1.04]
func TestCategoryArchive_WithChildren(t *testing.T) {
	repo := newMockCategoryRepo()
	svc := NewCategoryService(repo, nil)

	parent := &domain.CategoryNode{Name: "Parent"}
	created, err := svc.Create(configTestCtx(), parent)
	require.NoError(t, err)

	child := &domain.CategoryNode{Name: "Child", ParentID: created.ID}
	_, err = svc.Create(configTestCtx(), child)
	require.NoError(t, err)

	err = svc.Archive(configTestCtx(), created.ID)
	require.Error(t, err)
	assert.True(t, apperrors.Is(err, apperrors.ErrValidation))
}

// TestCategoryGetTree_BuildsHierarchy verifies tree construction.
// [traces-to: US-INC-02.1.05]
func TestCategoryGetTree_BuildsHierarchy(t *testing.T) {
	repo := newMockCategoryRepo()
	svc := NewCategoryService(repo, nil)

	parent := &domain.CategoryNode{Name: "Parent"}
	created, err := svc.Create(configTestCtx(), parent)
	require.NoError(t, err)

	child := &domain.CategoryNode{Name: "Child", ParentID: created.ID}
	_, err = svc.Create(configTestCtx(), child)
	require.NoError(t, err)

	tree, err := svc.GetTree(configTestCtx(), "")
	require.NoError(t, err)
	assert.Len(t, tree, 1)
	assert.Equal(t, "Parent", tree[0].Name)
	assert.Len(t, tree[0].Children, 1)
	assert.Equal(t, "Child", tree[0].Children[0].Name)
}

// TestCategoryList_ReturnsResult verifies list returns DAL result.
// [traces-to: US-INC-02.1.03]
func TestCategoryList_ReturnsResult(t *testing.T) {
	repo := newMockCategoryRepo()
	svc := NewCategoryService(repo, nil)

	// Create a node so the count is non-zero
	node := &domain.CategoryNode{Name: "Item"}
	_, err := svc.Create(configTestCtx(), node)
	require.NoError(t, err)

	result, err := svc.List(configTestCtx(), &domain.CategoryFilter{Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
}

// TestCategoryReorder verifies reorder delegates correctly.
// [traces-to: US-INC-02.1.06]
func TestCategoryReorder(t *testing.T) {
	repo := newMockCategoryRepo()
	svc := NewCategoryService(repo, nil)

	err := svc.Reorder(configTestCtx(), []domain.ReorderItem{
		{ID: "cat-1", SortOrder: 1},
		{ID: "cat-2", SortOrder: 2},
	})
	require.NoError(t, err)
}

// TestCategoryUpdateSetting verifies setting update and event publication.
// [traces-to: US-INC-02.2.04]
func TestCategoryUpdateSetting(t *testing.T) {
	repo := newMockCategoryRepo()
	pub := &mockConfigPublisher{}
	svc := NewCategoryService(repo, pub)

	result, err := svc.UpdateSetting(configTestCtx(), "require_category", "true")
	require.NoError(t, err)
	assert.Equal(t, "true", result.Value)
	assert.Equal(t, 1, pub.settingChanged)
}
