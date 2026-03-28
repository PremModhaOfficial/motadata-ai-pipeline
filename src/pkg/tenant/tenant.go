// Package tenant provides tenant resolution and context injection/extraction.
// [traces-to: SDK]
package tenant

import (
	"context"
	"fmt"
	"strings"

	apperrors "github.com/motadata/platform/pkg/errors"
)

type contextKey string

const (
	tenantIDKey contextKey = "tenant_id"
	userIDKey   contextKey = "user_id"
	requestIDKey contextKey = "request_id"
	rolesKey    contextKey = "roles"
)

// SchemaFromTenantID converts a tenant UUID to a PostgreSQL schema name.
// Format: t_{first8hex} e.g., "t_a1b2c3d4"
// ALL services MUST use this -- never derive schema locally.
func SchemaFromTenantID(tenantID string) string {
	clean := strings.ReplaceAll(tenantID, "-", "")
	if len(clean) < 8 {
		return "t_" + clean
	}
	return "t_" + clean[:8]
}

// Validate checks that a tenant ID is non-empty and well-formed.
func Validate(tenantID string) error {
	if tenantID == "" {
		return &apperrors.AppError{
			Code:    apperrors.ErrValidation.Code,
			Message: "tenant_id is required",
		}
	}
	clean := strings.ReplaceAll(tenantID, "-", "")
	if len(clean) < 8 {
		return &apperrors.AppError{
			Code:    apperrors.ErrValidation.Code,
			Message: fmt.Sprintf("tenant_id '%s' is too short", tenantID),
		}
	}
	return nil
}

// WithTenantID stores the tenant ID in the context.
func WithTenantID(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, tenantIDKey, tenantID)
}

// FromContext extracts the tenant ID from the context.
func FromContext(ctx context.Context) (string, error) {
	v := ctx.Value(tenantIDKey)
	if v == nil {
		return "", &apperrors.AppError{
			Code:    apperrors.ErrUnauthorized.Code,
			Message: "tenant_id not found in context",
		}
	}
	tid, ok := v.(string)
	if !ok || tid == "" {
		return "", &apperrors.AppError{
			Code:    apperrors.ErrUnauthorized.Code,
			Message: "tenant_id is empty or invalid",
		}
	}
	return tid, nil
}

// WithUserID stores the user ID in the context.
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

// UserIDFromContext extracts the user ID from the context.
func UserIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(userIDKey).(string)
	return v
}

// WithRequestID stores the request ID in the context.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// RequestIDFromContext extracts the request ID from the context.
func RequestIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(requestIDKey).(string)
	return v
}

// WithRoles stores roles in the context.
func WithRoles(ctx context.Context, roles []string) context.Context {
	return context.WithValue(ctx, rolesKey, roles)
}

// RolesFromContext extracts roles from the context.
func RolesFromContext(ctx context.Context) []string {
	v, _ := ctx.Value(rolesKey).([]string)
	return v
}

// TenantContext holds tenant-scoped request metadata.
// Used by the API gateway to propagate identity through NATS headers.
type TenantContext struct {
	TenantID  string
	ActorID   string
	RequestID string
}

type tenantContextKey struct{}

// WithTenant stores TenantContext in the context.
func WithTenant(ctx context.Context, tc *TenantContext) context.Context {
	ctx = WithTenantID(ctx, tc.TenantID)
	ctx = WithUserID(ctx, tc.ActorID)
	ctx = WithRequestID(ctx, tc.RequestID)
	return context.WithValue(ctx, tenantContextKey{}, tc)
}

// TenantFromContext extracts TenantContext from the context.
func TenantFromContext(ctx context.Context) *TenantContext {
	v, _ := ctx.Value(tenantContextKey{}).(*TenantContext)
	return v
}
