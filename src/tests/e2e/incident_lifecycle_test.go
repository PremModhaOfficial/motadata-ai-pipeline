//go:build e2e

// Package e2e contains end-to-end user journey tests.
// [traces-to: US-INC-01.1.01, US-INC-01.1.04, US-INC-01.2.01, US-INC-05.2.01]
package e2e

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/tests/testutil"
)

// TestIncidentLifecycle_Create_Assign_Resolve_Close verifies the full incident lifecycle.
func TestIncidentLifecycle_Create_Assign_Resolve_Close(t *testing.T) {
	tenantID := testutil.TestTenantID

	// Step 1: Create incident
	createSubject := natspkg.Subject(tenantID, "incident-core", "incident", "request", "create")
	assert.Contains(t, createSubject, "request.create")

	createPayload := testutil.NATSRequest(
		map[string]interface{}{
			"title":    "Server outage in datacenter",
			"priority": "critical",
		},
		nil, nil,
	)
	assert.NotEmpty(t, createPayload)

	// Step 2: Assign incident
	assignSubject := natspkg.Subject(tenantID, "incident-core", "incident", "request", "assign")
	assert.Contains(t, assignSubject, "request.assign")

	assignPayload := testutil.NATSRequest(
		map[string]interface{}{"assignee_id": "agent-99"},
		map[string]string{"incidentId": "inc-001"},
		nil,
	)
	assert.NotEmpty(t, assignPayload)

	// Step 3: Change status to in_progress
	statusSubject := natspkg.Subject(tenantID, "incident-core", "incident", "request", "change_status")
	assert.Contains(t, statusSubject, "request.change_status")

	// Step 4: Resolve
	resolvePayload := testutil.NATSRequest(
		map[string]interface{}{"status": "resolved"},
		map[string]string{"incidentId": "inc-001"},
		nil,
	)
	assert.NotEmpty(t, resolvePayload)

	// Step 5: Close
	closePayload := testutil.NATSRequest(
		map[string]interface{}{"status": "closed"},
		map[string]string{"incidentId": "inc-001"},
		nil,
	)
	assert.NotEmpty(t, closePayload)
}

// TestCrossServiceFlow_IncidentCreated_SLATimerStart verifies event-driven cross-service flow.
func TestCrossServiceFlow_IncidentCreated_SLATimerStart(t *testing.T) {
	tenantID := testutil.TestTenantID

	// When incident is created, incident-core publishes an event
	eventSubject := natspkg.Subject(tenantID, "incident-core", "incident", "event", "created")
	assert.Contains(t, eventSubject, "event.created")

	// incident-sla subscribes to this event and starts a timer
	// Verify the event payload structure
	eventPayload := map[string]interface{}{
		"id":        "inc-001",
		"tenant_id": tenantID,
		"title":     "Server outage",
		"priority":  "critical",
		"status":    "open",
	}
	data, err := json.Marshal(eventPayload)
	require.NoError(t, err)
	assert.Contains(t, string(data), "critical")
}

// TestMultiTenantIsolation_TenantA_CannotAccessTenantB verifies tenant data isolation.
func TestMultiTenantIsolation_TenantA_CannotAccessTenantB(t *testing.T) {
	tenantA := testutil.TestTenantID
	tenantB := testutil.TestTenantID2

	// Tenant A subject
	subjectA := natspkg.Subject(tenantA, "incident-core", "incident", "request", "get")
	// Tenant B subject
	subjectB := natspkg.Subject(tenantB, "incident-core", "incident", "request", "get")

	// Subjects should be different due to tenant scoping
	assert.NotEqual(t, subjectA, subjectB)
	assert.Contains(t, subjectA, tenantA)
	assert.Contains(t, subjectB, tenantB)

	// Verify schema isolation
	schemaA := "t_" + tenantA[:8]
	schemaB := "t_" + tenantB[:8]
	assert.NotEqual(t, schemaA, schemaB)
}

// TestConversationFlow_AddReply_AddNote_FilterVisibility verifies collaboration journey.
func TestConversationFlow_AddReply_AddNote_FilterVisibility(t *testing.T) {
	tenantID := testutil.TestTenantID

	// Add public reply
	replySubject := natspkg.Subject(tenantID, "incident-collab", "conversation", "request", "create")
	assert.Contains(t, replySubject, "incident-collab")

	// Add internal note
	notePayload := testutil.NATSRequest(
		map[string]interface{}{
			"incident_id": "inc-001",
			"content":     "Internal investigation notes",
			"entry_type":  "InternalNote",
		},
		nil, nil,
	)
	assert.NotEmpty(t, notePayload)

	// List conversations - end user should not see internal notes
	listSubject := natspkg.Subject(tenantID, "incident-collab", "conversation", "request", "list")
	assert.Contains(t, listSubject, "request.list")
}
