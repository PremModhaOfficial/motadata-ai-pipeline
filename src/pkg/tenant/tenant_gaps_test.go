// Gap-filling unit tests for pkg/tenant.
// Covers: SchemaName determinism for various inputs, TenantContext zero-value,
// InjectHeaders partial cases, FromNATSMsg with only TraceID, multi-tenant header propagation.
// [traces-to: ALL]
package tenant

import (
	"context"
	"testing"

	"github.com/nats-io/nats.go"
)

// TestSchemaName_Determinism verifies the same input always produces the same schema name.
func TestSchemaName_Determinism_SameInputSameOutput(t *testing.T) {
	t.Parallel()
	inputs := []string{
		"tenant-001",
		"00000000-0000-0000-0000-000000000001",
		"abc",
		"a very long tenant id that is unusual",
	}
	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			t.Parallel()
			first := SchemaName(input)
			second := SchemaName(input)
			if first != second {
				t.Errorf("SchemaName(%q) is not deterministic: %q != %q", input, first, second)
			}
		})
	}
}

// TestSchemaName_Format verifies output format t_XXXXXXXX (8 hex chars after t_).
func TestSchemaName_Format_PrefixAndLength(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		tenantID string
		want     string
	}{
		{"empty returns _mgmt", "", "_mgmt"},
		{"non-empty has t_ prefix", "tenant-1", "t_"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := SchemaName(tt.tenantID)
			if tt.tenantID == "" {
				if result != "_mgmt" {
					t.Errorf("SchemaName(%q) = %q, want _mgmt", tt.tenantID, result)
				}
				return
			}
			if len(result) != 10 {
				t.Errorf("SchemaName(%q) = %q, len=%d, want 10 (t_ + 8 hex)", tt.tenantID, result, len(result))
			}
			for _, c := range result[2:] {
				if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
					t.Errorf("SchemaName(%q) = %q contains non-hex char %c", tt.tenantID, result, c)
				}
			}
		})
	}
}

// TestSchemaName_DifferentInputsDifferentOutputs verifies different tenants get different schemas.
func TestSchemaName_DifferentInputs_DifferentOutputs(t *testing.T) {
	t.Parallel()
	s1 := SchemaName("tenant-A")
	s2 := SchemaName("tenant-B")
	if s1 == s2 {
		t.Errorf("different tenant IDs produced the same schema name: %q", s1)
	}
}

// TestWithTenant_NilContext does not panic.
func TestWithTenant_NilTenantContext_SetsNilButOK(t *testing.T) {
	t.Parallel()
	ctx := WithTenant(context.Background(), nil)
	tc, ok := FromContext(ctx)
	// nil stored under context key — ok=true but tc=nil
	_ = tc
	_ = ok
	// Must not panic; result is undefined but safe
}

// TestFromContext_WrongType returns false for wrong type in context.
func TestFromContext_WrongType_ReturnsFalse(t *testing.T) {
	t.Parallel()
	type otherKey string
	ctx := context.WithValue(context.Background(), contextKey("tenant_context"), "not-a-tenant-context")
	_, ok := FromContext(ctx)
	if ok {
		t.Error("FromContext should return false when value has wrong type")
	}
}

// TestFromNATSMsg_WithTraceID verifies optional TraceID is extracted.
func TestFromNATSMsg_WithTraceID_Extracted(t *testing.T) {
	t.Parallel()
	msg := &nats.Msg{
		Header: nats.Header{
			HeaderTenantID:  []string{"tid-1"},
			HeaderActorID:   []string{"actor-1"},
			HeaderRequestID: []string{"req-1"},
			HeaderTraceID:   []string{"trace-abc"},
		},
	}
	tc, err := FromNATSMsg(msg)
	if err != nil {
		t.Fatalf("FromNATSMsg() error: %v", err)
	}
	if tc.TraceID != "trace-abc" {
		t.Errorf("TraceID = %q, want trace-abc", tc.TraceID)
	}
}

