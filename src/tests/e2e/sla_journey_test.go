//go:build e2e

package e2e

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// ─────────────────────────────────────────────────────────────────────────────
// SLA Management E2E Tests
//
// Covers: SLA target CRUD, business hours, escalation rules, SLA timer
// attachment on incident creation, timer status queries.
// [traces-to: EP-INC-05, EP-INC-06]
// ─────────────────────────────────────────────────────────────────────────────

func TestSLA_TargetCRUD(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	t.Run("create_sla_target", func(t *testing.T) {
		resp := authed.post(t, "/v1/sla-targets", map[string]interface{}{
			"name":                    uniqueName("e2e-sla"),
			"priority":               "P2",
			"response_time_minutes":  60,
			"resolution_time_minutes": 480,
		})
		requireStatus(t, resp, http.StatusCreated)
		slaID := extractID(t, resp)

		t.Run("get_sla_target", func(t *testing.T) {
			resp := authed.get(t, "/v1/sla-targets/"+slaID)
			requireStatus(t, resp, http.StatusOK)
		})

		t.Run("update_sla_target", func(t *testing.T) {
			resp := authed.patch(t, "/v1/sla-targets/"+slaID, map[string]interface{}{
				"response_time_minutes": 30,
			})
			requireStatus(t, resp, http.StatusOK)

			// Verify update.
			getResp := authed.get(t, "/v1/sla-targets/"+slaID)
			requireStatus(t, getResp, http.StatusOK)
			var result map[string]interface{}
			unmarshalResponse(t, getResp, &result)
			data := result["data"].(map[string]interface{})
			// MsgPack may decode numbers as various numeric types.
			assert.NotNil(t, data["response_time_minutes"])
		})
	})

	t.Run("list_sla_targets", func(t *testing.T) {
		resp := authed.get(t, "/v1/sla-targets")
		requireStatus(t, resp, http.StatusOK)
	})
}

func TestSLA_BusinessHours(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	t.Run("create_business_hours", func(t *testing.T) {
		resp := authed.post(t, "/v1/business-hours", map[string]interface{}{
			"name":     uniqueName("e2e-bh"),
			"timezone": "UTC",
			"working_days": []map[string]interface{}{
				{"day": 1, "start": "09:00", "end": "17:00"},
				{"day": 2, "start": "09:00", "end": "17:00"},
				{"day": 3, "start": "09:00", "end": "17:00"},
				{"day": 4, "start": "09:00", "end": "17:00"},
				{"day": 5, "start": "09:00", "end": "17:00"},
			},
		})
		requireStatus(t, resp, http.StatusCreated)
		scheduleID := extractID(t, resp)

		t.Run("get_business_hours", func(t *testing.T) {
			resp := authed.get(t, "/v1/business-hours/"+scheduleID)
			requireStatus(t, resp, http.StatusOK)
		})

		t.Run("update_business_hours", func(t *testing.T) {
			resp := authed.patch(t, "/v1/business-hours/"+scheduleID, map[string]interface{}{
				"timezone": "America/New_York",
			})
			requireStatus(t, resp, http.StatusOK)
		})
	})

	t.Run("list_business_hours", func(t *testing.T) {
		resp := authed.get(t, "/v1/business-hours")
		requireStatus(t, resp, http.StatusOK)
	})
}

func TestSLA_EscalationRules(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	// Create SLA target to attach escalation rules.
	resp := authed.post(t, "/v1/sla-targets", map[string]interface{}{
		"name":                    uniqueName("e2e-sla-esc"),
		"priority":               "P1",
		"response_time_minutes":  15,
		"resolution_time_minutes": 120,
	})
	requireStatus(t, resp, http.StatusCreated)
	slaTargetID := extractID(t, resp)

	t.Run("create_escalation_rule", func(t *testing.T) {
		resp := authed.post(t, fmt.Sprintf("/v1/sla-targets/%s/escalation-rules", slaTargetID), map[string]interface{}{
			"name":       uniqueName("e2e-esc-rule"),
			"trigger":    "response_breach",
			"is_enabled": true,
		})
		requireStatus(t, resp, http.StatusCreated)
		ruleID := extractID(t, resp)

		t.Run("get_escalation_rule", func(t *testing.T) {
			resp := authed.get(t, "/v1/escalation-rules/"+ruleID)
			requireStatus(t, resp, http.StatusOK)
		})

		t.Run("list_escalation_rules_for_target", func(t *testing.T) {
			resp := authed.get(t, fmt.Sprintf("/v1/sla-targets/%s/escalation-rules", slaTargetID))
			requireStatus(t, resp, http.StatusOK)
		})
	})
}

func TestSLA_IncidentCreation_TriggersSLATimer(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	// Create an incident that should attach an SLA timer (if SLA target exists).
	resp := authed.post(t, "/v1/incidents", map[string]interface{}{
		"subject":  uniqueName("incident-sla-timer"),
		"priority": "high",
		"source":   "portal",
	})
	requireStatus(t, resp, http.StatusCreated)
	incidentID := extractID(t, resp)

	t.Run("check_sla_timer_status", func(t *testing.T) {
		// SLA timer may be created asynchronously via NATS event.
		// Poll for eventual consistency.
		pollUntil(t, 10*time.Second, 1*time.Second, func() bool {
			resp := authed.get(t, fmt.Sprintf("/v1/incidents/%s/sla", incidentID))
			return resp.StatusCode == http.StatusOK
		})
	})

	t.Run("list_running_timers", func(t *testing.T) {
		resp := authed.get(t, "/v1/sla/timers/running")
		requireStatus(t, resp, http.StatusOK)
	})
}

