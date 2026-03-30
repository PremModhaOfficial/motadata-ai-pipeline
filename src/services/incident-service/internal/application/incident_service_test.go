// Package application tests for IncidentService.
// [traces-to: US-INC-01.1.01, US-INC-01.1.02, US-INC-01.1.03, US-INC-01.1.04, US-INC-01.1.05]
// [traces-to: US-INC-01.1.07, US-INC-03.1.01, US-INC-03.1.02]
package application

import (
	"context"
	"testing"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-service/internal/domain"
)

// mockIncidentRepo is a test double for ports.IncidentRepository.
type mockIncidentRepo struct {
	createFn           func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	getByIDFn          func(ctx context.Context, tenantID, id string) ([]byte, error)
	updateFn           func(ctx context.Context, tenantID, id string, data map[string]interface{}, version int) ([]byte, error)
	listFn             func(ctx context.Context, tenantID string, filters map[string]interface{}, page, pageSize int) ([]byte, error)
	softDeleteFn       func(ctx context.Context, tenantID, id string) ([]byte, error)
	countByCategoryFn  func(ctx context.Context, tenantID, categoryID string) (int, error)
}

func (m *mockIncidentRepo) Create(ctx context.Context, tid string, data map[string]interface{}) ([]byte, error) {
	if m.createFn != nil { return m.createFn(ctx, tid, data) }
	return encodeResult(data), nil
}
func (m *mockIncidentRepo) GetByID(ctx context.Context, tid, id string) ([]byte, error) {
	if m.getByIDFn != nil { return m.getByIDFn(ctx, tid, id) }
	return nil, nil
}
func (m *mockIncidentRepo) Update(ctx context.Context, tid, id string, data map[string]interface{}, v int) ([]byte, error) {
	if m.updateFn != nil { return m.updateFn(ctx, tid, id, data, v) }
	return encodeResult(data), nil
}
func (m *mockIncidentRepo) List(ctx context.Context, tid string, filters map[string]interface{}, p, ps int) ([]byte, error) {
	if m.listFn != nil { return m.listFn(ctx, tid, filters, p, ps) }
	return encodeResult(nil), nil
}
func (m *mockIncidentRepo) SoftDelete(ctx context.Context, tid, id string) ([]byte, error) {
	if m.softDeleteFn != nil { return m.softDeleteFn(ctx, tid, id) }
	return encodeResult(nil), nil
}
func (m *mockIncidentRepo) CountByCategoryID(ctx context.Context, tid, cid string) (int, error) {
	if m.countByCategoryFn != nil { return m.countByCategoryFn(ctx, tid, cid) }
	return 0, nil
}

// mockAuditRepo is a test double for ports.AuditRepository.
type mockAuditRepo struct {
	createCalls []map[string]interface{}
}

func (m *mockAuditRepo) Create(_ context.Context, _ string, data map[string]interface{}) ([]byte, error) {
	m.createCalls = append(m.createCalls, data)
	return encodeResult(data), nil
}
func (m *mockAuditRepo) List(_ context.Context, _, _ string, _ map[string]interface{}, _, _ int) ([]byte, error) {
	return encodeResult(nil), nil
}

// mockPublisher is a test double for ports.EventPublisher.
type mockPublisher struct {
	events []publishedEvent
}

type publishedEvent struct {
	subject string
	event   *natspkg.NATSEvent
}

func (m *mockPublisher) PublishEvent(_ context.Context, subject string, event *natspkg.NATSEvent) error {
	m.events = append(m.events, publishedEvent{subject: subject, event: event})
	return nil
}

func encodeResult(data map[string]interface{}) []byte {
	r := dal.Result{Columns: []string{}, Rows: [][]interface{}{}, Total: 0}
	if data != nil {
		for k := range data {
			r.Columns = append(r.Columns, k)
		}
		row := make([]interface{}, len(r.Columns))
		for i, c := range r.Columns {
			row[i] = data[c]
		}
		r.Rows = append(r.Rows, row)
		r.Total = 1
	}
	b, _ := msgpack.Marshal(r)
	return b
}

