//go:build e2e

package e2e

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// ─────────────────────────────────────────────────────────────────────────────
// Incident Lifecycle E2E Tests
//
// Covers: create, status transitions (Open -> InProgress -> Resolved -> Closed),
// assignment, tasks, conversations, worklogs, watchers, categories, custom
// fields, audit trail, links, filter presets.
// [traces-to: EP-INC-01, EP-INC-02, EP-INC-03, EP-INC-04]
// ─────────────────────────────────────────────────────────────────────────────

func TestIncident_CreateAndGet(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	subject := uniqueName("incident-create")
	resp := authed.post(t, "/v1/incidents", map[string]interface{}{
		"subject":     subject,
		"description": "E2E test incident creation",
		"priority":    "medium",
		"source":      "portal",
	})
	requireStatus(t, resp, http.StatusCreated)
	incidentID := extractID(t, resp)
	assert.NotEmpty(t, incidentID)

	t.Run("get_incident_by_id", func(t *testing.T) {
		resp := authed.get(t, "/v1/incidents/"+incidentID)
		requireStatus(t, resp, http.StatusOK)

		var result map[string]interface{}
		unmarshalResponse(t, resp, &result)
		data := result["data"].(map[string]interface{})
		assert.Equal(t, subject, data["subject"])
		assert.Equal(t, "open", data["status"])
	})
}

func TestIncident_StatusTransitions(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	// Create incident (starts as "open").
	resp := authed.post(t, "/v1/incidents", map[string]interface{}{
		"subject":     uniqueName("incident-status"),
		"description": "Status transition test",
		"priority":    "high",
		"source":      "portal",
	})
	requireStatus(t, resp, http.StatusCreated)
	incidentID := extractID(t, resp)

	transitions := []struct {
		name       string
		newStatus  string
		wantStatus int
	}{
		{"open_to_in_progress", "in_progress", http.StatusOK},
		{"in_progress_to_resolved", "resolved", http.StatusOK},
		{"resolved_to_closed", "closed", http.StatusOK},
	}

	for _, tc := range transitions {
		t.Run(tc.name, func(t *testing.T) {
			resp := authed.post(t, fmt.Sprintf("/v1/incidents/%s/status", incidentID), map[string]interface{}{
				"status": tc.newStatus,
			})
			requireStatus(t, resp, tc.wantStatus)

			// Verify the status persisted.
			getResp := authed.get(t, "/v1/incidents/"+incidentID)
			requireStatus(t, getResp, http.StatusOK)
			var result map[string]interface{}
			unmarshalResponse(t, getResp, &result)
			data := result["data"].(map[string]interface{})
			assert.Equal(t, tc.newStatus, data["status"],
				"incident status should be %s", tc.newStatus)
		})
	}
}

func TestIncident_Assignment(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	// Create a user to assign.
	email := uniqueEmail("incident-assignee")
	resp := authed.post(t, "/v1/users", map[string]interface{}{
		"email":      email,
		"password":   "TestPass123!",
		"first_name": "Assignee",
		"last_name":  "User",
	})
	requireStatus(t, resp, http.StatusCreated)
	assigneeID := extractID(t, resp)

	// Create incident.
	resp = authed.post(t, "/v1/incidents", map[string]interface{}{
		"subject":  uniqueName("incident-assign"),
		"priority": "medium",
		"source":   "portal",
	})
	requireStatus(t, resp, http.StatusCreated)
	incidentID := extractID(t, resp)

	t.Run("assign_incident", func(t *testing.T) {
		resp := authed.post(t, fmt.Sprintf("/v1/incidents/%s/assign", incidentID), map[string]interface{}{
			"assignee_id":   assigneeID,
			"assignee_type": "user",
		})
		requireStatus(t, resp, http.StatusOK)
	})

	t.Run("verify_assignment_persisted", func(t *testing.T) {
		resp := authed.get(t, "/v1/incidents/"+incidentID)
		requireStatus(t, resp, http.StatusOK)
		var result map[string]interface{}
		unmarshalResponse(t, resp, &result)
		data := result["data"].(map[string]interface{})
		assert.Equal(t, assigneeID, data["assignee_id"])
	})
}

func TestIncident_Tasks(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	resp := authed.post(t, "/v1/incidents", map[string]interface{}{
		"subject":  uniqueName("incident-tasks"),
		"priority": "medium",
		"source":   "portal",
	})
	requireStatus(t, resp, http.StatusCreated)
	incidentID := extractID(t, resp)

	t.Run("create_task", func(t *testing.T) {
		resp := authed.post(t, fmt.Sprintf("/v1/incidents/%s/tasks", incidentID), map[string]interface{}{
			"title":  "E2E task",
			"status": "open",
		})
		requireStatus(t, resp, http.StatusCreated)
	})

	t.Run("list_tasks", func(t *testing.T) {
		resp := authed.get(t, fmt.Sprintf("/v1/incidents/%s/tasks", incidentID))
		requireStatus(t, resp, http.StatusOK)
	})
}

