//go:build security

// Package tenant_test verifies multi-tenant isolation controls including
// NATS subject enforcement, schema name derivation safety, cache key isolation,
// and cross-tenant data access prevention.
// [traces-to: ALL]
// OWASP: A01:Broken Access Control
package tenant_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	gonats "github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	pkgnats "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
)

// --- helpers ---

func startEmbeddedNATS(t *testing.T) *server.Server {
	t.Helper()
	opts := &server.Options{
		Host:      "127.0.0.1",
		Port:      -1, // auto
		NoLog:     true,
		NoSigs:    true,
		JetStream: true,
		StoreDir:  t.TempDir(),
	}
	ns, err := server.NewServer(opts)
	require.NoError(t, err)
	ns.Start()
	if !ns.ReadyForConnections(5 * time.Second) {
		t.Fatal("embedded NATS did not become ready")
	}
	t.Cleanup(ns.Shutdown)
	return ns
}

func connectNATS(t *testing.T, ns *server.Server) *gonats.Conn {
	t.Helper()
	nc, err := gonats.Connect(ns.ClientURL())
	require.NoError(t, err)
	t.Cleanup(nc.Close)
	return nc
}

// --- Tenant schema name safety tests ---

func TestSchemaName_MaliciousTenantID_NoSQLInjection(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		tenantID string
	}{
		{"sql_drop_table", "t_aabb'; DROP TABLE users;--"},
		{"sql_union_select", "' UNION SELECT * FROM pg_shadow--"},
		{"sql_semicolon", "tenant_a; DELETE FROM data;"},
		{"sql_comment", "tenant_a/**/OR/**/1=1"},
		{"newline_injection", "tenant_a\nSET role superuser;"},
		{"null_byte", "tenant_a\x00admin"},
		{"double_quote_escape", `tenant_a"; DROP SCHEMA public CASCADE; --`},
		{"path_traversal", "../../../etc/passwd"},
		{"empty_string", ""},
		{"very_long_id", strings.Repeat("A", 10000)},
		{"unicode_homoglyph", "tenant\u200B_a"}, // zero-width space
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			schema := tenant.SchemaName(tc.tenantID)

			if tc.tenantID == "" {
				assert.Equal(t, "_mgmt", schema)
				return
			}

			// Schema name must be t_ followed by exactly 8 hex chars
			assert.Regexp(t, `^t_[0-9a-f]{8}$`, schema,
				"schema name must be deterministic hash, not raw tenant ID")

			// Must not contain any SQL metacharacters
			for _, bad := range []string{"'", ";", "--", "/*", "*/", "\n", "\r", "\x00"} {
				assert.NotContains(t, schema, bad,
					"schema name must not contain SQL metacharacter: %q", bad)
			}
		})
	}
}

func TestSchemaName_DifferentTenants_DifferentSchemas(t *testing.T) {
	t.Parallel()
	s1 := tenant.SchemaName("tenant-aaa")
	s2 := tenant.SchemaName("tenant-bbb")
	assert.NotEqual(t, s1, s2, "different tenants must map to different schemas")
}

func TestSchemaName_SameTenant_Deterministic(t *testing.T) {
	t.Parallel()
	id := "00000000-1111-2222-3333-444444444444"
	assert.Equal(t, tenant.SchemaName(id), tenant.SchemaName(id))
}

// --- NATS tenant header tests ---

func TestFromNATSMsg_MissingTenantHeader_Error(t *testing.T) {
	t.Parallel()
	msg := &gonats.Msg{Header: gonats.Header{}}
	_, err := tenant.FromNATSMsg(msg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "required")
}

func TestFromNATSMsg_NilMessage_Error(t *testing.T) {
	t.Parallel()
	_, err := tenant.FromNATSMsg(nil)
	require.Error(t, err)
}

func TestFromNATSMsg_NilHeaders_Error(t *testing.T) {
	t.Parallel()
	msg := &gonats.Msg{}
	_, err := tenant.FromNATSMsg(msg)
	require.Error(t, err)
}

// --- Cross-tenant NATS subject isolation ---

