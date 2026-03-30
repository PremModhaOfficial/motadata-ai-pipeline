//go:build e2e

package e2e

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// ─────────────────────────────────────────────────────────────────────────────
// Email Notification E2E Tests
//
// Covers: SMTP configuration, email templates CRUD, template toggle,
// test email sending, and event-driven notification delivery verification.
// [traces-to: EP-FND-06, EP-FND-07]
// ─────────────────────────────────────────────────────────────────────────────

func TestNotification_SMTPConfig(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	t.Run("upsert_smtp_config", func(t *testing.T) {
		resp := authed.put(t, "/v1/smtp", map[string]interface{}{
			"host":       "mailhog",
			"port":       1025,
			"encryption": "none",
			"from_email": "noreply@e2e-test.example.com",
			"from_name":  "E2E Test Platform",
		})
		requireStatus(t, resp, http.StatusOK)
	})

	t.Run("get_smtp_config", func(t *testing.T) {
		resp := authed.get(t, "/v1/smtp")
		requireStatus(t, resp, http.StatusOK)

		var result map[string]interface{}
		unmarshalResponse(t, resp, &result)
		data := result["data"].(map[string]interface{})
		assert.Equal(t, "mailhog", data["host"])
	})

	t.Run("send_test_email", func(t *testing.T) {
		resp := authed.post(t, "/v1/smtp/test", map[string]interface{}{
			"to": "test@e2e-test.example.com",
		})
		requireStatus(t, resp, http.StatusOK)
	})
}

func TestNotification_EmailTemplates(t *testing.T) {
	client := newAPIClient(t, testTenantID())
	authed := ensureAuthedClient(t, client)

	templateName := uniqueName("e2e-template")

	t.Run("create_email_template", func(t *testing.T) {
		resp := authed.post(t, "/v1/templates", map[string]interface{}{
			"name":       templateName,
			"event_type": "user.created." + uniqueName("evt"),
			"subject":    "Welcome {{.UserName}}",
			"body_html":  "<p>Welcome to the platform, {{.UserName}}!</p>",
			"body_text":  "Welcome to the platform, {{.UserName}}!",
			"is_active":  true,
		})
		requireStatus(t, resp, http.StatusCreated)
		templateID := extractID(t, resp)

		t.Run("get_template", func(t *testing.T) {
			resp := authed.get(t, "/v1/templates/"+templateID)
			requireStatus(t, resp, http.StatusOK)

			var result map[string]interface{}
			unmarshalResponse(t, resp, &result)
			data := result["data"].(map[string]interface{})
			assert.Equal(t, templateName, data["name"])
		})

		t.Run("update_template", func(t *testing.T) {
			resp := authed.patch(t, "/v1/templates/"+templateID, map[string]interface{}{
				"subject": "Updated: Welcome {{.UserName}}",
			})
			requireStatus(t, resp, http.StatusOK)
		})

		t.Run("toggle_template_active", func(t *testing.T) {
			resp := authed.post(t, fmt.Sprintf("/v1/templates/%s/toggle", templateID), nil)
			requireStatus(t, resp, http.StatusOK)
		})

		t.Run("delete_template", func(t *testing.T) {
			resp := authed.del(t, "/v1/templates/"+templateID)
			requireStatus(t, resp, http.StatusNoContent)

			// Verify deletion.
			getResp := authed.get(t, "/v1/templates/"+templateID)
			assert.Equal(t, http.StatusNotFound, getResp.StatusCode,
				"deleted template should return 404")
		})
	})

	t.Run("list_templates", func(t *testing.T) {
		resp := authed.get(t, "/v1/templates")
		requireStatus(t, resp, http.StatusOK)
	})
}

func TestNotification_TenantIsolation(t *testing.T) {
	tenantA := testTenantID()
	tenantB := testTenantIDB()

	clientA := newAPIClient(t, tenantA)
	clientB := newAPIClient(t, tenantB)
	authedA := ensureAuthedClient(t, clientA)
	authedB := ensureAuthedClientForTenant(t, clientB, tenantB)

	// Create template in Tenant A.
	resp := authedA.post(t, "/v1/templates", map[string]interface{}{
		"name":       uniqueName("iso-template-a"),
		"event_type": "incident.created." + uniqueName("evt"),
		"subject":    "Tenant A template",
		"body_html":  "<p>Tenant A</p>",
		"body_text":  "Tenant A",
		"is_active":  true,
	})
	requireStatus(t, resp, http.StatusCreated)
	templateAID := extractID(t, resp)

	t.Run("tenant_b_cannot_access_tenant_a_template", func(t *testing.T) {
		resp := authedB.get(t, "/v1/templates/"+templateAID)
		assert.True(t, resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden,
			"Tenant B should not see Tenant A template, got %d", resp.StatusCode)
	})
}