func TestIncident_Conversations(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	resp := authed.post(t, "/v1/incidents", map[string]interface{}{
		"subject":  uniqueName("incident-conversations"),
		"priority": "low",
		"source":   "portal",
	})
	requireStatus(t, resp, http.StatusCreated)
	incidentID := extractID(t, resp)

	t.Run("add_comment", func(t *testing.T) {
		resp := authed.post(t, fmt.Sprintf("/v1/incidents/%s/conversations", incidentID), map[string]interface{}{
			"body":       "E2E test comment",
			"is_private": false,
		})
		requireStatus(t, resp, http.StatusCreated)
	})

	t.Run("list_conversations", func(t *testing.T) {
		resp := authed.get(t, fmt.Sprintf("/v1/incidents/%s/conversations", incidentID))
		requireStatus(t, resp, http.StatusOK)
	})
}

func TestIncident_Worklogs(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	resp := authed.post(t, "/v1/incidents", map[string]interface{}{
		"subject":  uniqueName("incident-worklogs"),
		"priority": "medium",
		"source":   "portal",
	})
	requireStatus(t, resp, http.StatusCreated)
	incidentID := extractID(t, resp)

	t.Run("create_worklog", func(t *testing.T) {
		resp := authed.post(t, fmt.Sprintf("/v1/incidents/%s/worklogs", incidentID), map[string]interface{}{
			"description":     "Investigated root cause",
			"time_spent_mins": 30,
		})
		requireStatus(t, resp, http.StatusCreated)
	})

	t.Run("list_worklogs", func(t *testing.T) {
		resp := authed.get(t, fmt.Sprintf("/v1/incidents/%s/worklogs", incidentID))
		requireStatus(t, resp, http.StatusOK)
	})
}

func TestIncident_Watchers(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	resp := authed.post(t, "/v1/incidents", map[string]interface{}{
		"subject":  uniqueName("incident-watchers"),
		"priority": "medium",
		"source":   "portal",
	})
	requireStatus(t, resp, http.StatusCreated)
	incidentID := extractID(t, resp)

	// Create a user to add as watcher.
	email := uniqueEmail("watcher")
	resp = authed.post(t, "/v1/users", map[string]interface{}{
		"email":      email,
		"password":   "TestPass123!",
		"first_name": "Watcher",
		"last_name":  "User",
	})
	requireStatus(t, resp, http.StatusCreated)
	watcherID := extractID(t, resp)

	t.Run("add_watcher", func(t *testing.T) {
		resp := authed.post(t, fmt.Sprintf("/v1/incidents/%s/watchers", incidentID), map[string]interface{}{
			"user_id": watcherID,
		})
		requireStatus(t, resp, http.StatusOK)
	})

	t.Run("list_watchers", func(t *testing.T) {
		resp := authed.get(t, fmt.Sprintf("/v1/incidents/%s/watchers", incidentID))
		requireStatus(t, resp, http.StatusOK)
	})
}

func TestIncident_AuditTrail(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	resp := authed.post(t, "/v1/incidents", map[string]interface{}{
		"subject":  uniqueName("incident-audit"),
		"priority": "medium",
		"source":   "portal",
	})
	requireStatus(t, resp, http.StatusCreated)
	incidentID := extractID(t, resp)

	// Make a change to generate an audit entry.
	authed.post(t, fmt.Sprintf("/v1/incidents/%s/status", incidentID), map[string]interface{}{
		"status": "in_progress",
	})

	t.Run("list_audit_entries", func(t *testing.T) {
		resp := authed.get(t, fmt.Sprintf("/v1/incidents/%s/audit", incidentID))
		requireStatus(t, resp, http.StatusOK)
	})
}

func TestIncident_ListAndFilter(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	t.Run("list_all_incidents", func(t *testing.T) {
		resp := authed.get(t, "/v1/incidents")
		requireStatus(t, resp, http.StatusOK)
	})
}

func TestIncident_Categories(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	catName := uniqueName("e2e-category")
	resp := authed.post(t, "/v1/categories", map[string]interface{}{
		"name": catName,
	})
	requireStatus(t, resp, http.StatusCreated)
	categoryID := extractID(t, resp)

	t.Run("get_category", func(t *testing.T) {
		resp := authed.get(t, "/v1/categories/"+categoryID)
		requireStatus(t, resp, http.StatusOK)
	})

	t.Run("list_categories", func(t *testing.T) {
		resp := authed.get(t, "/v1/categories")
		requireStatus(t, resp, http.StatusOK)
	})

	t.Run("update_category", func(t *testing.T) {
		resp := authed.patch(t, "/v1/categories/"+categoryID, map[string]interface{}{
			"name": catName + "-updated",
		})
		requireStatus(t, resp, http.StatusOK)
	})
}

func TestIncident_CustomFields(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	fieldName := uniqueName("e2e-field")
	resp := authed.post(t, "/v1/custom-fields", map[string]interface{}{
		"name":       fieldName,
		"field_type": "text",
		"is_required": false,
	})
	requireStatus(t, resp, http.StatusCreated)
	fieldID := extractID(t, resp)

	t.Run("get_custom_field", func(t *testing.T) {
		resp := authed.get(t, "/v1/custom-fields/"+fieldID)
		requireStatus(t, resp, http.StatusOK)
	})

	t.Run("list_custom_fields", func(t *testing.T) {
		resp := authed.get(t, "/v1/custom-fields")
		requireStatus(t, resp, http.StatusOK)
	})
}
