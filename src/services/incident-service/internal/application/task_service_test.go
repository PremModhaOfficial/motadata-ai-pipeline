// Package application tests for TaskService (Batch 4).
// [traces-to: US-INC-04.4.01, US-INC-04.4.02, US-INC-04.4.03, US-INC-04.4.04]
// [traces-to: US-INC-04.4.05, US-INC-04.4.06, US-INC-04.4.07]
package application

import (
	"testing"

	"github.com/motadata/platform/services/incident-service/internal/domain"
)

func newTestTaskSvc() (*TaskService, *mockAuditRepo, *mockPublisher) {
	audit := &mockAuditRepo{}
	pub := &mockPublisher{}
	svc := NewTaskService(&mockTaskRepo{}, audit, pub)
	return svc, audit, pub
}

// [traces-to: US-INC-04.4.01/TS-01] Create task with valid data.
func TestTaskService_CreateTask_Success(t *testing.T) {
	svc, audit, pub := newTestTaskSvc()
	data := map[string]interface{}{
		"incident_id": "inc-1",
		"title":       "Verify fix",
		"assignee_id": "user-2",
	}

	result, err := svc.CreateTask(ctxWithTenant(), "tenant-1", data)
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	if result == nil {
		t.Fatal("CreateTask() returned nil")
	}

	// Verify audit entry
	if len(audit.createCalls) == 0 {
		t.Fatal("expected audit entry for task creation")
	}
	if audit.createCalls[0]["action"] != domain.AuditActionTaskCreated {
		t.Errorf("audit action = %v, want %v", audit.createCalls[0]["action"], domain.AuditActionTaskCreated)
	}

	// Verify event published
	if len(pub.events) == 0 {
		t.Fatal("expected task.created event")
	}
	if pub.events[0].event.EventType != "incident.task.created" {
		t.Errorf("event type = %q, want %q", pub.events[0].event.EventType, "incident.task.created")
	}
}

// [traces-to: US-INC-04.4.01/TS-02] Create task missing title fails.
func TestTaskService_CreateTask_MissingTitle(t *testing.T) {
	svc, _, _ := newTestTaskSvc()
	data := map[string]interface{}{
		"incident_id": "inc-1",
	}
	_, err := svc.CreateTask(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("CreateTask() should fail without title")
	}
}

// [traces-to: US-INC-04.4.01/TS-03] Create task missing incident_id fails.
func TestTaskService_CreateTask_MissingIncidentID(t *testing.T) {
	svc, _, _ := newTestTaskSvc()
	data := map[string]interface{}{
		"title": "Test task",
	}
	_, err := svc.CreateTask(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("CreateTask() should fail without incident_id")
	}
}

// [traces-to: US-INC-04.4.02/TS-01] Update task fields.
func TestTaskService_UpdateTask_Success(t *testing.T) {
	svc, _, _ := newTestTaskSvc()
	data := map[string]interface{}{
		"title":       "Updated title",
		"assignee_id": "user-3",
	}
	result, err := svc.UpdateTask(ctxWithTenant(), "tenant-1", "task-1", data)
	if err != nil {
		t.Fatalf("UpdateTask() error = %v", err)
	}
	if result == nil {
		t.Fatal("UpdateTask() returned nil")
	}
}

// [traces-to: US-INC-04.4.02/TS-02] Update task missing task_id fails.
func TestTaskService_UpdateTask_MissingID(t *testing.T) {
	svc, _, _ := newTestTaskSvc()
	_, err := svc.UpdateTask(ctxWithTenant(), "tenant-1", "", map[string]interface{}{})
	if err == nil {
		t.Error("UpdateTask() should fail without task_id")
	}
}

// [traces-to: US-INC-04.4.03/TS-01] Delete task.
func TestTaskService_DeleteTask_Success(t *testing.T) {
	svc, _, _ := newTestTaskSvc()
	err := svc.DeleteTask(ctxWithTenant(), "tenant-1", "task-1")
	if err != nil {
		t.Fatalf("DeleteTask() error = %v", err)
	}
}

// [traces-to: US-INC-04.4.03/TS-02] Delete task missing task_id fails.
func TestTaskService_DeleteTask_MissingID(t *testing.T) {
	svc, _, _ := newTestTaskSvc()
	err := svc.DeleteTask(ctxWithTenant(), "tenant-1", "")
	if err == nil {
		t.Error("DeleteTask() should fail without task_id")
	}
}

// [traces-to: US-INC-04.4.04/TS-01] Transition task to in_progress.
func TestTaskService_TransitionTask_ToInProgress(t *testing.T) {
	svc, _, pub := newTestTaskSvc()
	result, err := svc.TransitionTask(ctxWithTenant(), "tenant-1", "task-1", domain.TaskStatusInProgress)
	if err != nil {
		t.Fatalf("TransitionTask() error = %v", err)
	}
	if result == nil {
		t.Fatal("TransitionTask() returned nil")
	}

	// Event published
	if len(pub.events) == 0 {
		t.Fatal("expected task.status_changed event")
	}
	if pub.events[0].event.EventType != "incident.task.status_changed" {
		t.Errorf("event type = %q, want %q", pub.events[0].event.EventType, "incident.task.status_changed")
	}
}

// [traces-to: US-INC-04.4.04/TS-02] Transition task to completed.
func TestTaskService_TransitionTask_ToCompleted(t *testing.T) {
	svc, _, _ := newTestTaskSvc()
	result, err := svc.TransitionTask(ctxWithTenant(), "tenant-1", "task-1", domain.TaskStatusCompleted)
	if err != nil {
		t.Fatalf("TransitionTask() error = %v", err)
	}
	if result == nil {
		t.Fatal("TransitionTask() returned nil")
	}
}

// [traces-to: US-INC-04.4.04/TS-03] Transition task with invalid status fails.
func TestTaskService_TransitionTask_InvalidStatus(t *testing.T) {
	svc, _, _ := newTestTaskSvc()
	_, err := svc.TransitionTask(ctxWithTenant(), "tenant-1", "task-1", "invalid")
	if err == nil {
		t.Error("TransitionTask() should fail with invalid status")
	}
}

// [traces-to: US-INC-04.4.04/TS-04] Transition task missing task_id fails.
func TestTaskService_TransitionTask_MissingID(t *testing.T) {
	svc, _, _ := newTestTaskSvc()
	_, err := svc.TransitionTask(ctxWithTenant(), "tenant-1", "", domain.TaskStatusCompleted)
	if err == nil {
		t.Error("TransitionTask() should fail without task_id")
	}
}

// [traces-to: US-INC-04.4.07/TS-01] List tasks for an incident.
func TestTaskService_ListTasks_Success(t *testing.T) {
	svc, _, _ := newTestTaskSvc()
	result, err := svc.ListTasks(ctxWithTenant(), "tenant-1", "inc-1", 1, 20)
	if err != nil {
		t.Fatalf("ListTasks() error = %v", err)
	}
	if result == nil {
		t.Fatal("ListTasks() returned nil")
	}
}

// [traces-to: US-INC-04.4.07/TS-02] List tasks missing incident_id fails.
func TestTaskService_ListTasks_MissingIncidentID(t *testing.T) {
	svc, _, _ := newTestTaskSvc()
	_, err := svc.ListTasks(ctxWithTenant(), "tenant-1", "", 1, 20)
	if err == nil {
		t.Error("ListTasks() should fail without incident_id")
	}
}
