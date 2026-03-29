// Package application tests for CollaborationService (Batch 4).
// [traces-to: US-INC-04.1.01, US-INC-04.1.02, US-INC-04.1.03, US-INC-04.1.04]
// [traces-to: US-INC-04.1.05, US-INC-04.1.06, US-INC-04.1.07, US-INC-04.1.08]
// [traces-to: US-INC-04.2.01, US-INC-04.2.02, US-INC-04.2.03, US-INC-04.2.04]
// [traces-to: US-INC-04.2.05, US-INC-04.2.06]
// [traces-to: US-INC-04.3.01, US-INC-04.3.02, US-INC-04.3.03]
// [traces-to: US-INC-04.3.04, US-INC-04.3.05, US-INC-04.3.06]
package application

import (
	"context"
	"testing"
)

// Mock repositories for conversation, worklog, watcher.

type mockConversationRepo struct {
	addFn    func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	editFn   func(ctx context.Context, tenantID, entryID string, data map[string]interface{}) ([]byte, error)
	deleteFn func(ctx context.Context, tenantID, entryID string) ([]byte, error)
	listFn   func(ctx context.Context, tenantID, incidentID string, page, pageSize int) ([]byte, error)
}

func (m *mockConversationRepo) Add(ctx context.Context, tid string, data map[string]interface{}) ([]byte, error) {
	if m.addFn != nil {
		return m.addFn(ctx, tid, data)
	}
	return encodeResult(data), nil
}
func (m *mockConversationRepo) Edit(ctx context.Context, tid, eid string, data map[string]interface{}) ([]byte, error) {
	if m.editFn != nil {
		return m.editFn(ctx, tid, eid, data)
	}
	return encodeResult(data), nil
}
func (m *mockConversationRepo) Delete(ctx context.Context, tid, eid string) ([]byte, error) {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, tid, eid)
	}
	return encodeResult(nil), nil
}
func (m *mockConversationRepo) List(ctx context.Context, tid, iid string, p, ps int) ([]byte, error) {
	if m.listFn != nil {
		return m.listFn(ctx, tid, iid, p, ps)
	}
	return encodeResult(nil), nil
}

type mockWorklogRepo struct {
	addFn    func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	editFn   func(ctx context.Context, tenantID, entryID string, data map[string]interface{}) ([]byte, error)
	deleteFn func(ctx context.Context, tenantID, entryID string) ([]byte, error)
	listFn   func(ctx context.Context, tenantID, incidentID string, page, pageSize int) ([]byte, error)
}

func (m *mockWorklogRepo) Add(ctx context.Context, tid string, data map[string]interface{}) ([]byte, error) {
	if m.addFn != nil {
		return m.addFn(ctx, tid, data)
	}
	return encodeResult(data), nil
}
func (m *mockWorklogRepo) Edit(ctx context.Context, tid, eid string, data map[string]interface{}) ([]byte, error) {
	if m.editFn != nil {
		return m.editFn(ctx, tid, eid, data)
	}
	return encodeResult(data), nil
}
func (m *mockWorklogRepo) Delete(ctx context.Context, tid, eid string) ([]byte, error) {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, tid, eid)
	}
	return encodeResult(nil), nil
}
func (m *mockWorklogRepo) List(ctx context.Context, tid, iid string, p, ps int) ([]byte, error) {
	if m.listFn != nil {
		return m.listFn(ctx, tid, iid, p, ps)
	}
	return encodeResult(nil), nil
}

type mockWatcherRepo struct {
	addFn    func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	removeFn func(ctx context.Context, tenantID, incidentID, userID string) ([]byte, error)
	listFn   func(ctx context.Context, tenantID, incidentID string) ([]byte, error)
}

func (m *mockWatcherRepo) Add(ctx context.Context, tid string, data map[string]interface{}) ([]byte, error) {
	if m.addFn != nil {
		return m.addFn(ctx, tid, data)
	}
	return encodeResult(data), nil
}
func (m *mockWatcherRepo) Remove(ctx context.Context, tid, iid, uid string) ([]byte, error) {
	if m.removeFn != nil {
		return m.removeFn(ctx, tid, iid, uid)
	}
	return encodeResult(nil), nil
}
func (m *mockWatcherRepo) List(ctx context.Context, tid, iid string) ([]byte, error) {
	if m.listFn != nil {
		return m.listFn(ctx, tid, iid)
	}
	return encodeResult(nil), nil
}

