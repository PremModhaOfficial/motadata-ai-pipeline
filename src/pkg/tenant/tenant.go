// Package tenant provides tenant context propagation across services.
// STUB — sdk-implementor will provide the full implementation.
// [traces-to: all-services]
package tenant

import "context"

type contextKey struct{}

// TenantContext carries per-request tenant isolation data.
type TenantContext struct {
	TenantID   string
	SchemaName string
	ActorID    string
	Roles      []string
	RequestID  string
}

// WithTenant stores TenantContext in a context.
func WithTenant(ctx context.Context, tc *TenantContext) context.Context {
	return context.WithValue(ctx, contextKey{}, tc)
}

// FromContext retrieves TenantContext from a context.
func FromContext(ctx context.Context) (*TenantContext, bool) {
	tc, ok := ctx.Value(contextKey{}).(*TenantContext)
	return tc, ok
}
