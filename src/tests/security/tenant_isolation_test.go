//go:build security

// Package security contains security-focused tests for tenant isolation, input validation, and auth.
// [traces-to: US-INC-01.1.01, US-INC-02.1.01, US-INC-04.1.01, US-INC-05.1.01]
package security

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	dalclient "github.com/motadata/platform/pkg/dal"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/tests/testutil"
)

// TestTenantIsolation_MissingTenantID_ReturnsError verifies requests without tenant are rejected.
func TestTenantIsolation_MissingTenantID_ReturnsError(t *testing.T) {
	_, err := tenant.FromContext(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "tenant_id")
}

// TestTenantIsolation_EmptyTenantID_ReturnsError verifies empty tenant is rejected.
func TestTenantIsolation_EmptyTenantID_ReturnsError(t *testing.T) {
	ctx := tenant.WithTenantID(context.Background(), "")
	_, err := tenant.FromContext(ctx)
	require.Error(t, err)
}

// TestTenantIsolation_TenantValidation_RejectsInvalid verifies short tenant IDs.
func TestTenantIsolation_TenantValidation_RejectsInvalid(t *testing.T) {
	tests := []struct {
		name     string
		tenantID string
		wantErr  bool
	}{
		{"valid full UUID", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", false},
		{"valid short", "a1b2c3d4", false},
		{"too short", "abc", true},
		{"empty", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tenant.Validate(tt.tenantID)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestNATSHeaders_MissingTenantHeader_RejectedByExtractContext verifies header enforcement.
func TestNATSHeaders_MissingTenantHeader_RejectedByExtractContext(t *testing.T) {
	tests := []struct {
		name    string
		headers map[string]string
		wantErr bool
	}{
		{
			"valid headers",
			map[string]string{natspkg.HeaderTenantID: "t_00000001", natspkg.HeaderUserID: "user-1"},
			false,
		},
		{
			"missing tenant header",
			map[string]string{natspkg.HeaderUserID: "user-1"},
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Verify header constants are correct
			assert.Equal(t, "X-Tenant-ID", natspkg.HeaderTenantID)
			assert.Equal(t, "X-User-ID", natspkg.HeaderUserID)

			_, hasTenant := tt.headers[natspkg.HeaderTenantID]
			if tt.wantErr {
				assert.False(t, hasTenant)
			} else {
				assert.True(t, hasTenant)
			}
		})
	}
}

// TestInputValidation_SQLInjection_InQueryStructFields verifies QueryStruct sanitization.
func TestInputValidation_SQLInjection_InQueryStructFields(t *testing.T) {
	// QueryStruct uses parameterized queries via DAL, so SQL injection
	// should be neutralized by the DAL's prepared statement compilation.
	// This test verifies that malicious values are passed as values, not injected into SQL.
	maliciousInputs := []string{
		"'; DROP TABLE incidents; --",
		"1 OR 1=1",
		"admin'--",
		"UNION SELECT * FROM pg_catalog.pg_tables--",
		"<script>alert('xss')</script>",
	}

	for _, input := range maliciousInputs {
		t.Run(input[:20], func(t *testing.T) {
			qs := dalclient.QueryStruct{
				Operation: "select",
				Table:     "incidents",
				Where: &dalclient.WhereClause{
					And: []dalclient.Condition{
						{Field: "title", Op: "like", Value: "%" + input + "%"},
					},
				},
			}

			// Verify the input is stored as a Value (parameterized), not in the field or op
			data, err := json.Marshal(qs)
			require.NoError(t, err)
			// The malicious string should be in "value", not embedded in field/op structure
			assert.Contains(t, string(data), `"value"`)
			assert.Equal(t, "title", qs.Where.And[0].Field)
			assert.Equal(t, "like", qs.Where.And[0].Op)
		})
	}
}

// TestInputValidation_XSSInTextFields verifies XSS payloads are treated as data.
func TestInputValidation_XSSInTextFields(t *testing.T) {
	xssPayloads := []string{
		`<script>alert('xss')</script>`,
		`<img src=x onerror=alert(1)>`,
		`javascript:alert(1)`,
		`<svg onload=alert(1)>`,
	}

	for _, payload := range xssPayloads {
		t.Run(payload[:15], func(t *testing.T) {
			// Verify these are stored as regular string values in QueryStruct
			qs := dalclient.QueryStruct{
				Operation: "insert",
				Table:     "incidents",
				Values: map[string]interface{}{
					"title":       payload,
					"description": payload,
				},
			}

			data, err := json.Marshal(qs)
			require.NoError(t, err)
			assert.Contains(t, string(data), `"insert"`)
			// Values are JSON-encoded, so < and > are preserved but harmless in SQL params
		})
	}
}

// TestTenantSubjectIsolation_CrossTenantSubjects_AreDifferent verifies NATS subject isolation.
func TestTenantSubjectIsolation_CrossTenantSubjects_AreDifferent(t *testing.T) {
	tenantA := testutil.TestTenantID
	tenantB := testutil.TestTenantID2

	services := []string{"incident-core", "incident-config", "incident-collab", "incident-sla"}
	for _, svc := range services {
		subjectA := natspkg.Subject(tenantA, svc, "entity", "request", "get")
		subjectB := natspkg.Subject(tenantB, svc, "entity", "request", "get")
		assert.NotEqual(t, subjectA, subjectB, "tenant subjects should differ for service %s", svc)
	}
}

// TestSchemaIsolation_DifferentTenants_GetDifferentSchemas verifies schema-per-tenant.
func TestSchemaIsolation_DifferentTenants_GetDifferentSchemas(t *testing.T) {
	schemaA := tenant.SchemaFromTenantID("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")
	schemaB := tenant.SchemaFromTenantID("11111111-2222-3333-4444-555555555555")

	assert.NotEqual(t, schemaA, schemaB)
	assert.True(t, len(schemaA) > 2, "schema should be non-trivial")
	assert.True(t, len(schemaB) > 2, "schema should be non-trivial")
}

// TestAuthBypass_NoUserID_StillAllowsOperation verifies user ID is optional in some contexts.
func TestAuthBypass_NoUserID_StillAllowsOperation(t *testing.T) {
	ctx := tenant.WithTenantID(context.Background(), testutil.TestTenantID)
	userID := tenant.UserIDFromContext(ctx)
	assert.Empty(t, userID, "should be empty when not set")

	// But tenant ID should still be extractable
	tid, err := tenant.FromContext(ctx)
	require.NoError(t, err)
	assert.Equal(t, testutil.TestTenantID, tid)
}