func ctxWithTenant() context.Context {
	return tenant.WithTenant(context.Background(), &tenant.TenantContext{
		TenantID: "tenant-1",
		ActorID:  "user-1",
	})
}

// [traces-to: US-INC-01.1.01/TS-03] Create incident with valid data.
func TestIncidentService_Create_Success(t *testing.T) {
	repo := &mockIncidentRepo{}
	audit := &mockAuditRepo{}
	pub := &mockPublisher{}
	svc := NewIncidentService(repo, audit, pub)

	ctx := ctxWithTenant()
	data := map[string]interface{}{
		"subject":      "Server down",
		"description":  "Web server is unresponsive",
		"priority":     "high",
		"requester_id": "user-1",
	}

	result, err := svc.Create(ctx, "tenant-1", data)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if result == nil {
		t.Fatal("Create() returned nil result")
	}

	// Verify audit entry was created
	if len(audit.createCalls) == 0 {
		t.Error("expected audit entry to be created")
	}
	if audit.createCalls[0]["action"] != domain.AuditActionCreated {
		t.Errorf("audit action = %v, want %v", audit.createCalls[0]["action"], domain.AuditActionCreated)
	}

	// Verify event was published
	if len(pub.events) == 0 {
		t.Fatal("expected event to be published")
	}
	if pub.events[0].event.EventType != "incident.incident.created" {
		t.Errorf("event type = %q, want %q", pub.events[0].event.EventType, "incident.incident.created")
	}
}

// [traces-to: US-INC-01.1.01/TS-04] Create incident with missing subject fails.
func TestIncidentService_Create_MissingSubject(t *testing.T) {
	svc := NewIncidentService(&mockIncidentRepo{}, &mockAuditRepo{}, &mockPublisher{})
	_, err := svc.Create(ctxWithTenant(), "tenant-1", map[string]interface{}{})
	if err == nil {
		t.Error("Create() should fail without subject")
	}
}

// [traces-to: US-INC-01.1.05/TS-02] Create incident with invalid priority fails.
func TestIncidentService_Create_InvalidPriority(t *testing.T) {
	svc := NewIncidentService(&mockIncidentRepo{}, &mockAuditRepo{}, &mockPublisher{})
	data := map[string]interface{}{
		"subject":  "Test",
		"priority": "urgent",
	}
	_, err := svc.Create(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("Create() should fail with invalid priority")
	}
}

// [traces-to: US-INC-01.1.03/TS-01] Update incident and track changes via audit.
func TestIncidentService_Update_Success(t *testing.T) {
	repo := &mockIncidentRepo{}
	audit := &mockAuditRepo{}
	pub := &mockPublisher{}
	svc := NewIncidentService(repo, audit, pub)

	data := map[string]interface{}{
		"subject":  "Updated title",
		"priority": "critical",
	}

	result, err := svc.Update(ctxWithTenant(), "tenant-1", "inc-1", data)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if result == nil {
		t.Fatal("Update() returned nil result")
	}

	// Should create audit entries for each changed field
	if len(audit.createCalls) < 2 {
		t.Errorf("expected at least 2 audit entries, got %d", len(audit.createCalls))
	}

	// Should publish updated event
	found := false
	for _, e := range pub.events {
		if e.event.EventType == "incident.incident.updated" {
			found = true
		}
	}
	if !found {
		t.Error("expected incident.updated event to be published")
	}
}

