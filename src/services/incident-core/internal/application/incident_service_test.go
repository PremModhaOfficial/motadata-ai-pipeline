// Package application tests for incident-core.
// [traces-to: US-INC-01.1.01, US-INC-01.1.02, US-INC-01.1.03, US-INC-01.1.04, US-INC-01.1.06, US-INC-01.2.01, US-INC-01.3.01]
package application

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-core/internal/domain"
	"github.com/motadata/platform/services/incident-core/internal/ports"
)

// --- Mock Repository ---

type mockIncidentRepo struct {
	incidents map[string]*domain.Incident
	createErr error
	updateErr error
	deleteErr error
	listItems []*domain.Incident
	listTotal int64
}

func newMockIncidentRepo() *mockIncidentRepo {
	return &mockIncidentRepo{incidents: make(map[string]*domain.Incident)}
}

func (m *mockIncidentRepo) Create(_ context.Context, inc *domain.Incident) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.incidents[inc.ID] = inc
	return nil
}

func (m *mockIncidentRepo) GetByID(_ context.Context, id string) (*domain.Incident, error) {
	inc, ok := m.incidents[id]
	if !ok {
		return nil, apperrors.NewNotFound("incident", id)
	}
	return inc, nil
}

func (m *mockIncidentRepo) Update(_ context.Context, inc *domain.Incident) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	m.incidents[inc.ID] = inc
	return nil
}

func (m *mockIncidentRepo) Delete(_ context.Context, id string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.incidents, id)
	return nil
}

func (m *mockIncidentRepo) List(_ context.Context, _ ports.ListFilters) ([]*domain.Incident, int64, error) {
	return m.listItems, m.listTotal, nil
}

// --- Mock Audit Repo ---

type mockAuditRepo struct {
	entries []*domain.AuditEntry
}

func (m *mockAuditRepo) Create(_ context.Context, entry *domain.AuditEntry) error {
	m.entries = append(m.entries, entry)
	return nil
}

func (m *mockAuditRepo) ListByIncident(_ context.Context, _ string, _, _ int) ([]*domain.AuditEntry, int64, error) {
	return m.entries, int64(len(m.entries)), nil
}

// --- Mock Publisher ---

type mockPublisher struct {
	createdEvents int
	updatedEvents int
	statusEvents  int
	assignEvents  int
	deleteEvents  int
}

func (m *mockPublisher) PublishIncidentCreated(_ context.Context, _ *domain.Incident) error {
	m.createdEvents++
	return nil
}

func (m *mockPublisher) PublishIncidentUpdated(_ context.Context, _ *domain.Incident, _ map[string]interface{}) error {
	m.updatedEvents++
	return nil
}

func (m *mockPublisher) PublishIncidentStatusChanged(_ context.Context, _ *domain.Incident, _, _ domain.IncidentStatus) error {
	m.statusEvents++
	return nil
}

func (m *mockPublisher) PublishIncidentAssigned(_ context.Context, _ *domain.Incident, _ string) error {
	m.assignEvents++
	return nil
}

func (m *mockPublisher) PublishIncidentDeleted(_ context.Context, _, _ string) error {
	m.deleteEvents++
	return nil
}

// --- Helpers ---

func testCtx() context.Context {
	ctx := context.Background()
	ctx = tenant.WithTenantID(ctx, "a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	ctx = tenant.WithUserID(ctx, "user-001")
	return ctx
}

// --- Tests ---

// TestCreateIncident_HappyPath verifies incident creation with valid data.
// [traces-to: US-INC-01.1.01]
func TestCreateIncident_HappyPath(t *testing.T) {
	repo := newMockIncidentRepo()
	audit := &mockAuditRepo{}
	pub := &mockPublisher{}
	svc := NewIncidentService(repo, audit, pub)

	incident := &domain.Incident{
		Title:      "Server is down",
		Priority:   domain.PriorityHigh,
		ReporterID: "user-001",
	}

	err := svc.CreateIncident(testCtx(), incident)
	require.NoError(t, err)

	assert.NotEmpty(t, incident.ID)
	assert.Equal(t, domain.StatusOpen, incident.Status)
	assert.Equal(t, 1, incident.Version)
	assert.NotZero(t, incident.CreatedAt)
	assert.Equal(t, "a1b2c3d4-e5f6-7890-abcd-ef1234567890", incident.TenantID)

	// Verify audit entry was created
	assert.Len(t, audit.entries, 1)
	assert.Equal(t, "created", audit.entries[0].Action)

	// Verify event was published
	assert.Equal(t, 1, pub.createdEvents)
}

// TestCreateIncident_MissingTitle verifies validation for missing title.
// [traces-to: US-INC-01.1.01]
func TestCreateIncident_MissingTitle(t *testing.T) {
	repo := newMockIncidentRepo()
	audit := &mockAuditRepo{}
	svc := NewIncidentService(repo, audit, nil)

	incident := &domain.Incident{
		ReporterID: "user-001",
	}

	err := svc.CreateIncident(testCtx(), incident)
	require.Error(t, err)
	assert.True(t, apperrors.Is(err, apperrors.ErrValidation))
}

// TestCreateIncident_NoTenantInContext verifies error when tenant is missing.
// [traces-to: US-INC-01.1.01]
func TestCreateIncident_NoTenantInContext(t *testing.T) {
	repo := newMockIncidentRepo()
	audit := &mockAuditRepo{}
	svc := NewIncidentService(repo, audit, nil)

	incident := &domain.Incident{Title: "Test", ReporterID: "u1"}
	err := svc.CreateIncident(context.Background(), incident)
	require.Error(t, err)
}

// TestCreateIncident_RepoError verifies error propagation from repository.
// [traces-to: US-INC-01.1.01]
func TestCreateIncident_RepoError(t *testing.T) {
	repo := newMockIncidentRepo()
	repo.createErr = errors.New("db connection failed")
	audit := &mockAuditRepo{}
	svc := NewIncidentService(repo, audit, nil)

	incident := &domain.Incident{Title: "Test", ReporterID: "user-001"}
	err := svc.CreateIncident(testCtx(), incident)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "create incident")
}

