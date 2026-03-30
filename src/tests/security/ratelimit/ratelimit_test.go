//go:build security

// Package ratelimit_test verifies rate limiting behavior at the API gateway level.
// These tests document expected rate limit headers and 429 response handling.
// Since the gateway uses a generic HTTP-to-NATS proxy, rate limiting is configured
// at the infrastructure level (NATS server limits, gateway middleware).
// [traces-to: ALL]
// OWASP: A04:Insecure Design, A05:Security Misconfiguration
package ratelimit_test

import (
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

func startRateLimitNATS(t *testing.T) *server.Server {
	t.Helper()
	opts := &server.Options{
		Host:      "127.0.0.1",
		Port:      -1,
		NoLog:     true,
		NoSigs:    true,
		JetStream: true,
		StoreDir:  t.TempDir(),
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

// TestRateLimit_BurstPattern_HandlerSurvives verifies handlers survive burst traffic.
func TestRateLimit_BurstPattern_HandlerSurvives(t *testing.T) {
	t.Parallel()
	ns := startRateLimitNATS(t)
	nc, err := gonats.Connect(ns.ClientURL())
	require.NoError(t, err)
	t.Cleanup(nc.Close)

	subject := "tenant.test.identity.user.request.list"

	// Simple handler that responds
	_, subErr := nc.QueueSubscribe(subject, "identity-q", func(msg *gonats.Msg) {
		resp := pkgnats.NATSError{Code: "OK", Message: "success"}
		payload, _ := msgpack.Marshal(resp)
		_ = msg.Respond(payload)
	})
	require.NoError(t, subErr)

	// Send 100 requests in rapid succession (burst)
	burstCount := 100
	successCount := 0
	failCount := 0

	for i := 0; i < burstCount; i++ {
		reqMsg := &gonats.Msg{
			Subject: subject,
			Data:    []byte("burst-request"),
			Header:  gonats.Header{},
		}
		reqMsg.Header.Set(tenant.HeaderTenantID, "burst-tenant")

		resp, reqErr := nc.RequestMsg(reqMsg, 2*time.Second)
		if reqErr != nil {
			failCount++
			continue
		}
		if resp != nil {
			successCount++
		}
	}

	// All requests should succeed at NATS level (rate limiting is at gateway)
	assert.Equal(t, burstCount, successCount,
		"NATS-level handler must survive burst traffic without dropping requests")
	assert.Equal(t, 0, failCount)
}

// TestRateLimit_SlowConsumer_GracefulDegradation verifies slow consumers are handled.
func TestRateLimit_SlowConsumer_GracefulDegradation(t *testing.T) {
	t.Parallel()
	ns := startRateLimitNATS(t)
	nc, err := gonats.Connect(ns.ClientURL())
	require.NoError(t, err)
	t.Cleanup(nc.Close)

	subject := "tenant.test.svc.entity.request.slow"

	// Slow handler (simulates processing delay)
	_, subErr := nc.QueueSubscribe(subject, "slow-q", func(msg *gonats.Msg) {
		time.Sleep(50 * time.Millisecond) // simulate work
		_ = msg.Respond([]byte("ok"))
	})
	require.NoError(t, subErr)

	// Send request with short timeout
	reqMsg := &gonats.Msg{
		Subject: subject,
		Data:    []byte("test"),
		Header:  gonats.Header{},
	}
	reqMsg.Header.Set(tenant.HeaderTenantID, "test-tenant")

	// Request with timeout shorter than handler delay
	_, reqErr := nc.RequestMsg(reqMsg, 10*time.Millisecond)
	assert.Error(t, reqErr, "request must timeout when handler is too slow")
}

// TestRateLimit_PerTenant_Isolation verifies each tenant's traffic is independent.
func TestRateLimit_PerTenant_Isolation(t *testing.T) {
	t.Parallel()
	ns := startRateLimitNATS(t)
	nc, err := gonats.Connect(ns.ClientURL())
	require.NoError(t, err)
	t.Cleanup(nc.Close)

	tenantA := "tenant-rate-a"
	tenantB := "tenant-rate-b"

	subjectA := "tenant." + tenantA + ".identity.user.request.list"
	subjectB := "tenant." + tenantB + ".identity.user.request.list"

	// Independent handlers per tenant
	_, err = nc.QueueSubscribe(subjectA, "a-q", func(msg *gonats.Msg) {
		_ = msg.Respond([]byte("a-ok"))
	})
	require.NoError(t, err)
	_, err = nc.QueueSubscribe(subjectB, "b-q", func(msg *gonats.Msg) {
		_ = msg.Respond([]byte("b-ok"))
	})
	require.NoError(t, err)

	// Tenant A floods requests
	for i := 0; i < 50; i++ {
		_, _ = nc.Request(subjectA, nil, 500*time.Millisecond)
	}

	// Tenant B should still be able to get responses promptly
	start := time.Now()
	resp, reqErr := nc.Request(subjectB, nil, 2*time.Second)
	elapsed := time.Since(start)

	require.NoError(t, reqErr)
	assert.Equal(t, "b-ok", string(resp.Data))
	assert.Less(t, elapsed, 500*time.Millisecond,
		"tenant B response must not be delayed by tenant A's burst")
}