type mockTaskRepo struct {
	createFn func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	updateFn func(ctx context.Context, tenantID, taskID string, data map[string]interface{}) ([]byte, error)
	deleteFn func(ctx context.Context, tenantID, taskID string) ([]byte, error)
	listFn   func(ctx context.Context, tenantID, incidentID string, page, pageSize int) ([]byte, error)
}

func (m *mockTaskRepo) Create(ctx context.Context, tid string, data map[string]interface{}) ([]byte, error) {
	if m.createFn != nil {
		return m.createFn(ctx, tid, data)
	}
	return encodeResult(data), nil
}
func (m *mockTaskRepo) Update(ctx context.Context, tid, id string, data map[string]interface{}) ([]byte, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, tid, id, data)
	}
	return encodeResult(data), nil
}
func (m *mockTaskRepo) Delete(ctx context.Context, tid, id string) ([]byte, error) {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, tid, id)
	}
	return encodeResult(nil), nil
}
func (m *mockTaskRepo) List(ctx context.Context, tid, iid string, p, ps int) ([]byte, error) {
	if m.listFn != nil {
		return m.listFn(ctx, tid, iid, p, ps)
	}
	return encodeResult(nil), nil
}

type mockLinkRepo struct {
	addFn    func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	removeFn func(ctx context.Context, tenantID, linkID string) ([]byte, error)
	listFn   func(ctx context.Context, tenantID, incidentID string) ([]byte, error)
}

func (m *mockLinkRepo) Add(ctx context.Context, tid string, data map[string]interface{}) ([]byte, error) {
	if m.addFn != nil {
		return m.addFn(ctx, tid, data)
	}
	return encodeResult(data), nil
}
func (m *mockLinkRepo) Remove(ctx context.Context, tid, id string) ([]byte, error) {
	if m.removeFn != nil {
		return m.removeFn(ctx, tid, id)
	}
	return encodeResult(nil), nil
}
func (m *mockLinkRepo) List(ctx context.Context, tid, iid string) ([]byte, error) {
	if m.listFn != nil {
		return m.listFn(ctx, tid, iid)
	}
	return encodeResult(nil), nil
}

type mockPresetRepo struct{}

func (m *mockPresetRepo) Create(_ context.Context, _ string, _ map[string]interface{}) ([]byte, error) {
	return encodeResult(nil), nil
}
func (m *mockPresetRepo) Delete(_ context.Context, _, _ string) ([]byte, error) {
	return encodeResult(nil), nil
}
func (m *mockPresetRepo) List(_ context.Context, _, _ string) ([]byte, error) {
	return encodeResult(nil), nil
}

func newTestCollabSvc() (*CollaborationService, *mockAuditRepo, *mockPublisher) {
	audit := &mockAuditRepo{}
	pub := &mockPublisher{}
	svc := NewCollaborationService(
		&mockConversationRepo{},
		&mockWorklogRepo{},
		&mockWatcherRepo{},
		&mockTaskRepo{},
		audit,
		&mockLinkRepo{},
		&mockPresetRepo{},
		pub,
	)
	return svc, audit, pub
}

// --- Conversation Tests ---

// [traces-to: US-INC-04.1.01/TS-01] Add conversation entry with valid data.
func TestCollabService_AddConversation_Success(t *testing.T) {
	svc, audit, pub := newTestCollabSvc()
	data := map[string]interface{}{
		"incident_id": "inc-1",
		"body":        "This is a reply",
		"is_private":  false,
	}

	result, err := svc.AddConversation(ctxWithTenant(), "tenant-1", data)
	if err != nil {
		t.Fatalf("AddConversation() error = %v", err)
	}
	if result == nil {
		t.Fatal("AddConversation() returned nil")
	}

	// Audit entry created
	if len(audit.createCalls) == 0 {
		t.Fatal("expected audit entry for conversation")
	}

	// Event published
	if len(pub.events) == 0 {
		t.Fatal("expected conversation.added event")
	}
	if pub.events[0].event.EventType != "incident.conversation.added" {
		t.Errorf("event type = %q, want %q", pub.events[0].event.EventType, "incident.conversation.added")
	}
}

// [traces-to: US-INC-04.1.01/TS-02] Add conversation missing body fails.
func TestCollabService_AddConversation_MissingBody(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	data := map[string]interface{}{
		"incident_id": "inc-1",
		"body":        "",
	}
	_, err := svc.AddConversation(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("AddConversation() should fail without body")
	}
}