// TestGetIncident_HappyPath verifies retrieval by ID.
// [traces-to: US-INC-01.1.02]
func TestGetIncident_HappyPath(t *testing.T) {
	repo := newMockIncidentRepo()
	audit := &mockAuditRepo{}
	pub := &mockPublisher{}
	svc := NewIncidentService(repo, audit, pub)

	// Create first
	incident := &domain.Incident{Title: "Test", ReporterID: "user-001"}
	require.NoError(t, svc.CreateIncident(testCtx(), incident))

	// Retrieve
	found, err := svc.GetIncident(testCtx(), incident.ID)
	require.NoError(t, err)
	assert.Equal(t, incident.ID, found.ID)
	assert.Equal(t, "Test", found.Title)
}

// TestGetIncident_NotFound verifies error for missing incident.
// [traces-to: US-INC-01.1.02]
func TestGetIncident_NotFound(t *testing.T) {
	repo := newMockIncidentRepo()
	svc := NewIncidentService(repo, &mockAuditRepo{}, nil)

	_, err := svc.GetIncident(testCtx(), "nonexistent")
	require.Error(t, err)
}

// TestUpdateIncident_HappyPath verifies field updates.
// [traces-to: US-INC-01.1.03]
func TestUpdateIncident_HappyPath(t *testing.T) {
	repo := newMockIncidentRepo()
	audit := &mockAuditRepo{}
	pub := &mockPublisher{}
	svc := NewIncidentService(repo, audit, pub)

	incident := &domain.Incident{Title: "Original", ReporterID: "user-001"}
	require.NoError(t, svc.CreateIncident(testCtx(), incident))

	updated, err := svc.UpdateIncident(testCtx(), incident.ID, map[string]interface{}{
		"title":       "Updated Title",
		"description": "New description",
		"priority":    "critical",
	})
	require.NoError(t, err)
	assert.Equal(t, "Updated Title", updated.Title)
	assert.Equal(t, "New description", updated.Description)
	assert.Equal(t, domain.PriorityCritical, updated.Priority)
	assert.Equal(t, 2, updated.Version)
	assert.Equal(t, 1, pub.updatedEvents)
}

// TestUpdateIncident_NotFound verifies error for missing incident.
// [traces-to: US-INC-01.1.03]
func TestUpdateIncident_NotFound(t *testing.T) {
	repo := newMockIncidentRepo()
	svc := NewIncidentService(repo, &mockAuditRepo{}, nil)

	_, err := svc.UpdateIncident(testCtx(), "nonexistent", map[string]interface{}{"title": "X"})
	require.Error(t, err)
}

// TestChangeStatus_ValidTransitions verifies all valid state transitions.
// [traces-to: US-INC-01.1.04]
func TestChangeStatus_ValidTransitions(t *testing.T) {
	tests := []struct {
		from domain.IncidentStatus
		to   domain.IncidentStatus
	}{
		{domain.StatusOpen, domain.StatusInProgress},
		{domain.StatusOpen, domain.StatusResolved},
		{domain.StatusInProgress, domain.StatusResolved},
		{domain.StatusResolved, domain.StatusClosed},
		{domain.StatusClosed, domain.StatusOpen},
	}

	for _, tt := range tests {
		t.Run(string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			repo := newMockIncidentRepo()
			audit := &mockAuditRepo{}
			pub := &mockPublisher{}
			svc := NewIncidentService(repo, audit, pub)

			inc := &domain.Incident{Title: "Test", ReporterID: "user-001"}
			require.NoError(t, svc.CreateIncident(testCtx(), inc))
			// Set the status directly for this test
			inc.Status = tt.from
			repo.incidents[inc.ID] = inc

			result, err := svc.ChangeStatus(testCtx(), inc.ID, tt.to)
			require.NoError(t, err)
			assert.Equal(t, tt.to, result.Status)
		})
	}
}

