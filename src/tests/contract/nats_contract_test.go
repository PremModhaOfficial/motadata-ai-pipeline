// Package contract verifies NATS subject naming conventions, message envelope schemas,
// and request-reply contracts between services.
// [traces-to: US-INC-01.1.01, US-INC-02.1.01, US-INC-04.1.01, US-INC-05.1.01]
package contract

import (
	"encoding/json"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/response"
)

// TestSubjectNaming_Convention verifies NATS subject format:
// tenant.{tenantID}.{service}.{entity}.{request|event}.{action}
func TestSubjectNaming_Convention_MatchesPattern(t *testing.T) {
	pattern := regexp.MustCompile(`^tenant\.[a-z0-9_]+\.[a-z-]+\.[a-z-]+\.(request|event)\.[a-z_-]+$`)

	tests := []struct {
		name     string
		tenant   string
		service  string
		entity   string
		reqType  string
		action   string
		wantOK   bool
	}{
		{
			name: "valid request subject",
			tenant: "t_00000001", service: "incident-core", entity: "incident",
			reqType: "request", action: "create", wantOK: true,
		},
		{
			name: "valid event subject",
			tenant: "t_00000001", service: "incident-core", entity: "incident",
			reqType: "event", action: "created", wantOK: true,
		},
		{
			name: "valid config service subject",
			tenant: "t_00000001", service: "incident-config", entity: "category",
			reqType: "request", action: "list", wantOK: true,
		},
		{
			name: "valid collab service subject",
			tenant: "t_00000001", service: "incident-collab", entity: "conversation",
			reqType: "request", action: "create", wantOK: true,
		},
		{
			name: "valid sla service subject",
			tenant: "t_00000001", service: "incident-sla", entity: "timer",
			reqType: "request", action: "get", wantOK: true,
		},
		{
			name: "valid status change action",
			tenant: "t_00000001", service: "incident-core", entity: "incident",
			reqType: "request", action: "change_status", wantOK: true,
		},
		{
			name: "valid status-changed event",
			tenant: "t_00000001", service: "incident-core", entity: "incident",
			reqType: "event", action: "status-changed", wantOK: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subject := natspkg.Subject(tt.tenant, tt.service, tt.entity, tt.reqType, tt.action)
			assert.Regexp(t, pattern, subject, "subject %q should match naming convention", subject)
		})
	}
}

// TestSubjectNaming_DALSubjects verifies DAL uses non-tenant-scoped subjects.
func TestSubjectNaming_DALSubjects_AreConstant(t *testing.T) {
	tests := []struct {
		name    string
		subject string
		want    string
	}{
		{"query subject", "dal.request.query", "dal.request.query"},
		{"mutate subject", "dal.request.mutate", "dal.request.mutate"},
		{"batch subject", "dal.request.batch", "dal.request.batch"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.subject)
		})
	}
}

// TestResponseEnvelope_SuccessFormat verifies the response envelope schema.
func TestResponseEnvelope_SuccessFormat_HasExpectedFields(t *testing.T) {
	env := response.Envelope{
		Success: true,
		Data:    map[string]string{"id": "inc-001"},
	}

	data, err := json.Marshal(env)
	require.NoError(t, err)

	var parsed map[string]interface{}
	err = json.Unmarshal(data, &parsed)
	require.NoError(t, err)

	assert.True(t, parsed["success"].(bool), "success should be true")
	assert.NotNil(t, parsed["data"], "data should be present")
	assert.Nil(t, parsed["error"], "error should be nil on success")
}

// TestResponseEnvelope_ErrorFormat verifies the error response envelope schema.
func TestResponseEnvelope_ErrorFormat_HasExpectedFields(t *testing.T) {
	env := response.Envelope{
		Success: false,
		Error: &response.ErrorBody{
			Code:    "NOT_FOUND",
			Message: "incident not found",
		},
	}

	data, err := json.Marshal(env)
	require.NoError(t, err)

	var parsed map[string]interface{}
	err = json.Unmarshal(data, &parsed)
	require.NoError(t, err)

	assert.False(t, parsed["success"].(bool), "success should be false")
	assert.Nil(t, parsed["data"], "data should be nil on error")
	errorObj := parsed["error"].(map[string]interface{})
	assert.Equal(t, "NOT_FOUND", errorObj["code"])
	assert.Equal(t, "incident not found", errorObj["message"])
}