// [traces-to: US-INC-04.1.01/TS-03] Add conversation missing incident_id fails.
func TestCollabService_AddConversation_MissingIncidentID(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	data := map[string]interface{}{
		"body": "Hello",
	}
	_, err := svc.AddConversation(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("AddConversation() should fail without incident_id")
	}
}

// [traces-to: US-INC-04.1.02/TS-01] Edit conversation entry.
func TestCollabService_EditConversation_Success(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	data := map[string]interface{}{
		"body": "Updated body",
	}
	result, err := svc.EditConversation(ctxWithTenant(), "tenant-1", "entry-1", data)
	if err != nil {
		t.Fatalf("EditConversation() error = %v", err)
	}
	if result == nil {
		t.Fatal("EditConversation() returned nil")
	}
}

// [traces-to: US-INC-04.1.02/TS-02] Edit conversation missing entry_id fails.
func TestCollabService_EditConversation_MissingID(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	_, err := svc.EditConversation(ctxWithTenant(), "tenant-1", "", map[string]interface{}{})
	if err == nil {
		t.Error("EditConversation() should fail without entry_id")
	}
}

// [traces-to: US-INC-04.1.03/TS-01] Delete conversation entry.
func TestCollabService_DeleteConversation_Success(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	err := svc.DeleteConversation(ctxWithTenant(), "tenant-1", "entry-1")
	if err != nil {
		t.Fatalf("DeleteConversation() error = %v", err)
	}
}

// [traces-to: US-INC-04.1.07/TS-01] List conversations for an incident.
func TestCollabService_ListConversations_Success(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	result, err := svc.ListConversations(ctxWithTenant(), "tenant-1", "inc-1", 1, 20)
	if err != nil {
		t.Fatalf("ListConversations() error = %v", err)
	}
	if result == nil {
		t.Fatal("ListConversations() returned nil")
	}
}

// [traces-to: US-INC-04.1.07/TS-02] List conversations without incident_id fails.
func TestCollabService_ListConversations_MissingIncidentID(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	_, err := svc.ListConversations(ctxWithTenant(), "tenant-1", "", 1, 20)
	if err == nil {
		t.Error("ListConversations() should fail without incident_id")
	}
}

// --- Worklog Tests ---

// [traces-to: US-INC-04.2.01/TS-01] Add worklog entry with valid data.
func TestCollabService_AddWorklog_Success(t *testing.T) {
	svc, audit, pub := newTestCollabSvc()
	data := map[string]interface{}{
		"incident_id": "inc-1",
		"description": "Investigated root cause",
		"time_spent":  30,
	}

	result, err := svc.AddWorklog(ctxWithTenant(), "tenant-1", data)
	if err != nil {
		t.Fatalf("AddWorklog() error = %v", err)
	}
	if result == nil {
		t.Fatal("AddWorklog() returned nil")
	}

	// Audit entry created
	if len(audit.createCalls) == 0 {
		t.Fatal("expected audit entry for worklog")
	}

	// Event published
	if len(pub.events) == 0 {
		t.Fatal("expected worklog.added event")
	}
	if pub.events[0].event.EventType != "incident.worklog.added" {
		t.Errorf("event type = %q, want %q", pub.events[0].event.EventType, "incident.worklog.added")
	}
}

// [traces-to: US-INC-04.2.01/TS-02] Add worklog with zero time_spent fails.
func TestCollabService_AddWorklog_ZeroTimeSpent(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	data := map[string]interface{}{
		"incident_id": "inc-1",
		"time_spent":  0,
	}
	_, err := svc.AddWorklog(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("AddWorklog() should fail with zero time_spent")
	}
}

// [traces-to: US-INC-04.2.01/TS-03] Add worklog missing incident_id fails.
func TestCollabService_AddWorklog_MissingIncidentID(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	data := map[string]interface{}{
		"time_spent": 30,
	}
	_, err := svc.AddWorklog(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("AddWorklog() should fail without incident_id")
	}
}

// [traces-to: US-INC-04.2.02/TS-01] Edit worklog entry.
func TestCollabService_EditWorklog_Success(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	data := map[string]interface{}{
		"description": "Updated description",
		"time_spent":  60,
	}
	result, err := svc.EditWorklog(ctxWithTenant(), "tenant-1", "wl-1", data)
	if err != nil {
		t.Fatalf("EditWorklog() error = %v", err)
	}
	if result == nil {
		t.Fatal("EditWorklog() returned nil")
	}
}

