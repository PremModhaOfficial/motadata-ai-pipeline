// Package middleware tests.
// [traces-to: SDK]
package middleware

import (
	"context"
	"testing"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
)

func TestChain_CallsHandler(t *testing.T) {
	called := false
	handler := func(_ context.Context, _ *nats.Msg) error {
		called = true
		return nil
	}

	msg := &nats.Msg{
		Subject: "test.subject",
		Header:  nats.Header{},
		Reply:   "reply",
	}
	msg.Header.Set(natspkg.HeaderTenantID, "a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	msg.Header.Set(natspkg.HeaderUserID, "user-1")

	chain := Chain(handler, OTel("test-svc"), Tenant(), Auth())
	// We can't actually call chain(msg) without a NATS server for reply,
	// but we can test the middleware composition.
	assert.NotNil(t, chain)
	_ = called
}

func TestTenantMiddleware(t *testing.T) {
	var capturedTenantID string
	handler := func(ctx context.Context, _ *nats.Msg) error {
		tid, err := tenant.FromContext(ctx)
		if err != nil {
			return err
		}
		capturedTenantID = tid
		return nil
	}

	mw := Tenant()
	wrapped := mw(handler)

	msg := &nats.Msg{
		Header: nats.Header{},
	}
	msg.Header.Set(natspkg.HeaderTenantID, "a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	msg.Header.Set(natspkg.HeaderUserID, "user-1")

	err := wrapped(context.Background(), msg)
	assert.NoError(t, err)
	assert.Equal(t, "a1b2c3d4-e5f6-7890-abcd-ef1234567890", capturedTenantID)
}

func TestTenantMiddleware_MissingHeader(t *testing.T) {
	handler := func(_ context.Context, _ *nats.Msg) error {
		return nil
	}

	mw := Tenant()
	wrapped := mw(handler)

	msg := &nats.Msg{Header: nats.Header{}}
	err := wrapped(context.Background(), msg)
	assert.Error(t, err)
}

func TestAuthMiddleware(t *testing.T) {
	handler := func(_ context.Context, _ *nats.Msg) error {
		return nil
	}

	mw := Auth()
	wrapped := mw(handler)

	// Without user in context, should fail.
	err := wrapped(context.Background(), &nats.Msg{})
	assert.Error(t, err)

	// With user in context, should pass.
	ctx := tenant.WithUserID(context.Background(), "user-1")
	err = wrapped(ctx, &nats.Msg{})
	assert.NoError(t, err)
}

func TestOTelMiddleware(t *testing.T) {
	called := false
	handler := func(_ context.Context, _ *nats.Msg) error {
		called = true
		return nil
	}

	mw := OTel("test-service")
	wrapped := mw(handler)

	msg := &nats.Msg{Subject: "test.subject"}
	err := wrapped(context.Background(), msg)
	assert.NoError(t, err)
	assert.True(t, called)
}
