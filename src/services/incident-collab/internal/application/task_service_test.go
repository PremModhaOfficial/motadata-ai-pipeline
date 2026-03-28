// Package application tests for incident-collab task operations.
// [traces-to: US-INC-04.4.01, US-INC-04.4.02, US-INC-04.4.03, US-INC-04.4.04, US-INC-04.4.05]
package application

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

// --- Mock Task Repo ---

type mockTaskRepo struct {
	tasks map[string]*domain.Task
}

func newMockTaskRepo() *mockTaskRepo {
	return &mockTaskRepo{tasks: make(map[string]*domain.Task)}
}

func (m *mockTaskRepo) Create(_ context.Context, task *domain.Task) error {
	m.tasks[task.ID] = task
	return nil
}

func (m *mockTaskRepo) GetByID(_ context.Context, id string) (*domain.Task, error) {
	t, ok := m.tasks[id]
	if !ok {
		return nil, apperrors.NewNotFound("task", id)
	}
	return t, nil
}

func (m *mockTaskRepo) Update(_ context.Context, task *domain.Task) error {
	m.tasks[task.ID] = task
	return nil
}

func (m *mockTaskRepo) Delete(_ context.Context, id string) error {
	delete(m.tasks, id)
	return nil
}

func (m *mockTaskRepo) ListByIncident(_ context.Context, incidentID string, statusFilter *domain.TaskStatus) ([]domain.Task, error) {
	var result []domain.Task
	for _, t := range m.tasks {
		if t.IncidentID == incidentID {
			if statusFilter == nil || t.Status == *statusFilter {
				result = append(result, *t)
			}
		}
	}
	return result, nil
}

// --- Helpers ---

func taskTestCtx() context.Context {
	ctx := context.Background()
	ctx = tenant.WithTenantID(ctx, "a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	ctx = tenant.WithUserID(ctx, "user-001")
	return ctx
}

// --- Tests ---

// TestTaskCreate_HappyPath verifies task creation.
// [traces-to: US-INC-04.4.01]
func TestTaskCreate_HappyPath(t *testing.T) {
	repo := newMockTaskRepo()
	pub := &mockCollabPublisher{}
	svc := NewTaskService(repo, pub)

	task := &domain.Task{
		IncidentID: "inc-001",
		Title:      "Replace faulty disk",
	}

	result, err := svc.Create(taskTestCtx(), task)
	require.NoError(t, err)
	assert.NotEmpty(t, result.ID)
	assert.Equal(t, domain.TaskOpen, result.Status)
	assert.Equal(t, "user-001", result.CreatedBy)
	assert.Equal(t, 1, result.Version)
}

// TestTaskCreate_MissingTitle verifies validation for missing title.
// [traces-to: US-INC-04.4.01]
func TestTaskCreate_MissingTitle(t *testing.T) {
	repo := newMockTaskRepo()
	svc := NewTaskService(repo, nil)

	task := &domain.Task{IncidentID: "inc-001"}
	_, err := svc.Create(taskTestCtx(), task)
	require.Error(t, err)
	assert.True(t, apperrors.Is(err, apperrors.ErrValidation))
}

// TestTaskCreate_MissingIncidentID verifies validation for missing incident ID.
// [traces-to: US-INC-04.4.01]
func TestTaskCreate_MissingIncidentID(t *testing.T) {
	repo := newMockTaskRepo()
	svc := NewTaskService(repo, nil)

	task := &domain.Task{Title: "Task without incident"}
	_, err := svc.Create(taskTestCtx(), task)
	require.Error(t, err)
}

// TestTaskUpdate_HappyPath verifies task update.
// [traces-to: US-INC-04.4.02]
func TestTaskUpdate_HappyPath(t *testing.T) {
	repo := newMockTaskRepo()
	pub := &mockCollabPublisher{}
	svc := NewTaskService(repo, pub)

	task := &domain.Task{IncidentID: "inc-001", Title: "Original"}
	created, err := svc.Create(taskTestCtx(), task)
	require.NoError(t, err)

	updated, err := svc.Update(taskTestCtx(), created.ID, map[string]interface{}{
		"title":       "Updated Title",
		"description": "Added details",
		"assignee_id": "agent-99",
	})
	require.NoError(t, err)
	assert.Equal(t, "Updated Title", updated.Title)
	assert.Equal(t, "Added details", updated.Description)
	assert.Equal(t, "agent-99", updated.AssigneeID)
	assert.Equal(t, 2, updated.Version)
}

// TestTaskUpdate_NotFound verifies error for missing task.
// [traces-to: US-INC-04.4.02]
func TestTaskUpdate_NotFound(t *testing.T) {
	repo := newMockTaskRepo()
	svc := NewTaskService(repo, nil)

	_, err := svc.Update(taskTestCtx(), "nonexistent", map[string]interface{}{"title": "X"})
	require.Error(t, err)
}

// TestTaskDelete_HappyPath verifies task deletion.
// [traces-to: US-INC-04.4.03]
func TestTaskDelete_HappyPath(t *testing.T) {
	repo := newMockTaskRepo()
	pub := &mockCollabPublisher{}
	svc := NewTaskService(repo, pub)

	task := &domain.Task{IncidentID: "inc-001", Title: "To delete"}
	created, err := svc.Create(taskTestCtx(), task)
	require.NoError(t, err)

	err = svc.Delete(taskTestCtx(), created.ID)
	require.NoError(t, err)
}

// TestTaskTransition_ValidTransitions verifies task state transitions.
// [traces-to: US-INC-04.4.04]
func TestTaskTransition_ValidTransitions(t *testing.T) {
	tests := []struct {
		from domain.TaskStatus
		to   domain.TaskStatus
	}{
		{domain.TaskOpen, domain.TaskInProgress},
		{domain.TaskOpen, domain.TaskCompleted},
		{domain.TaskInProgress, domain.TaskCompleted},
		{domain.TaskInProgress, domain.TaskOpen},
		{domain.TaskCompleted, domain.TaskOpen},
	}

	for _, tt := range tests {
		t.Run(string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			repo := newMockTaskRepo()
			pub := &mockCollabPublisher{}
			svc := NewTaskService(repo, pub)

			task := &domain.Task{IncidentID: "inc-001", Title: "Test"}
			created, err := svc.Create(taskTestCtx(), task)
			require.NoError(t, err)

			// Set the initial status
			created.Status = tt.from
			repo.tasks[created.ID] = created

			result, err := svc.Transition(taskTestCtx(), created.ID, tt.to)
			require.NoError(t, err)
			assert.Equal(t, tt.to, result.Status)
		})
	}
}