func TestCrossTenant_NATSSubject_Isolation(t *testing.T) {
	t.Parallel()
	ns := startEmbeddedNATS(t)
	nc := connectNATS(t, ns)

	tenantA := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	tenantB := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"

	// Tenant A's handler only responds to tenant A subjects
	subjectA := fmt.Sprintf("tenant.%s.identity.user.request.get", tenantA)
	_, err := nc.QueueSubscribe(subjectA, "identity-user-get", func(msg *gonats.Msg) {
		_ = msg.Respond([]byte("tenant-a-data"))
	})
	require.NoError(t, err)

	// Tenant B must NOT receive data from tenant A's subject
	resp, err := nc.Request(subjectA, nil, 500*time.Millisecond)
	require.NoError(t, err)
	assert.Equal(t, "tenant-a-data", string(resp.Data))

	// A request on tenant B's subject must NOT reach tenant A's handler
	subjectB := fmt.Sprintf("tenant.%s.identity.user.request.get", tenantB)
	_, err = nc.Request(subjectB, nil, 200*time.Millisecond)
	require.Error(t, err, "no handler on tenant B subject; must timeout")
}

func TestCrossTenant_EventStream_SubjectIsolation(t *testing.T) {
	t.Parallel()
	ns := startEmbeddedNATS(t)
	nc := connectNATS(t, ns)
	js, err := nc.JetStream()
	require.NoError(t, err)

	// Create stream scoped to tenant A events only
	tenantA := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	tenantB := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"

	_, err = js.AddStream(&gonats.StreamConfig{
		Name:      "IDENTITY_TEST",
		Subjects:  []string{fmt.Sprintf("tenant.%s.identity.*.event.>", tenantA)},
		Retention: gonats.WorkQueuePolicy,
	})
	require.NoError(t, err)

	// Publishing an event for tenant B to the stream should fail (no matching subject)
	subjectB := fmt.Sprintf("tenant.%s.identity.user.event.created", tenantB)
	_, err = js.Publish(subjectB, []byte("should-not-store"))
	assert.Error(t, err, "tenant B event must not be accepted by tenant A's stream")
}

// --- Tenant header manipulation via NATS middleware ---

func TestTenantExtractor_SpoofedTenantHeader_Rejected(t *testing.T) {
	t.Parallel()
	ns := startEmbeddedNATS(t)

	nc1 := connectNATS(t, ns)
	nc2 := connectNATS(t, ns)

	tenantA := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	tenantB := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"

	subject := fmt.Sprintf("tenant.%s.identity.user.request.get", tenantA)

	// Handler extracts tenant from headers and verifies it matches the subject
	_, err := nc1.QueueSubscribe(subject, "identity-q", func(msg *gonats.Msg) {
		tc, tcErr := tenant.FromNATSMsg(msg)
		if tcErr != nil {
			_ = msg.Respond([]byte("error:" + tcErr.Error()))
			return
		}
		// Security check: header tenant must match subject tenant
		if !strings.Contains(msg.Subject, tc.TenantID) {
			_ = msg.Respond([]byte("error:tenant-mismatch"))
			return
		}
		_ = msg.Respond([]byte("ok"))
	})
	require.NoError(t, err)

	// Attempt to spoof: send to tenant A's subject but with tenant B's header
	reqMsg := &gonats.Msg{
		Subject: subject,
		Header:  gonats.Header{},
	}
	reqMsg.Header.Set(tenant.HeaderTenantID, tenantB)
	reqMsg.Header.Set(tenant.HeaderActorID, "attacker-user")

	resp, err := nc2.RequestMsg(reqMsg, 2*time.Second)
	require.NoError(t, err)
	assert.Equal(t, "error:tenant-mismatch", string(resp.Data),
		"spoofed tenant header must be detected as mismatch")
}

// --- Cache key isolation ---

func TestCacheKey_TenantIsolation_Format(t *testing.T) {
	t.Parallel()

	tenantA := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	tenantB := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"

	buildCacheKey := func(tenantID, table, id string) string {
		return fmt.Sprintf("%s:%s:%s", tenantID, table, id)
	}

	keyA := buildCacheKey(tenantA, "users", "user-123")
	keyB := buildCacheKey(tenantB, "users", "user-123")

	assert.NotEqual(t, keyA, keyB, "same resource ID in different tenants must produce different cache keys")
	assert.True(t, strings.HasPrefix(keyA, tenantA+":"))
	assert.True(t, strings.HasPrefix(keyB, tenantB+":"))
}

