// Package application tests for incident-collab watcher operations.
// [traces-to: US-INC-04.3.01, US-INC-04.3.02, US-INC-04.3.03]
package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

// --- Mock Watcher Repo ---

type mockWatcherRepo struct {
	watchers map[string]*domain.Watcher
}

func newMockWatcherRepo() *mockWatcherRepo {
	return &mockWatcherRepo{watchers: make(map[string]*domain.Watcher)}
}

func (m *mockWatcherRepo) Add(_ context.Context, watcher *domain.Watcher) error {
	key := watcher.IncidentID + ":" + watcher.UserID
	m.watchers[key] = watcher
	return nil
}

func (m *mockWatcherRepo) Remove(_ context.Context, incidentID, userID string) error {
	key := incidentID + ":" + userID
	delete(m.watchers, key)
	return nil
}

func (m *mockWatcherRepo) ListByIncident(_ context.Context, incidentID string) ([]domain.Watcher, error) {
	var result []domain.Watcher
	for _, w := range m.watchers {
		if w.IncidentID == incidentID {
			result = append(result, *w)
		}
	}
	return result, nil
}

func (m *mockWatcherRepo) Exists(_ context.Context, incidentID, userID string) (bool, error) {
	key := incidentID + ":" + userID
	_, ok := m.watchers[key]
	return ok, nil
}

// --- Helpers ---

func watcherTestCtx() context.Context {
	ctx := context.Background()
	ctx = tenant.WithTenantID(ctx, "a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	ctx = tenant.WithUserID(ctx, "user-001")
	return ctx
}

// --- Tests ---

// TestWatcherAdd_HappyPath verifies adding a watcher.
// [traces-to: US-INC-04.3.01]
func TestWatcherAdd_HappyPath(t *testing.T) {
	repo := newMockWatcherRepo()
	pub := &mockCollabPublisher{}
	svc := NewWatcherService(repo, pub)

	result, err := svc.Add(watcherTestCtx(), "inc-001", "user-999")
	require.NoError(t, err)
	assert.NotEmpty(t, result.ID)
	assert.Equal(t, "inc-001", result.IncidentID)
	assert.Equal(t, "user-999", result.UserID)
}

// TestWatcherAdd_Duplicate verifies error when already watching.
// [traces-to: US-INC-04.3.01]
func TestWatcherAdd_Duplicate(t *testing.T) {
	repo := newMockWatcherRepo()
	svc := NewWatcherService(repo, nil)

	_, err := svc.Add(watcherTestCtx(), "inc-001", "user-999")
	require.NoError(t, err)

	_, err = svc.Add(watcherTestCtx(), "inc-001", "user-999")
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrConflict.Code, appErr.Code)
}

// TestWatcherRemove_HappyPath verifies removing a watcher.
// [traces-to: US-INC-04.3.02]
func TestWatcherRemove_HappyPath(t *testing.T) {
	repo := newMockWatcherRepo()
	pub := &mockCollabPublisher{}
	svc := NewWatcherService(repo, pub)

	_, err := svc.Add(watcherTestCtx(), "inc-001", "user-999")
	require.NoError(t, err)

	err = svc.Remove(watcherTestCtx(), "inc-001", "user-999")
	require.NoError(t, err)

	watchers, err := svc.List(watcherTestCtx(), "inc-001")
	require.NoError(t, err)
	assert.Empty(t, watchers)
}

// TestWatcherList_ReturnsAllWatchers verifies listing all watchers.
// [traces-to: US-INC-04.3.03]
func TestWatcherList_ReturnsAllWatchers(t *testing.T) {
	repo := newMockWatcherRepo()
	svc := NewWatcherService(repo, nil)

	_, err := svc.Add(watcherTestCtx(), "inc-001", "user-001")
	require.NoError(t, err)
	_, err = svc.Add(watcherTestCtx(), "inc-001", "user-002")
	require.NoError(t, err)

	watchers, err := svc.List(watcherTestCtx(), "inc-001")
	require.NoError(t, err)
	assert.Len(t, watchers, 2)
}

// TestWatcherAdd_NoTenant verifies error when tenant missing.
// [traces-to: US-INC-04.3.01]
func TestWatcherAdd_NoTenant(t *testing.T) {
	repo := newMockWatcherRepo()
	svc := NewWatcherService(repo, nil)

	_, err := svc.Add(context.Background(), "inc-001", "user-001")
	require.Error(t, err)
}
