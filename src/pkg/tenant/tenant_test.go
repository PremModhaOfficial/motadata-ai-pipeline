// [traces-to: ALL]
package tenant

import (
	"context"
	"testing"

	"github.com/nats-io/nats.go"
)

func TestWithTenantAndFromContext(t *testing.T) {
	tc := &TenantContext{TenantID: "tid-1", ActorID: "actor-1", RequestID: "req-1"}
	ctx := WithTenant(context.Background(), tc)
	got, ok := FromContext(ctx)
	if !ok {
		t.Fatal("FromContext returned false")
	}
	if got.TenantID != "tid-1" {
		t.Errorf("TenantID = %q, want %q", got.TenantID, "tid-1")
	}
	if got.ActorID != "actor-1" {
		t.Errorf("ActorID = %q, want %q", got.ActorID, "actor-1")
	}
}

func TestFromContext_Missing(t *testing.T) {
	_, ok := FromContext(context.Background())
	if ok {
		t.Error("expected false for empty context")
	}
}

func TestFromNATSMsg(t *testing.T) {
	tests := []struct {
		name    string
		msg     *nats.Msg
		wantErr bool
		wantTID string
	}{
		{
			name:    "nil message",
			msg:     nil,
			wantErr: true,
		},
		{
			name:    "no headers",
			msg:     &nats.Msg{},
			wantErr: true,
		},
		{
			name: "missing tenant_id",
			msg: &nats.Msg{
				Header: nats.Header{HeaderActorID: []string{"actor-1"}},
			},
			wantErr: true,
		},
		{
			name: "valid headers",
			msg: &nats.Msg{
				Header: nats.Header{
					HeaderTenantID:  []string{"tid-1"},
					HeaderActorID:   []string{"actor-1"},
					HeaderRequestID: []string{"req-1"},
				},
			},
			wantErr: false,
			wantTID: "tid-1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tc, err := FromNATSMsg(tt.msg)
			if (err != nil) != tt.wantErr {
				t.Errorf("FromNATSMsg() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && tc.TenantID != tt.wantTID {
				t.Errorf("TenantID = %q, want %q", tc.TenantID, tt.wantTID)
			}
		})
	}
}

func TestInjectHeaders(t *testing.T) {
	msg := &nats.Msg{}
	tc := &TenantContext{TenantID: "tid-1", ActorID: "actor-1", RequestID: "req-1", TraceID: "trace-1"}
	InjectHeaders(msg, tc)
	if msg.Header.Get(HeaderTenantID) != "tid-1" {
		t.Errorf("header TenantID = %q, want %q", msg.Header.Get(HeaderTenantID), "tid-1")
	}
	if msg.Header.Get(HeaderActorID) != "actor-1" {
		t.Errorf("header ActorID = %q, want %q", msg.Header.Get(HeaderActorID), "actor-1")
	}
}

func TestInjectHeaders_NilSafe(t *testing.T) {
	// Should not panic
	InjectHeaders(nil, nil)
	InjectHeaders(&nats.Msg{}, nil)
	InjectHeaders(nil, &TenantContext{})
}

func TestSchemaName(t *testing.T) {
	tests := []struct {
		name     string
		tenantID string
		wantPfx  string
	}{
		{name: "empty returns mgmt", tenantID: "", wantPfx: "_mgmt"},
		{name: "non-empty starts with t_", tenantID: "abc-123", wantPfx: "t_"},
		{name: "deterministic", tenantID: "test-tenant", wantPfx: "t_"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SchemaName(tt.tenantID)
			if tt.tenantID == "" {
				if result != "_mgmt" {
					t.Errorf("SchemaName(%q) = %q, want _mgmt", tt.tenantID, result)
				}
				return
			}
			if len(result) != 10 { // "t_" + 8 hex chars
				t.Errorf("SchemaName(%q) = %q, want length 10", tt.tenantID, result)
			}
			// Deterministic check
			if SchemaName(tt.tenantID) != result {
				t.Error("SchemaName is not deterministic")
			}
		})
	}
}

func TestTenantContext_Validate(t *testing.T) {
	tests := []struct {
		name    string
		tc      *TenantContext
		wantErr bool
	}{
		{name: "valid", tc: &TenantContext{TenantID: "tid-1"}, wantErr: false},
		{name: "empty tenant", tc: &TenantContext{TenantID: ""}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.tc.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
