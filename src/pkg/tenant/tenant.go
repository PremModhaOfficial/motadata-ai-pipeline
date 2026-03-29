// Package tenant provides tenant context propagation through NATS messages
// and context.Context. Every request carries tenant identity, actor identity,
// and a correlation ID for distributed tracing.
// [traces-to: ALL]
package tenant

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/nats-io/nats.go"
)

type contextKey string

const tenantContextKey contextKey = "tenant_context"

// TenantContext holds tenant and actor information extracted from NATS headers.
type TenantContext struct {
	TenantID  string `msgpack:"tenant_id"`
	ActorID   string `msgpack:"actor_id"`
	RequestID string `msgpack:"request_id"`
	TraceID   string `msgpack:"trace_id"`
}

// NATS header keys for tenant context propagation.
const (
	HeaderTenantID  = "X-Tenant-Id"
	HeaderActorID   = "X-Actor-Id"
	HeaderRequestID = "X-Request-Id"
	HeaderTraceID   = "X-Trace-Id"
)

// WithTenant injects a TenantContext into the given context.
func WithTenant(ctx context.Context, tc *TenantContext) context.Context {
	return context.WithValue(ctx, tenantContextKey, tc)
}

// FromContext extracts TenantContext from a context. Returns nil, false if not present.
func FromContext(ctx context.Context) (*TenantContext, bool) {
	tc, ok := ctx.Value(tenantContextKey).(*TenantContext)
	return tc, ok
}

// FromNATSMsg extracts tenant context from NATS message headers.
func FromNATSMsg(msg *nats.Msg) (*TenantContext, error) {
	if msg == nil {
		return nil, fmt.Errorf("tenant: message is nil")
	}
	tc := &TenantContext{}
	if msg.Header != nil {
		tc.TenantID = msg.Header.Get(HeaderTenantID)
		tc.ActorID = msg.Header.Get(HeaderActorID)
		tc.RequestID = msg.Header.Get(HeaderRequestID)
		tc.TraceID = msg.Header.Get(HeaderTraceID)
	}
	if tc.TenantID == "" {
		return nil, fmt.Errorf("tenant: %s header is required", HeaderTenantID)
	}
	return tc, nil
}

// InjectHeaders injects tenant context into NATS message headers.
func InjectHeaders(msg *nats.Msg, tc *TenantContext) {
	if msg == nil || tc == nil {
		return
	}
	if msg.Header == nil {
		msg.Header = nats.Header{}
	}
	msg.Header.Set(HeaderTenantID, tc.TenantID)
	msg.Header.Set(HeaderActorID, tc.ActorID)
	msg.Header.Set(HeaderRequestID, tc.RequestID)
	msg.Header.Set(HeaderTraceID, tc.TraceID)
}

// SchemaName derives the PostgreSQL schema name from a tenant ID.
// Format: t_{first 8 hex chars of SHA-256 hash of tenant ID}.
func SchemaName(tenantID string) string {
	if tenantID == "" {
		return "_mgmt"
	}
	h := sha256.Sum256([]byte(tenantID))
	return fmt.Sprintf("t_%s", hex.EncodeToString(h[:4]))
}

// Validate checks that the TenantContext has the minimum required fields.
func (tc *TenantContext) Validate() error {
	if tc.TenantID == "" {
		return fmt.Errorf("tenant: tenant_id is required")
	}
	return nil
}
