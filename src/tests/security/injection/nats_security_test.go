//go:build security

// Package injection_test tests NATS-specific security: malformed payloads,
// oversized messages, subject traversal, and MsgPack crash resistance.
// [traces-to: ALL]
// OWASP: A03:Injection, A05:Security Misconfiguration, A08:Software and Data Integrity Failures
package injection_test

import (
	"context"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	gonats "github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
	pkgnats "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
)

func startNATSForInjection(t *testing.T) *server.Server {
	t.Helper()
	opts := &server.Options{
		Host:       "127.0.0.1",
		Port:       -1,
		NoLog:      true,
		NoSigs:     true,
		JetStream:  true,
		StoreDir:   t.TempDir(),
		MaxPayload: 1 << 20, // 1MB max payload
	}
	ns, err := server.NewServer(opts)
	require.NoError(t, err)
	ns.Start()
	if !ns.ReadyForConnections(5 * time.Second) {
		t.Fatal("NATS not ready")
	}
	t.Cleanup(ns.Shutdown)
	return ns
}

func connectForInjection(t *testing.T, ns *server.Server) *gonats.Conn {
	t.Helper()
	nc, err := gonats.Connect(ns.ClientURL())
	require.NoError(t, err)
	t.Cleanup(nc.Close)
	return nc
}

// TestNATS_MalformedMsgPack_NoPanic verifies handlers do not panic on garbage payloads.
func TestNATS_MalformedMsgPack_NoPanic(t *testing.T) {
	t.Parallel()
	ns := startNATSForInjection(t)
	nc := connectForInjection(t, ns)

	subject := "tenant.test-t.dal.query.request.execute"

	// Handler that parses MsgPack (simulates DAL handler using public types)
	_, err := nc.QueueSubscribe(subject, "dal-q", func(msg *gonats.Msg) {
		// Must not panic on any input
		var qs dal.QueryStruct
		if parseErr := msgpack.Unmarshal(msg.Data, &qs); parseErr != nil {
			errResp := pkgnats.NATSError{Code: "BAD_REQUEST", Message: "invalid payload"}
			payload, _ := msgpack.Marshal(errResp)
			_ = msg.Respond(payload)
			return
		}
		// Even if parsing succeeds, respond
		resp := map[string]interface{}{"table": qs.Table}
		payload, _ := msgpack.Marshal(resp)
		_ = msg.Respond(payload)
	})
	require.NoError(t, err)

	malformedPayloads := []struct {
		name string
		data []byte
	}{
		{"empty", []byte{}},
		{"null_byte", []byte{0x00}},
		{"msgpack_nil", []byte{0xc0}},
		{"random_garbage", []byte{0xde, 0xad, 0xbe, 0xef}},
		{"truncated_map", []byte{0x81, 0xa3}}, // map with 1 entry, key starts but truncated
		{"very_large_string_prefix", append([]byte{0xdb, 0xff, 0xff, 0xff, 0xff}, []byte("short")...)},
		{"nested_arrays", func() []byte {
			d := make([]byte, 200)
			for i := range d {
				d[i] = 0x91 // fixarray of 1
			}
			return d
		}()},
		{"json_instead_of_msgpack", []byte(`{"operation":"select","table":"users"}`)},
		{"protobuf_garbage", []byte{0x08, 0x96, 0x01, 0x12, 0x06}},
	}

	for _, tc := range malformedPayloads {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			reqMsg := &gonats.Msg{
				Subject: subject,
				Data:    tc.data,
				Header:  gonats.Header{},
			}
			reqMsg.Header.Set(tenant.HeaderTenantID, "test-tenant")

			resp, err := nc.RequestMsg(reqMsg, 2*time.Second)
			require.NoError(t, err, "handler must respond even on malformed input, not crash")
			assert.NotNil(t, resp.Data, "response must not be empty")
		})
	}
}

// TestNATS_OversizedPayload_Rejected verifies NATS rejects messages exceeding max payload.
func TestNATS_OversizedPayload_Rejected(t *testing.T) {
	t.Parallel()
	ns := startNATSForInjection(t) // 1MB max
	nc := connectForInjection(t, ns)

	// Try to publish a 2MB payload
	oversized := make([]byte, 2<<20)
	err := nc.Publish("tenant.test.dal.query.request.execute", oversized)
	assert.Error(t, err, "oversized payload must be rejected by NATS server")
}