// [traces-to: US-INC-01.1.04/TS-04] Transition from open to in_progress succeeds.
func TestIncidentService_Transition_Success(t *testing.T) {
	// Build a mock that returns open status
	result := dal.Result{
		Columns: []string{"status", "priority"},
		Rows:    [][]interface{}{{"open", "high"}},
		Total:   1,
	}
	encoded, _ := msgpack.Marshal(result)

	repo := &mockIncidentRepo{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return encoded, nil
		},
	}
	audit := &mockAuditRepo{}
	pub := &mockPublisher{}
	svc := NewIncidentService(repo, audit, pub)

	res, err := svc.Transition(ctxWithTenant(), "tenant-1", "inc-1", "in_progress")
	if err != nil {
		t.Fatalf("Transition() error = %v", err)
	}
	if res == nil {
		t.Fatal("Transition() returned nil result")
	}

	// Should record status change audit
	if len(audit.createCalls) == 0 {
		t.Fatal("expected audit entry for status change")
	}
	if audit.createCalls[0]["action"] != domain.AuditActionStatusChanged {
		t.Errorf("audit action = %v, want %v", audit.createCalls[0]["action"], domain.AuditActionStatusChanged)
	}

	// Should publish status_changed event
	found := false
	for _, e := range pub.events {
		if e.event.EventType == "incident.incident.status_changed" {
			found = true
		}
	}
	if !found {
		t.Error("expected status_changed event to be published")
	}
}

// [traces-to: US-INC-01.1.04/TS-05] Transition from closed to in_progress is disallowed.
func TestIncidentService_Transition_InvalidTransition(t *testing.T) {
	result := dal.Result{
		Columns: []string{"status", "priority"},
		Rows:    [][]interface{}{{"closed", "medium"}},
		Total:   1,
	}
	encoded, _ := msgpack.Marshal(result)

	repo := &mockIncidentRepo{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return encoded, nil
		},
	}
	svc := NewIncidentService(repo, &mockAuditRepo{}, &mockPublisher{})

	_, err := svc.Transition(ctxWithTenant(), "tenant-1", "inc-1", "in_progress")
	if err == nil {
		t.Error("Transition() from closed to in_progress should fail")
	}
}

// [traces-to: US-INC-01.1.04/TS-06] Transition to resolved publishes resolved event for SLA.
func TestIncidentService_Transition_Resolved_PublishesEvent(t *testing.T) {
	result := dal.Result{
		Columns: []string{"status", "priority"},
		Rows:    [][]interface{}{{"in_progress", "critical"}},
		Total:   1,
	}
	encoded, _ := msgpack.Marshal(result)

	repo := &mockIncidentRepo{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return encoded, nil
		},
	}
	pub := &mockPublisher{}
	svc := NewIncidentService(repo, &mockAuditRepo{}, pub)

	_, err := svc.Transition(ctxWithTenant(), "tenant-1", "inc-1", "resolved")
	if err != nil {
		t.Fatalf("Transition() error = %v", err)
	}

	// Should publish both status_changed and resolved events
	statusFound := false
	resolvedFound := false
	for _, e := range pub.events {
		if e.event.EventType == "incident.incident.status_changed" {
			statusFound = true
		}
		if e.event.EventType == "incident.incident.resolved" {
			resolvedFound = true
		}
	}
	if !statusFound {
		t.Error("expected status_changed event")
	}
	if !resolvedFound {
		t.Error("expected resolved event for SLA integration")
	}
}

// [traces-to: US-INC-03.1.03/TS-01] Assignment records audit entry.
func TestIncidentService_Assign_RecordsAudit(t *testing.T) {
	audit := &mockAuditRepo{}
	pub := &mockPublisher{}
	svc := NewIncidentService(&mockIncidentRepo{}, audit, pub)

	_, err := svc.Assign(ctxWithTenant(), "tenant-1", "inc-1", "user-2", "user")
	if err != nil {
		t.Fatalf("Assign() error = %v", err)
	}

	if len(audit.createCalls) == 0 {
		t.Fatal("expected audit entry for assignment")
	}
	if audit.createCalls[0]["action"] != domain.AuditActionAssigned {
		t.Errorf("audit action = %v, want %v", audit.createCalls[0]["action"], domain.AuditActionAssigned)
	}

	// Should publish assigned event
	found := false
	for _, e := range pub.events {
		if e.event.EventType == "incident.incident.assigned" {
			found = true
		}
	}
	if !found {
		t.Error("expected assigned event to be published")
	}
}