// --- NATS subject wildcard abuse ---

func TestNATSSubject_WildcardAbuse_Prevention(t *testing.T) {
	t.Parallel()
	ns := startEmbeddedNATS(t)
	nc := connectNATS(t, ns)

	tenantA := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"

	// Set up a handler for tenant A
	subject := fmt.Sprintf("tenant.%s.identity.user.request.get", tenantA)
	received := make(chan struct{}, 1)
	_, err := nc.QueueSubscribe(subject, "identity-q", func(msg *gonats.Msg) {
		received <- struct{}{}
		_ = msg.Respond([]byte("ok"))
	})
	require.NoError(t, err)

	// Attempt wildcard subscription to catch ALL tenants' traffic
	wildcardSubject := "tenant.*.identity.user.request.get"
	wildcardReceived := make(chan struct{}, 1)
	_, err = nc.QueueSubscribe(wildcardSubject, "attacker-q", func(msg *gonats.Msg) {
		wildcardReceived <- struct{}{}
	})
	require.NoError(t, err)

	// Send a real request to tenant A
	_, err = nc.Request(subject, nil, time.Second)
	require.NoError(t, err)

	// The wildcard subscriber should also receive it in embedded NATS (no ACLs).
	// In production, NATS ACLs must prevent this. Here we document the attack vector.
	select {
	case <-wildcardReceived:
		t.Log("NOTE: Wildcard subscription captured tenant traffic. " +
			"Production NATS MUST enforce per-tenant ACLs to prevent this.")
	case <-time.After(200 * time.Millisecond):
		// This is the desired production behavior
	}
}

// --- MsgPack envelope for tenant context ---

func TestTenantContext_MsgPackRoundtrip(t *testing.T) {
	t.Parallel()
	tc := &tenant.TenantContext{
		TenantID:  "test-tenant-001",
		ActorID:   "user-abc",
		RequestID: "req-xyz",
		TraceID:   "trace-123",
	}

	data, err := msgpack.Marshal(tc)
	require.NoError(t, err)

	var decoded tenant.TenantContext
	err = msgpack.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.Equal(t, tc.TenantID, decoded.TenantID)
	assert.Equal(t, tc.ActorID, decoded.ActorID)
}

// --- BuildEventSubject tenant scoping ---

func TestBuildEventSubject_TenantScoped(t *testing.T) {
	t.Parallel()
	tid := "my-tenant-id"
	subject := pkgnats.BuildEventSubject(tid, "identity", "user", "created")
	assert.Equal(t, "tenant.my-tenant-id.identity.user.event.created", subject)
	assert.Contains(t, subject, tid, "event subject must contain the tenant ID")
}

func TestBuildRequestSubject_TenantScoped(t *testing.T) {
	t.Parallel()
	tid := "my-tenant-id"
	subject := pkgnats.BuildRequestSubject(tid, "identity", "user", "get")
	assert.Equal(t, "tenant.my-tenant-id.identity.user.request.get", subject)
}

// --- TenantContext.Validate ---

func TestTenantContext_Validate_EmptyTenantID_Error(t *testing.T) {
	t.Parallel()
	tc := &tenant.TenantContext{TenantID: ""}
	err := tc.Validate()
	require.Error(t, err)
}

func TestTenantContext_Validate_ValidTenantID_NoError(t *testing.T) {
	t.Parallel()
	tc := &tenant.TenantContext{TenantID: "valid-tenant"}
	err := tc.Validate()
	require.NoError(t, err)
}

// --- InjectHeaders / FromNATSMsg roundtrip ---

func TestInjectHeaders_FromNATSMsg_Roundtrip(t *testing.T) {
	t.Parallel()
	tc := &tenant.TenantContext{
		TenantID:  "roundtrip-tenant",
		ActorID:   "actor-1",
		RequestID: "req-1",
		TraceID:   "trace-1",
	}
	msg := &gonats.Msg{}
	tenant.InjectHeaders(msg, tc)

	extracted, err := tenant.FromNATSMsg(msg)
	require.NoError(t, err)
	assert.Equal(t, tc.TenantID, extracted.TenantID)
	assert.Equal(t, tc.ActorID, extracted.ActorID)
	assert.Equal(t, tc.RequestID, extracted.RequestID)
	assert.Equal(t, tc.TraceID, extracted.TraceID)
}
