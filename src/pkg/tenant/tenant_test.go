// Package tenant tests.
// [traces-to: SDK]
package tenant

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSchemaFromTenantID(t *testing.T) {
	tests := []struct {
		tenantID string
		want     string
	}{
		{"a1b2c3d4-e5f6-7890-abcd-ef1234567890", "t_a1b2c3d4"},
		{"12345678-1234-1234-1234-123456789012", "t_12345678"},
		{"short", "t_short"},
	}
	for _, tt := range tests {
		t.Run(tt.tenantID, func(t *testing.T) {
			got := SchemaFromTenantID(tt.tenantID)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestValidate(t *testing.T) {
	assert.NoError(t, Validate("a1b2c3d4-e5f6-7890-abcd-ef1234567890"))
	assert.Error(t, Validate(""))
	assert.Error(t, Validate("short"))
}

func TestWithTenantID_FromContext(t *testing.T) {
	ctx := WithTenantID(context.Background(), "test-tenant-id-1234")
	tid, err := FromContext(ctx)
	require.NoError(t, err)
	assert.Equal(t, "test-tenant-id-1234", tid)
}

func TestFromContext_Missing(t *testing.T) {
	_, err := FromContext(context.Background())
	assert.Error(t, err)
}

func TestWithUserID_UserIDFromContext(t *testing.T) {
	ctx := WithUserID(context.Background(), "user-123")
	assert.Equal(t, "user-123", UserIDFromContext(ctx))
}

func TestWithRequestID_RequestIDFromContext(t *testing.T) {
	ctx := WithRequestID(context.Background(), "req-456")
	assert.Equal(t, "req-456", RequestIDFromContext(ctx))
}

func TestWithRoles_RolesFromContext(t *testing.T) {
	ctx := WithRoles(context.Background(), []string{"admin", "user"})
	roles := RolesFromContext(ctx)
	assert.Equal(t, []string{"admin", "user"}, roles)
}

func TestRolesFromContext_Empty(t *testing.T) {
	roles := RolesFromContext(context.Background())
	assert.Nil(t, roles)
}