// TestTaskTransition_InvalidTransition verifies rejection of invalid transition.
// [traces-to: US-INC-04.4.04]
func TestTaskTransition_InvalidTransition(t *testing.T) {
	repo := newMockTaskRepo()
	svc := NewTaskService(repo, nil)

	task := &domain.Task{IncidentID: "inc-001", Title: "Test"}
	created, err := svc.Create(taskTestCtx(), task)
	require.NoError(t, err)

	// Set to Completed, try to transition to InProgress (not allowed)
	created.Status = domain.TaskCompleted
	repo.tasks[created.ID] = created

	_, err = svc.Transition(taskTestCtx(), created.ID, domain.TaskInProgress)
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrInvalidTransition.Code, appErr.Code)
}

// TestTaskList_ByIncident verifies listing tasks for an incident.
// [traces-to: US-INC-04.4.05]
func TestTaskList_ByIncident(t *testing.T) {
	repo := newMockTaskRepo()
	svc := NewTaskService(repo, nil)

	task1 := &domain.Task{IncidentID: "inc-001", Title: "Task 1"}
	_, err := svc.Create(taskTestCtx(), task1)
	require.NoError(t, err)

	task2 := &domain.Task{IncidentID: "inc-001", Title: "Task 2"}
	_, err = svc.Create(taskTestCtx(), task2)
	require.NoError(t, err)

	task3 := &domain.Task{IncidentID: "inc-002", Title: "Other task"}
	_, err = svc.Create(taskTestCtx(), task3)
	require.NoError(t, err)

	tasks, err := svc.List(taskTestCtx(), "inc-001", nil)
	require.NoError(t, err)
	assert.Len(t, tasks, 2)
}

// TestTaskList_WithStatusFilter verifies filtering by status.
// [traces-to: US-INC-04.4.05]
func TestTaskList_WithStatusFilter(t *testing.T) {
	repo := newMockTaskRepo()
	svc := NewTaskService(repo, nil)

	task1 := &domain.Task{IncidentID: "inc-001", Title: "Open task"}
	_, err := svc.Create(taskTestCtx(), task1)
	require.NoError(t, err)

	task2 := &domain.Task{IncidentID: "inc-001", Title: "Will be completed"}
	created2, err := svc.Create(taskTestCtx(), task2)
	require.NoError(t, err)
	created2.Status = domain.TaskCompleted
	repo.tasks[created2.ID] = created2

	openStatus := domain.TaskOpen
	tasks, err := svc.List(taskTestCtx(), "inc-001", &openStatus)
	require.NoError(t, err)
	assert.Len(t, tasks, 1)
	assert.Equal(t, "Open task", tasks[0].Title)
}
