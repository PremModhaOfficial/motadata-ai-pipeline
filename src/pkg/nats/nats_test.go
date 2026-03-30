// [traces-to: ALL]
package nats

import (
	"testing"
	"time"

	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"
)

func TestDefaultStreamConfig(t *testing.T) {
	tests := []struct {
		name       string
		svcName    string
		wantStream string
		wantSubj   string
	}{
		{
			name:       "simple service",
			svcName:    "identity",
			wantStream: "IDENTITY",
			wantSubj:   "tenant.*.identity.*.event.>",
		},
		{
			name:       "hyphenated service",
			svcName:    "incident-core",
			wantStream: "INCIDENT_CORE",
			wantSubj:   "tenant.*.incident-core.*.event.>",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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
			if cfg.MaxAge != 7*24*time.Hour {
				t.Errorf("MaxAge = %v, want 7d", cfg.MaxAge)
			}
		})
	}
}

func TestNATSEvent_MsgPackRoundTrip(t *testing.T) {
	event := NATSEvent{
		EventID:   "evt-1",
		EventType: "incident.status_changed",
		TenantID:  "tid-1",
		ActorID:   "actor-1",
		Timestamp: "2026-03-29T10:00:00Z",
		Payload:   map[string]interface{}{"status": "open"},
	}
	data, err := msgpack.Marshal(event)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	var decoded NATSEvent
	if err := msgpack.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if decoded.EventID != event.EventID {
		t.Errorf("EventID = %q, want %q", decoded.EventID, event.EventID)
	}
	if decoded.EventType != event.EventType {
		t.Errorf("EventType = %q, want %q", decoded.EventType, event.EventType)
	}
	if decoded.TenantID != event.TenantID {
		t.Errorf("TenantID = %q, want %q", decoded.TenantID, event.TenantID)
	}
}

func TestNATSError_MsgPackRoundTrip(t *testing.T) {
	nErr := NATSError{Code: "NOT_FOUND", Message: "user not found"}
	data, err := msgpack.Marshal(nErr)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	var decoded NATSError
	if err := msgpack.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if decoded.Code != nErr.Code || decoded.Message != nErr.Message {
		t.Errorf("round-trip failed: got %+v, want %+v", decoded, nErr)
	}
}

func TestBuildEventSubject(t *testing.T) {
	got := BuildEventSubject("tid-1", "incident", "status", "changed")
	want := "tenant.tid-1.incident.status.event.changed"
	if got != want {
		t.Errorf("BuildEventSubject() = %q, want %q", got, want)
	}
}

func TestBuildRequestSubject(t *testing.T) {
	got := BuildRequestSubject("tid-1", "identity", "user", "create")
	want := "tenant.tid-1.identity.user.request.create"
	if got != want {
		t.Errorf("BuildRequestSubject() = %q, want %q", got, want)
	}
}

func TestWithOptions(t *testing.T) {
	// Just verify option functions don't panic
	cfg := &clientConfig{}
	WithURL("nats://test:4222")(cfg)
	WithName("test")(cfg)
	WithMaxReconnects(10)(cfg)
	WithReconnectWait(5 * time.Second)(cfg)

	if cfg.url != "nats://test:4222" {
		t.Errorf("url = %q, want %q", cfg.url, "nats://test:4222")
	}
	if cfg.name != "test" {
		t.Errorf("name = %q, want %q", cfg.name, "test")
	}
	if cfg.maxReconnects != 10 {
		t.Errorf("maxReconnects = %d, want 10", cfg.maxReconnects)
	}
}