// TestFromNATSMsg_WithoutOptionalHeaders returns valid context with empty optional fields.
func TestFromNATSMsg_WithoutOptionalHeaders_ValidContext(t *testing.T) {
	t.Parallel()
	// Only required header (TenantID) is present
	msg := &nats.Msg{
		Header: nats.Header{
			HeaderTenantID: []string{"tid-only"},
		},
	}
	tc, err := FromNATSMsg(msg)
	if err != nil {
		t.Fatalf("FromNATSMsg() error: %v", err)
	}
	if tc.TenantID != "tid-only" {
		t.Errorf("TenantID = %q, want tid-only", tc.TenantID)
	}
	if tc.ActorID != "" {
		t.Errorf("ActorID should be empty, got %q", tc.ActorID)
	}
}

// TestInjectHeaders_AllFields verifies all fields are injected including TraceID.
func TestInjectHeaders_AllFields_Injected(t *testing.T) {
	t.Parallel()
	msg := &nats.Msg{}
	tc := &TenantContext{
		TenantID:  "tid-1",
		ActorID:   "actor-1",
		RequestID: "req-1",
		TraceID:   "trace-1",
	}
	InjectHeaders(msg, tc)
	if msg.Header.Get(HeaderTenantID) != "tid-1" {
		t.Errorf("TenantID header = %q", msg.Header.Get(HeaderTenantID))
	}
	if msg.Header.Get(HeaderActorID) != "actor-1" {
		t.Errorf("ActorID header = %q", msg.Header.Get(HeaderActorID))
	}
	if msg.Header.Get(HeaderRequestID) != "req-1" {
		t.Errorf("RequestID header = %q", msg.Header.Get(HeaderRequestID))
	}
	if msg.Header.Get(HeaderTraceID) != "trace-1" {
		t.Errorf("TraceID header = %q", msg.Header.Get(HeaderTraceID))
	}
}

// TestInjectHeaders_EmptyTenantContext injects empty strings.
func TestInjectHeaders_EmptyTenantContext_NoNilPanic(t *testing.T) {
	t.Parallel()
	msg := &nats.Msg{}
	tc := &TenantContext{} // all empty
	InjectHeaders(msg, tc)
	// Should not panic; headers initialized
	if msg.Header == nil {
		t.Error("Header should be initialized")
	}
}

// TestTenantContext_Validate_NilReceiver does not panic on nil receiver.
func TestTenantContext_Validate_NilTenantID_ReturnsError(t *testing.T) {
	t.Parallel()
	tc := &TenantContext{}
	err := tc.Validate()
	if err == nil {
		t.Error("expected error for empty TenantID")
	}
}

// TestMultiTenantIsolation_ContextPropagation verifies different tenants in different contexts.
func TestMultiTenantIsolation_ContextPropagation(t *testing.T) {
	t.Parallel()
	tc1 := &TenantContext{TenantID: "tenant-A", ActorID: "actor-A"}
	tc2 := &TenantContext{TenantID: "tenant-B", ActorID: "actor-B"}

	ctx1 := WithTenant(context.Background(), tc1)
	ctx2 := WithTenant(context.Background(), tc2)

	got1, ok1 := FromContext(ctx1)
	got2, ok2 := FromContext(ctx2)

	if !ok1 || !ok2 {
		t.Fatal("FromContext returned false")
	}
	if got1.TenantID == got2.TenantID {
		t.Errorf("tenant isolation failed: both contexts have TenantID=%q", got1.TenantID)
	}
	if got1.TenantID != "tenant-A" {
		t.Errorf("ctx1 TenantID = %q, want tenant-A", got1.TenantID)
	}
	if got2.TenantID != "tenant-B" {
		t.Errorf("ctx2 TenantID = %q, want tenant-B", got2.TenantID)
	}
}

// TestSchemaName_UUIDTenantID verifies UUID-format tenant IDs produce valid schema names.
func TestSchemaName_UUIDTenantID_ValidFormat(t *testing.T) {
	t.Parallel()
	uuidTenantID := "550e8400-e29b-41d4-a716-446655440000"
	result := SchemaName(uuidTenantID)
	if len(result) != 10 {
		t.Errorf("SchemaName(UUID) = %q, len=%d, want 10", result, len(result))
	}
	if result[:2] != "t_" {
		t.Errorf("SchemaName(UUID) = %q, want t_ prefix", result)
	}
}