// TestChangeStatus_InvalidTransition verifies rejection of invalid state transition.
// [traces-to: US-INC-01.1.04]
func TestChangeStatus_InvalidTransition(t *testing.T) {
	repo := newMockIncidentRepo()
	audit := &mockAuditRepo{}
	svc := NewIncidentService(repo, audit, nil)

	inc := &domain.Incident{Title: "Test", ReporterID: "user-001"}
	require.NoError(t, svc.CreateIncident(testCtx(), inc))

	// Open -> Open is not in the transition map
	_, err := svc.ChangeStatus(testCtx(), inc.ID, domain.StatusOpen)
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrInvalidTransition.Code, appErr.Code)
}

// TestChangeStatus_SetsResolvedAt verifies timestamp set when resolving.
// [traces-to: US-INC-01.1.04]
func TestChangeStatus_SetsResolvedAt(t *testing.T) {
	repo := newMockIncidentRepo()
	audit := &mockAuditRepo{}
	svc := NewIncidentService(repo, audit, nil)

	inc := &domain.Incident{Title: "Test", ReporterID: "user-001"}
	require.NoError(t, svc.CreateIncident(testCtx(), inc))

	result, err := svc.ChangeStatus(testCtx(), inc.ID, domain.StatusResolved)
	require.NoError(t, err)
	assert.NotNil(t, result.ResolvedAt)
}

// TestChangeStatus_SetsClosedAt verifies timestamp set when closing.
// [traces-to: US-INC-01.1.04]
func TestChangeStatus_SetsClosedAt(t *testing.T) {
	repo := newMockIncidentRepo()
	audit := &mockAuditRepo{}
	svc := NewIncidentService(repo, audit, nil)

	inc := &domain.Incident{Title: "Test", ReporterID: "user-001"}
	require.NoError(t, svc.CreateIncident(testCtx(), inc))
	inc.Status = domain.StatusResolved
	repo.incidents[inc.ID] = inc

	result, err := svc.ChangeStatus(testCtx(), inc.ID, domain.StatusClosed)
	require.NoError(t, err)
	assert.NotNil(t, result.ClosedAt)
}

// TestAssignIncident_HappyPath verifies assignment to a user.
// [traces-to: US-INC-01.2.01]
func TestAssignIncident_HappyPath(t *testing.T) {
	repo := newMockIncidentRepo()
	audit := &mockAuditRepo{}
	pub := &mockPublisher{}
	svc := NewIncidentService(repo, audit, pub)

	inc := &domain.Incident{Title: "Test", ReporterID: "user-001"}
	require.NoError(t, svc.CreateIncident(testCtx(), inc))

	result, err := svc.AssignIncident(testCtx(), inc.ID, "agent-99")
	require.NoError(t, err)
	assert.Equal(t, "agent-99", result.AssigneeID)
	assert.Equal(t, 1, pub.assignEvents)
}

// TestAssignIncident_NotFound verifies error for missing incident.
// [traces-to: US-INC-01.2.01]
func TestAssignIncident_NotFound(t *testing.T) {
	repo := newMockIncidentRepo()
	svc := NewIncidentService(repo, &mockAuditRepo{}, nil)

	_, err := svc.AssignIncident(testCtx(), "nonexistent", "agent-99")
	require.Error(t, err)
}

// TestDeleteIncident_HappyPath verifies soft deletion.
// [traces-to: US-INC-01.1.06]
func TestDeleteIncident_HappyPath(t *testing.T) {
	repo := newMockIncidentRepo()
	audit := &mockAuditRepo{}
	pub := &mockPublisher{}
	svc := NewIncidentService(repo, audit, pub)

	inc := &domain.Incident{Title: "Test", ReporterID: "user-001"}
	require.NoError(t, svc.CreateIncident(testCtx(), inc))

	err := svc.DeleteIncident(testCtx(), inc.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, pub.deleteEvents)
}

// TestDeleteIncident_NotFound verifies error for missing incident.
// [traces-to: US-INC-01.1.06]
func TestDeleteIncident_NotFound(t *testing.T) {
	repo := newMockIncidentRepo()
	svc := NewIncidentService(repo, &mockAuditRepo{}, nil)

	err := svc.DeleteIncident(testCtx(), "nonexistent")
	require.Error(t, err)
}

// TestListIncidents_DelegatestoRepo verifies list with filters.
// [traces-to: US-INC-01.3.01]
func TestListIncidents_DelegatesToRepo(t *testing.T) {
	repo := newMockIncidentRepo()
	inc1 := &domain.Incident{ID: "1", Title: "A"}
	inc2 := &domain.Incident{ID: "2", Title: "B"}
	repo.listItems = []*domain.Incident{inc1, inc2}
	repo.listTotal = 2

	svc := NewIncidentService(repo, &mockAuditRepo{}, nil)

	items, total, err := svc.ListIncidents(testCtx(), ports.ListFilters{Status: "open", Limit: 20})
	require.NoError(t, err)
	assert.Len(t, items, 2)
	assert.Equal(t, int64(2), total)
}