// [traces-to: US-INC-04.2.03/TS-01] Delete worklog entry.
func TestCollabService_DeleteWorklog_Success(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	err := svc.DeleteWorklog(ctxWithTenant(), "tenant-1", "wl-1")
	if err != nil {
		t.Fatalf("DeleteWorklog() error = %v", err)
	}
}

// [traces-to: US-INC-04.2.04/TS-01] List worklogs for an incident.
func TestCollabService_ListWorklogs_Success(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	result, err := svc.ListWorklogs(ctxWithTenant(), "tenant-1", "inc-1", 1, 20)
	if err != nil {
		t.Fatalf("ListWorklogs() error = %v", err)
	}
	if result == nil {
		t.Fatal("ListWorklogs() returned nil")
	}
}

// --- Watcher Tests ---

// [traces-to: US-INC-04.3.01/TS-01] Add watcher to an incident.
func TestCollabService_AddWatcher_Success(t *testing.T) {
	svc, _, pub := newTestCollabSvc()

	result, err := svc.AddWatcher(ctxWithTenant(), "tenant-1", "inc-1", "user-2")
	if err != nil {
		t.Fatalf("AddWatcher() error = %v", err)
	}
	if result == nil {
		t.Fatal("AddWatcher() returned nil")
	}

	// Event published
	if len(pub.events) == 0 {
		t.Fatal("expected watcher.added event")
	}
	if pub.events[0].event.EventType != "incident.watcher.added" {
		t.Errorf("event type = %q, want %q", pub.events[0].event.EventType, "incident.watcher.added")
	}
}

// [traces-to: US-INC-04.3.01/TS-02] Add watcher missing incident_id fails.
func TestCollabService_AddWatcher_MissingIncidentID(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	_, err := svc.AddWatcher(ctxWithTenant(), "tenant-1", "", "user-2")
	if err == nil {
		t.Error("AddWatcher() should fail without incident_id")
	}
}

// [traces-to: US-INC-04.3.01/TS-03] Add watcher missing user_id fails.
func TestCollabService_AddWatcher_MissingUserID(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	_, err := svc.AddWatcher(ctxWithTenant(), "tenant-1", "inc-1", "")
	if err == nil {
		t.Error("AddWatcher() should fail without user_id")
	}
}

// [traces-to: US-INC-04.3.02/TS-01] Remove watcher from an incident.
func TestCollabService_RemoveWatcher_Success(t *testing.T) {
	svc, _, pub := newTestCollabSvc()

	err := svc.RemoveWatcher(ctxWithTenant(), "tenant-1", "inc-1", "user-2")
	if err != nil {
		t.Fatalf("RemoveWatcher() error = %v", err)
	}

	// Event published
	if len(pub.events) == 0 {
		t.Fatal("expected watcher.removed event")
	}
	if pub.events[0].event.EventType != "incident.watcher.removed" {
		t.Errorf("event type = %q, want %q", pub.events[0].event.EventType, "incident.watcher.removed")
	}
}

// [traces-to: US-INC-04.3.03/TS-01] List watchers for an incident.
func TestCollabService_ListWatchers_Success(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	result, err := svc.ListWatchers(ctxWithTenant(), "tenant-1", "inc-1")
	if err != nil {
		t.Fatalf("ListWatchers() error = %v", err)
	}
	if result == nil {
		t.Fatal("ListWatchers() returned nil")
	}
}

// [traces-to: US-INC-01.4.01/TS-01] List audit entries for an incident.
func TestCollabService_ListAudit_Success(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	result, err := svc.ListAudit(ctxWithTenant(), "tenant-1", "inc-1", 1, 20)
	if err != nil {
		t.Fatalf("ListAudit() error = %v", err)
	}
	if result == nil {
		t.Fatal("ListAudit() returned nil")
	}
}

// [traces-to: US-INC-01.4.01/TS-02] List audit entries missing incident_id fails.
func TestCollabService_ListAudit_MissingIncidentID(t *testing.T) {
	svc, _, _ := newTestCollabSvc()
	_, err := svc.ListAudit(ctxWithTenant(), "tenant-1", "", 1, 20)
	if err == nil {
		t.Error("ListAudit() should fail without incident_id")
	}
}
