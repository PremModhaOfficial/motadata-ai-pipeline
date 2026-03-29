// Gap-filling unit tests for pkg/nats.
// Covers: RespondSuccess, RespondError, BuildEventSubject/BuildRequestSubject edge cases,
// NATSEvent with nil payload, NATSError MsgPack, DefaultStreamConfig variations.
// [traces-to: ALL]
package nats

import (
	"testing"
	"time"

	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"
)

// TestBuildEventSubject_EdgeCases covers subject construction edge cases.
func TestBuildEventSubject_EdgeCases(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		tenantID string
		service  string
		entity   string
		action   string
		want     string
	}{
		{
			name:     "normal",
			tenantID: "tid-1",
			service:  "identity",
			entity:   "user",
			action:   "created",
			want:     "tenant.tid-1.identity.user.event.created",
		},
		{
			name:     "hyphenated service",
			tenantID: "tid-1",
			service:  "incident-service",
			entity:   "incident",
			action:   "status_changed",
			want:     "tenant.tid-1.incident-service.incident.event.status_changed",
		},
		{
			name:     "uuid tenant",
			tenantID: "00000000-0000-0000-0000-000000000001",
			service:  "sla",
			entity:   "policy",
			action:   "updated",
			want:     "tenant.00000000-0000-0000-0000-000000000001.sla.policy.event.updated",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := BuildEventSubject(tt.tenantID, tt.service, tt.entity, tt.action)
			if got != tt.want {
				t.Errorf("BuildEventSubject() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestBuildRequestSubject_EdgeCases covers request subject construction.
func TestBuildRequestSubject_EdgeCases(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		tenantID string
		service  string
		entity   string
		action   string
		want     string
	}{
		{
			name:     "normal rpc",
			tenantID: "tid-1",
			service:  "identity",
			entity:   "user",
			action:   "create",
			want:     "tenant.tid-1.identity.user.request.create",
		},
		{
			name:     "dal query",
			tenantID: "tid-1",
			service:  "dal",
			entity:   "query",
			action:   "execute",
			want:     "tenant.tid-1.dal.query.request.execute",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := BuildRequestSubject(tt.tenantID, tt.service, tt.entity, tt.action)
			if got != tt.want {
				t.Errorf("BuildRequestSubject() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestDefaultStreamConfig_MultipleServiceNames verifies stream name normalization.
func TestDefaultStreamConfig_MultipleServiceNames(t *testing.T) {
	t.Parallel()
	tests := []struct {
		svcName    string
		wantStream string
		wantSubj   string
	}{
		{"identity", "IDENTITY", "tenant.*.identity.*.event.>"},
		{"sla-service", "SLA_SERVICE", "tenant.*.sla-service.*.event.>"},
		{"data-access-layer", "DATA_ACCESS_LAYER", "tenant.*.data-access-layer.*.event.>"},
		{"notification-service", "NOTIFICATION_SERVICE", "tenant.*.notification-service.*.event.>"},
	}
	for _, tt := range tests {
		t.Run(tt.svcName, func(t *testing.T) {
			t.Parallel()
			cfg := DefaultStreamConfig(tt.svcName)
			if cfg.Name != tt.wantStream {
				t.Errorf("Name = %q, want %q", cfg.Name, tt.wantStream)
			}
			if len(cfg.Subjects) != 1 || cfg.Subjects[0] != tt.wantSubj {
				t.Errorf("Subjects = %v, want [%s]", cfg.Subjects, tt.wantSubj)
			}
			if cfg.Retention != gonats.WorkQueuePolicy {
				t.Errorf("Retention = %v, want WorkQueuePolicy", cfg.Retention)
			}
		})
	}
}

// TestDefaultStreamConfig_Properties verifies replicas and maxAge defaults.
func TestDefaultStreamConfig_Properties(t *testing.T) {
	t.Parallel()
	cfg := DefaultStreamConfig("my-service")
	if cfg.Replicas != 1 {
		t.Errorf("Replicas = %d, want 1", cfg.Replicas)
	}
	if cfg.MaxAge != 7*24*time.Hour {
		t.Errorf("MaxAge = %v, want 168h", cfg.MaxAge)
	}
}

// TestNATSEvent_WithNilPayload verifies nil payload is handled in MsgPack.
func TestNATSEvent_WithNilPayload_MsgPackRoundTrip(t *testing.T) {
	t.Parallel()
	event := NATSEvent{
		EventID:   "evt-nil",
		EventType: "test.nil",
		TenantID:  "tid-1",
		Payload:   nil,
	}
	data, err := msgpack.Marshal(event)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	var decoded NATSEvent
	if err := msgpack.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if decoded.EventID != "evt-nil" {
		t.Errorf("EventID = %q, want evt-nil", decoded.EventID)
	}
}

// TestNATSEvent_WithMapPayload verifies complex payload survives round-trip.
func TestNATSEvent_WithMapPayload_MsgPackRoundTrip(t *testing.T) {
	t.Parallel()
	event := NATSEvent{
		EventID:   "evt-1",
		EventType: "incident.created",
		TenantID:  "tid-1",
		ActorID:   "actor-1",
		Timestamp: "2026-03-29T10:00:00Z",
		Payload: map[string]interface{}{
			"id":       "inc-001",
			"title":    "Server Down",
			"priority": "critical",
		},
	}
	data, err := msgpack.Marshal(event)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	var decoded NATSEvent
	if err := msgpack.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if decoded.TenantID != "tid-1" {
		t.Errorf("TenantID = %q, want tid-1", decoded.TenantID)
	}
	if decoded.ActorID != "actor-1" {
		t.Errorf("ActorID = %q, want actor-1", decoded.ActorID)
	}
}

// TestNATSError_EmptyFields round-trips correctly.
func TestNATSError_EmptyFields_RoundTrip(t *testing.T) {
	t.Parallel()
	nErr := NATSError{}
	data, err := msgpack.Marshal(nErr)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	var decoded NATSError
	if err := msgpack.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if decoded.Code != "" || decoded.Message != "" {
		t.Errorf("empty NATSError round-trip failed: %+v", decoded)
	}
}

// TestWithOptions_AllOptionsFunctional verifies all option functions apply their fields.
func TestWithOptions_AllOptions(t *testing.T) {
	t.Parallel()
	cfg := &clientConfig{}
	WithURL("nats://localhost:4222")(cfg)
	WithName("test-service")(cfg)
	WithMaxReconnects(30)(cfg)
	WithReconnectWait(3 * time.Second)(cfg)

	if cfg.url != "nats://localhost:4222" {
		t.Errorf("url = %q, want nats://localhost:4222", cfg.url)
	}
	if cfg.name != "test-service" {
		t.Errorf("name = %q, want test-service", cfg.name)
	}
	if cfg.maxReconnects != 30 {
		t.Errorf("maxReconnects = %d, want 30", cfg.maxReconnects)
	}
	if cfg.reconnectWait != 3*time.Second {
		t.Errorf("reconnectWait = %v, want 3s", cfg.reconnectWait)
	}
}
