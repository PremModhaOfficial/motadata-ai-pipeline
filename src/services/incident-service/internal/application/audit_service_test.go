// Package application tests for AuditService.
// [traces-to: US-INC-03.1.01, US-INC-03.1.02, US-INC-03.1.03, US-INC-03.1.04, US-INC-03.1.05, US-INC-03.1.06]
package application

import (
	"testing"

	"github.com/motadata/platform/services/incident-service/internal/domain"
)

// [traces-to: US-INC-03.1.01/TS-01] Record field change with old/new values.
func TestAuditService_RecordChange(t *testing.T) {
	repo := &mockAuditRepo{}
	svc := NewAuditService(repo)

	err := svc.RecordChange(ctxWithTenant(), "tenant-1", "inc-1", "user-1",
		domain.AuditActionFieldChanged, "priority", "low", "high")
	if err != nil {
		t.Fatalf("RecordChange() error = %v", err)
	}

	if len(repo.createCalls) != 1 {
		t.Fatalf("expected 1 audit entry, got %d", len(repo.createCalls))
	}
	entry := repo.createCalls[0]
	if entry["action"] != domain.AuditActionFieldChanged {
		t.Errorf("action = %v, want %v", entry["action"], domain.AuditActionFieldChanged)
	}
	if entry["field_name"] != "priority" {
		t.Errorf("field_name = %v, want priority", entry["field_name"])
	}
	if entry["old_value"] != "low" {
		t.Errorf("old_value = %v, want low", entry["old_value"])
	}
	if entry["new_value"] != "high" {
		t.Errorf("new_value = %v, want high", entry["new_value"])
	}
}

// [traces-to: US-INC-03.1.01/TS-02] Record multiple field changes.
func TestAuditService_RecordFieldChanges(t *testing.T) {
	repo := &mockAuditRepo{}
	svc := NewAuditService(repo)

	changes := map[string][2]string{
		"subject":  {"Old Title", "New Title"},
		"priority": {"low", "high"},
	}

	err := svc.RecordFieldChanges(ctxWithTenant(), "tenant-1", "inc-1", "user-1", changes)
	if err != nil {
		t.Fatalf("RecordFieldChanges() error = %v", err)
	}

	if len(repo.createCalls) != 2 {
		t.Errorf("expected 2 audit entries, got %d", len(repo.createCalls))
	}
}

// [traces-to: US-INC-03.1.02/TS-01] Record status transition.
func TestAuditService_RecordStatusTransition(t *testing.T) {
	repo := &mockAuditRepo{}
	svc := NewAuditService(repo)

	err := svc.RecordStatusTransition(ctxWithTenant(), "tenant-1", "inc-1", "user-1", "open", "in_progress")
	if err != nil {
		t.Fatalf("RecordStatusTransition() error = %v", err)
	}

	if len(repo.createCalls) != 1 {
		t.Fatalf("expected 1 audit entry, got %d", len(repo.createCalls))
	}
	entry := repo.createCalls[0]
	if entry["action"] != domain.AuditActionStatusChanged {
		t.Errorf("action = %v, want %v", entry["action"], domain.AuditActionStatusChanged)
	}
	if entry["field_name"] != "status" {
		t.Errorf("field_name = %v, want status", entry["field_name"])
	}
}

// [traces-to: US-INC-03.1.03/TS-02] Record assignment change.
func TestAuditService_RecordAssignment(t *testing.T) {
	repo := &mockAuditRepo{}
	svc := NewAuditService(repo)

	err := svc.RecordAssignment(ctxWithTenant(), "tenant-1", "inc-1", "admin", "user-1", "user-2")
	if err != nil {
		t.Fatalf("RecordAssignment() error = %v", err)
	}

	entry := repo.createCalls[0]
	if entry["action"] != domain.AuditActionAssigned {
		t.Errorf("action = %v, want %v", entry["action"], domain.AuditActionAssigned)
	}
	if entry["field_name"] != "assignee_id" {
		t.Errorf("field_name = %v, want assignee_id", entry["field_name"])
	}
}

// [traces-to: US-INC-03.1.04/TS-01] Record custom field value change.
func TestAuditService_RecordCustomFieldChange(t *testing.T) {
	repo := &mockAuditRepo{}
	svc := NewAuditService(repo)

	err := svc.RecordCustomFieldChange(ctxWithTenant(), "tenant-1", "inc-1", "user-1",
		"severity_custom", "low", "critical")
	if err != nil {
		t.Fatalf("RecordCustomFieldChange() error = %v", err)
	}

	entry := repo.createCalls[0]
	if entry["action"] != domain.AuditActionCustomFieldSet {
		t.Errorf("action = %v, want %v", entry["action"], domain.AuditActionCustomFieldSet)
	}
}

// [traces-to: US-INC-03.1.05/TS-01] List audit entries for an incident.
func TestAuditService_ListByIncident(t *testing.T) {
	repo := &mockAuditRepo{}
	svc := NewAuditService(repo)

	result, err := svc.ListByIncident(ctxWithTenant(), "tenant-1", "inc-1", nil, 1, 20)
	if err != nil {
		t.Fatalf("ListByIncident() error = %v", err)
	}
	if result == nil {
		t.Fatal("ListByIncident() returned nil")
	}
}

// [traces-to: US-INC-03.1.05/TS-02] List audit entries requires incident_id.
func TestAuditService_ListByIncident_MissingID(t *testing.T) {
	svc := NewAuditService(&mockAuditRepo{})
	_, err := svc.ListByIncident(ctxWithTenant(), "tenant-1", "", nil, 1, 20)
	if err == nil {
		t.Error("ListByIncident() should fail without incident_id")
	}
}

// [traces-to: US-INC-03.1.06/TS-02] Audit entry includes actor and change_type.
func TestAuditService_RecordChange_IncludesActor(t *testing.T) {
	repo := &mockAuditRepo{}
	svc := NewAuditService(repo)

	_ = svc.RecordChange(ctxWithTenant(), "tenant-1", "inc-1", "admin-1",
		domain.AuditActionUpdated, "description", "old desc", "new desc")

	entry := repo.createCalls[0]
	if entry["actor_id"] != "admin-1" {
		t.Errorf("actor_id = %v, want admin-1", entry["actor_id"])
	}
	if entry["change_type"] != domain.AuditActionUpdated {
		t.Errorf("change_type = %v, want %v", entry["change_type"], domain.AuditActionUpdated)
	}
}