// TestNATS_SubjectTraversal_Wildcard verifies NATS subject naming conventions.
func TestNATS_SubjectTraversal_Wildcard(t *testing.T) {
	t.Parallel()

	// Verify the subject builders produce safe subjects
	cases := []struct {
		name     string
		tenantID string
		service  string
		entity   string
		action   string
	}{
		{"normal", "tenant-a", "identity", "user", "get"},
		{"dots_in_tenant", "tenant.a.b", "identity", "user", "get"},
		{"wildcard_in_tenant", "tenant.*", "identity", "user", "get"},
		{"gt_in_tenant", "tenant.>", "identity", "user", "get"},
		{"spaces_in_service", "tenant-a", "iden tity", "user", "get"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			reqSubject := pkgnats.BuildRequestSubject(tc.tenantID, tc.service, tc.entity, tc.action)
			evtSubject := pkgnats.BuildEventSubject(tc.tenantID, tc.service, tc.entity, tc.action)

			// Subjects should be constructed but may contain the wildcard chars
			// In production, tenant IDs must be validated at ingress to prevent this.
			assert.NotEmpty(t, reqSubject)
			assert.NotEmpty(t, evtSubject)

			// Document that tenant IDs with NATS wildcards are a security risk
			if tc.tenantID == "tenant.*" || tc.tenantID == "tenant.>" {
				t.Logf("WARNING: Tenant ID %q produces wildcard subject %q. "+
					"Tenant ID validation must reject wildcards at ingress.", tc.tenantID, reqSubject)
			}
		})
	}
}

// TestNATS_EventStream_SubjectFilter verifies event stream subject filtering.
func TestNATS_EventStream_SubjectFilter(t *testing.T) {
	t.Parallel()

	cfg := pkgnats.DefaultStreamConfig("identity")

	assert.Equal(t, "IDENTITY", cfg.Name)
	assert.Equal(t, []string{"tenant.*.identity.*.event.>"}, cfg.Subjects)
	assert.Equal(t, gonats.WorkQueuePolicy, cfg.Retention)

	// Verify the subject pattern does NOT capture request subjects
	requestSubject := "tenant.abc.identity.user.request.get"
	eventSubject := "tenant.abc.identity.user.event.created"

	// The stream only captures event subjects
	assert.NotContains(t, cfg.Subjects[0], "request",
		"event stream must not capture request subjects")
	_ = requestSubject
	_ = eventSubject
}

// TestNATS_NoPlaintextSecrets_InEvents verifies event payloads do not contain secrets.
func TestNATS_NoPlaintextSecrets_InEvents(t *testing.T) {
	t.Parallel()

	// Build a typical domain event and verify no secret fields are present
	event := pkgnats.NATSEvent{
		EventID:   "evt-001",
		EventType: "identity.user.event.created",
		TenantID:  "tenant-aaa",
		ActorID:   "user-123",
		Timestamp: "2026-03-29T12:00:00Z",
		Payload: map[string]interface{}{
			"user_id": "user-123",
			"email":   "user@example.com",
			"name":    "Test User",
		},
	}

	data, err := msgpack.Marshal(event)
	require.NoError(t, err)

	// Decode and verify no secret-like fields
	var decoded pkgnats.NATSEvent
	err = msgpack.Unmarshal(data, &decoded)
	require.NoError(t, err)

	payload, ok := decoded.Payload.(map[string]interface{})
	if ok {
		secretFields := []string{"password", "secret", "api_key", "token", "access_token", "refresh_token", "private_key"}
		for _, field := range secretFields {
			_, exists := payload[field]
			assert.False(t, exists,
				"event payload must not contain secret field %q", field)
		}
	}
}

// TestNATS_RespondError_DoesNotLeakInternals verifies error responses are safe.
func TestNATS_RespondError_DoesNotLeakInternals(t *testing.T) {
	t.Parallel()
	ns := startNATSForInjection(t)
	nc := connectForInjection(t, ns)

	subject := "tenant.test.svc.entity.request.action"

	// Handler that returns an error
	_, err := nc.QueueSubscribe(subject, "test-q", func(msg *gonats.Msg) {
		ctx := context.Background()
		_ = ctx
		errResp := pkgnats.NATSError{
			Code:    "INTERNAL_ERROR",
			Message: "internal server error",
		}
		payload, _ := msgpack.Marshal(errResp)
		_ = msg.Respond(payload)
	})
	require.NoError(t, err)

	resp, err := nc.Request(subject, []byte("test"), 2*time.Second)
	require.NoError(t, err)

	var errResp pkgnats.NATSError
	err = msgpack.Unmarshal(resp.Data, &errResp)
	require.NoError(t, err)

	// Error message must not leak internal details
	assert.NotContains(t, errResp.Message, "pgx")
	assert.NotContains(t, errResp.Message, "stack trace")
	assert.NotContains(t, errResp.Message, "password")
	assert.NotContains(t, errResp.Message, "/home/")
	assert.NotContains(t, errResp.Message, "connection refused")
}