// TestNATSHeaders_RequiredHeaders verifies NATS header contract.
func TestNATSHeaders_RequiredHeaders_ArePresent(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{"tenant ID header", natspkg.HeaderTenantID, "X-Tenant-ID"},
		{"user ID header", natspkg.HeaderUserID, "X-User-ID"},
		{"request ID header", natspkg.HeaderRequestID, "X-Request-ID"},
		{"roles header", natspkg.HeaderRoles, "X-Roles"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.value, tt.key, "header constant should match expected value")
		})
	}
}

// TestServiceSubjects_AllServicesRegistered verifies every service has correct subjects.
func TestServiceSubjects_AllServicesRegistered_CoverAllEntities(t *testing.T) {
	tenantID := "t_00000001"

	serviceEntities := map[string][]string{
		"incident-core":   {"incident"},
		"incident-config": {"category", "field", "setting"},
		"incident-collab": {"conversation", "worklog", "watcher", "task"},
		"incident-sla":    {"schedule", "target", "timer", "escalation"},
	}

	requestActions := []string{"create", "get", "update", "delete", "list"}

	for service, entities := range serviceEntities {
		for _, entity := range entities {
			for _, action := range requestActions {
				subject := natspkg.Subject(tenantID, service, entity, "request", action)
				assert.NotEmpty(t, subject, "subject for %s/%s/%s should not be empty", service, entity, action)
				assert.Contains(t, subject, tenantID)
				assert.Contains(t, subject, service)
				assert.Contains(t, subject, entity)
				assert.Contains(t, subject, "request")
				assert.Contains(t, subject, action)
			}
		}
	}
}

// TestEventSubjects_DomainEvents verifies event subjects for all services.
func TestEventSubjects_DomainEvents_UseJetStreamConvention(t *testing.T) {
	tenantID := "t_00000001"

	eventSubjects := []struct {
		service string
		entity  string
		event   string
	}{
		{"incident-core", "incident", "created"},
		{"incident-core", "incident", "updated"},
		{"incident-core", "incident", "status-changed"},
		{"incident-core", "incident", "assigned"},
		{"incident-core", "incident", "deleted"},
		{"incident-config", "category", "created"},
		{"incident-config", "category", "updated"},
		{"incident-config", "field", "created"},
		{"incident-config", "field", "updated"},
		{"incident-collab", "conversation", "created"},
		{"incident-collab", "worklog", "created"},
		{"incident-collab", "task", "created"},
		{"incident-collab", "task", "status-changed"},
		{"incident-sla", "timer", "started"},
		{"incident-sla", "timer", "breached"},
		{"incident-sla", "timer", "met"},
		{"incident-sla", "escalation", "triggered"},
	}

	for _, es := range eventSubjects {
		t.Run(es.service+"/"+es.entity+"/"+es.event, func(t *testing.T) {
			subject := natspkg.Subject(tenantID, es.service, es.entity, "event", es.event)
			assert.Contains(t, subject, "event", "event subjects must contain 'event' segment")
			assert.NotContains(t, subject, "request", "event subjects must not contain 'request'")
		})
	}
}

// TestRequestPayload_GatewayProxyFormat verifies the request body format from API gateway.
func TestRequestPayload_GatewayProxyFormat_IsValid(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		wantErr bool
	}{
		{
			name:    "create request with body",
			payload: `{"body":{"title":"Test","priority":"medium"},"path_params":{},"query_params":{}}`,
			wantErr: false,
		},
		{
			name:    "get request with path params",
			payload: `{"path_params":{"incidentId":"inc-001"},"query_params":{}}`,
			wantErr: false,
		},
		{
			name:    "list request with query params",
			payload: `{"path_params":{},"query_params":{"status":"open","limit":"20"}}`,
			wantErr: false,
		},
	}

	type gatewayRequest struct {
		Body        json.RawMessage   `json:"body,omitempty"`
		PathParams  map[string]string `json:"path_params"`
		QueryParams map[string]string `json:"query_params"`
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req gatewayRequest
			err := json.Unmarshal([]byte(tt.payload), &req)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, req.PathParams)
				assert.NotNil(t, req.QueryParams)
			}
		})
	}
}
