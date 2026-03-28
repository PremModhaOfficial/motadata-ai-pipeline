// Package application tests for incident-collab worklog operations.
// [traces-to: US-INC-04.2.01, US-INC-04.2.02, US-INC-04.2.03, US-INC-04.2.04]
package application

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

// --- Mock Worklog Repo ---

type mockWorklogRepo struct {
	entries map[string]*domain.WorklogEntry
}

func newMockWorklogRepo() *mockWorklogRepo {
	return &mockWorklogRepo{entries: make(map[string]*domain.WorklogEntry)}
}

func (m *mockWorklogRepo) Create(_ context.Context, entry *domain.WorklogEntry) error {
	m.entries[entry.ID] = entry
	return nil
}

func (m *mockWorklogRepo) GetByID(_ context.Context, id string) (*domain.WorklogEntry, error) {
	e, ok := m.entries[id]
	if !ok {
		return nil, apperrors.NewNotFound("worklog", id)
	}
	return e, nil
}

func (m *mockWorklogRepo) Update(_ context.Context, entry *domain.WorklogEntry) error {
	m.entries[entry.ID] = entry
	return nil
}

func (m *mockWorklogRepo) Delete(_ context.Context, id string) error {
	delete(m.entries, id)
	return nil
}

func (m *mockWorklogRepo) ListByIncident(_ context.Context, incidentID string) ([]domain.WorklogEntry, error) {
	var result []domain.WorklogEntry
	for _, e := range m.entries {
		if e.IncidentID == incidentID {
			result = append(result, *e)
		}
	}
	return result, nil
}

// --- Helpers ---

func worklogTestCtx() context.Context {
	ctx := context.Background()
	ctx = tenant.WithTenantID(ctx, "a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	ctx = tenant.WithUserID(ctx, "agent-001")
	return ctx
}

// --- Tests ---

// TestWorklogAdd_HappyPath verifies worklog creation.
// [traces-to: US-INC-04.2.01]
func TestWorklogAdd_HappyPath(t *testing.T) {
	repo := newMockWorklogRepo()
	pub := &mockCollabPublisher{}
	svc := NewWorklogService(repo, pub)

	entry := &domain.WorklogEntry{
		IncidentID:  "inc-001",
		Hours:       2,
		Minutes:     30,
		WorkDate:    time.Now().UTC(),
		Description: "Investigated root cause",
	}

	result, err := svc.Add(worklogTestCtx(), entry)
	require.NoError(t, err)
	assert.NotEmpty(t, result.ID)
	assert.Equal(t, "agent-001", result.AgentID)
	assert.Equal(t, 2, result.Hours)
	assert.Equal(t, 30, result.Minutes)
	assert.Equal(t, 1, result.Version)
}

// TestWorklogAdd_ZeroTime verifies validation for zero time.
// [traces-to: US-INC-04.2.01]
func TestWorklogAdd_ZeroTime(t *testing.T) {
	repo := newMockWorklogRepo()
	svc := NewWorklogService(repo, nil)

	entry := &domain.WorklogEntry{
		IncidentID: "inc-001",
		Hours:      0,
		Minutes:    0,
	}

	_, err := svc.Add(worklogTestCtx(), entry)
	require.Error(t, err)
	assert.True(t, apperrors.Is(err, apperrors.ErrValidation))
}

// TestWorklogAdd_NegativeMinutes verifies validation for negative minutes.
// [traces-to: US-INC-04.2.01]
func TestWorklogAdd_NegativeMinutes(t *testing.T) {
	repo := newMockWorklogRepo()
	svc := NewWorklogService(repo, nil)

	entry := &domain.WorklogEntry{
		IncidentID: "inc-001",
		Hours:      1,
		Minutes:    -5,
	}

	_, err := svc.Add(worklogTestCtx(), entry)
	require.Error(t, err)
}

// TestWorklogAdd_MinutesOver59 verifies validation for minutes >= 60.
// [traces-to: US-INC-04.2.01]
func TestWorklogAdd_MinutesOver59(t *testing.T) {
	repo := newMockWorklogRepo()
	svc := NewWorklogService(repo, nil)

	entry := &domain.WorklogEntry{
		IncidentID: "inc-001",
		Hours:      1,
		Minutes:    60,
	}

	_, err := svc.Add(worklogTestCtx(), entry)
	require.Error(t, err)
}

// TestWorklogUpdate_HappyPath verifies worklog update.
// [traces-to: US-INC-04.2.02]
func TestWorklogUpdate_HappyPath(t *testing.T) {
	repo := newMockWorklogRepo()
	pub := &mockCollabPublisher{}
	svc := NewWorklogService(repo, pub)

	entry := &domain.WorklogEntry{
		IncidentID: "inc-001",
		Hours:      1,
		Minutes:    0,
	}
	created, err := svc.Add(worklogTestCtx(), entry)
	require.NoError(t, err)

	updated, err := svc.Update(worklogTestCtx(), created.ID, 3, 15, "Extended investigation")
	require.NoError(t, err)
	assert.Equal(t, 3, updated.Hours)
	assert.Equal(t, 15, updated.Minutes)
	assert.Equal(t, "Extended investigation", updated.Description)
	assert.Equal(t, 2, updated.Version)
}

// TestWorklogUpdate_NotFound verifies error for missing worklog.
// [traces-to: US-INC-04.2.02]
func TestWorklogUpdate_NotFound(t *testing.T) {
	repo := newMockWorklogRepo()
	svc := NewWorklogService(repo, nil)

	_, err := svc.Update(worklogTestCtx(), "nonexistent", 1, 0, "desc")
	require.Error(t, err)
}

// TestWorklogDelete_HappyPath verifies worklog deletion.
// [traces-to: US-INC-04.2.03]
func TestWorklogDelete_HappyPath(t *testing.T) {
	repo := newMockWorklogRepo()
	pub := &mockCollabPublisher{}
	svc := NewWorklogService(repo, pub)

	entry := &domain.WorklogEntry{
		IncidentID: "inc-001",
		Hours:      1,
		Minutes:    0,
	}
	created, err := svc.Add(worklogTestCtx(), entry)
	require.NoError(t, err)

	err = svc.Delete(worklogTestCtx(), created.ID)
	require.NoError(t, err)
}

// TestWorklogList_WithTotals verifies listing with total calculation.
// [traces-to: US-INC-04.2.04]
func TestWorklogList_WithTotals(t *testing.T) {
	repo := newMockWorklogRepo()
	svc := NewWorklogService(repo, nil)

	// Add two entries
	e1 := &domain.WorklogEntry{IncidentID: "inc-001", Hours: 2, Minutes: 30}
	_, err := svc.Add(worklogTestCtx(), e1)
	require.NoError(t, err)

	e2 := &domain.WorklogEntry{IncidentID: "inc-001", Hours: 1, Minutes: 45}
	_, err = svc.Add(worklogTestCtx(), e2)
	require.NoError(t, err)

	entries, totalH, totalM, err := svc.List(worklogTestCtx(), "inc-001")
	require.NoError(t, err)
	assert.Len(t, entries, 2)
	// 2h30m + 1h45m = 4h15m
	assert.Equal(t, 4, totalH)
	assert.Equal(t, 15, totalM)
}
