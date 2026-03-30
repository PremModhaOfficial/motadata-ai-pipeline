// Package application tests for LinkService (Batch 4).
// [traces-to: US-INC-01.5.01, US-INC-01.5.02, US-INC-01.5.03, US-INC-01.5.04]
// [traces-to: US-INC-01.5.05, US-INC-01.5.06]
package application

import (
	"testing"

	"github.com/motadata/platform/services/incident-service/internal/domain"
)

func newTestLinkSvc() (*LinkService, *mockAuditRepo, *mockPublisher) {
	audit := &mockAuditRepo{}
	pub := &mockPublisher{}
	svc := NewLinkService(&mockLinkRepo{}, audit, pub)
	return svc, audit, pub
}

// [traces-to: US-INC-01.5.01/TS-01] Add link between two incidents.
func TestLinkService_AddLink_Success(t *testing.T) {
	svc, audit, pub := newTestLinkSvc()
	data := map[string]interface{}{
		"source_id": "inc-1",
		"target_id": "inc-2",
		"link_type": domain.LinkTypeRelated,
	}

	result, err := svc.AddLink(ctxWithTenant(), "tenant-1", data)
	if err != nil {
		t.Fatalf("AddLink() error = %v", err)
	}
	if result == nil {
		t.Fatal("AddLink() returned nil")
	}

	// Verify audit
	if len(audit.createCalls) == 0 {
		t.Fatal("expected audit entry for link addition")
	}
	if audit.createCalls[0]["action"] != domain.AuditActionLinkAdded {
		t.Errorf("audit action = %v, want %v", audit.createCalls[0]["action"], domain.AuditActionLinkAdded)
	}

	// Verify event
	if len(pub.events) == 0 {
		t.Fatal("expected link.added event")
	}
	if pub.events[0].event.EventType != "incident.link.added" {
		t.Errorf("event type = %q, want %q", pub.events[0].event.EventType, "incident.link.added")
	}
}

// [traces-to: US-INC-01.5.01/TS-02] Add link with default type (related).
func TestLinkService_AddLink_DefaultType(t *testing.T) {
	svc, _, _ := newTestLinkSvc()
	data := map[string]interface{}{
		"source_id": "inc-1",
		"target_id": "inc-2",
	}

	_, err := svc.AddLink(ctxWithTenant(), "tenant-1", data)
	if err != nil {
		t.Fatalf("AddLink() should succeed with default type: %v", err)
	}
}

// [traces-to: US-INC-01.5.03/TS-01] Add link with duplicate type.
func TestLinkService_AddLink_DuplicateType(t *testing.T) {
	svc, _, _ := newTestLinkSvc()
	data := map[string]interface{}{
		"source_id": "inc-1",
		"target_id": "inc-2",
		"link_type": domain.LinkTypeDuplicate,
	}

	_, err := svc.AddLink(ctxWithTenant(), "tenant-1", data)
	if err != nil {
		t.Fatalf("AddLink() with duplicate type error = %v", err)
	}
}

// [traces-to: US-INC-01.5.04/TS-01] Add link with parent_child type.
func TestLinkService_AddLink_ParentChildType(t *testing.T) {
	svc, _, _ := newTestLinkSvc()
	data := map[string]interface{}{
		"source_id": "inc-1",
		"target_id": "inc-2",
		"link_type": domain.LinkTypeParentChild,
	}

	_, err := svc.AddLink(ctxWithTenant(), "tenant-1", data)
	if err != nil {
		t.Fatalf("AddLink() with parent_child type error = %v", err)
	}
}

// [traces-to: US-INC-01.5.01/TS-03] Add link with invalid type fails.
func TestLinkService_AddLink_InvalidType(t *testing.T) {
	svc, _, _ := newTestLinkSvc()
	data := map[string]interface{}{
		"source_id": "inc-1",
		"target_id": "inc-2",
		"link_type": "invalid",
	}

	_, err := svc.AddLink(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("AddLink() should fail with invalid link type")
	}
}

// [traces-to: US-INC-01.5.01/TS-04] Self-link fails.
func TestLinkService_AddLink_SelfLink(t *testing.T) {
	svc, _, _ := newTestLinkSvc()
	data := map[string]interface{}{
		"source_id": "inc-1",
		"target_id": "inc-1",
	}

	_, err := svc.AddLink(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("AddLink() should fail for self-link")
	}
}

// [traces-to: US-INC-01.5.01/TS-05] Add link missing source_id fails.
func TestLinkService_AddLink_MissingSourceID(t *testing.T) {
	svc, _, _ := newTestLinkSvc()
	data := map[string]interface{}{
		"target_id": "inc-2",
	}
	_, err := svc.AddLink(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("AddLink() should fail without source_id")
	}
}

// [traces-to: US-INC-01.5.01/TS-06] Add link missing target_id fails.
func TestLinkService_AddLink_MissingTargetID(t *testing.T) {
	svc, _, _ := newTestLinkSvc()
	data := map[string]interface{}{
		"source_id": "inc-1",
	}
	_, err := svc.AddLink(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("AddLink() should fail without target_id")
	}
}

// [traces-to: US-INC-01.5.05/TS-01] Remove link.
func TestLinkService_RemoveLink_Success(t *testing.T) {
	svc, _, pub := newTestLinkSvc()

	err := svc.RemoveLink(ctxWithTenant(), "tenant-1", "link-1")
	if err != nil {
		t.Fatalf("RemoveLink() error = %v", err)
	}

	// Verify event
	if len(pub.events) == 0 {
		t.Fatal("expected link.removed event")
	}
	if pub.events[0].event.EventType != "incident.link.removed" {
		t.Errorf("event type = %q, want %q", pub.events[0].event.EventType, "incident.link.removed")
	}
}

// [traces-to: US-INC-01.5.05/TS-02] Remove link missing link_id fails.
func TestLinkService_RemoveLink_MissingID(t *testing.T) {
	svc, _, _ := newTestLinkSvc()
	err := svc.RemoveLink(ctxWithTenant(), "tenant-1", "")
	if err == nil {
		t.Error("RemoveLink() should fail without link_id")
	}
}

// [traces-to: US-INC-01.5.06/TS-01] List links for an incident.
func TestLinkService_ListLinks_Success(t *testing.T) {
	svc, _, _ := newTestLinkSvc()
	result, err := svc.ListLinks(ctxWithTenant(), "tenant-1", "inc-1")
	if err != nil {
		t.Fatalf("ListLinks() error = %v", err)
	}
	if result == nil {
		t.Fatal("ListLinks() returned nil")
	}
}

// [traces-to: US-INC-01.5.06/TS-02] List links missing incident_id fails.
func TestLinkService_ListLinks_MissingIncidentID(t *testing.T) {
	svc, _, _ := newTestLinkSvc()
	_, err := svc.ListLinks(ctxWithTenant(), "tenant-1", "")
	if err == nil {
		t.Error("ListLinks() should fail without incident_id")
	}
}
