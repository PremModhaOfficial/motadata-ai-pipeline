// Package nats tests.
// [traces-to: SDK]
package nats

import (
	"testing"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSubject(t *testing.T) {
	got := Subject("t123", "incident-core", "incident", "request", "create")
	assert.Equal(t, "tenant.t123.incident-core.incident.request.create", got)
}

func TestExtractContext_Valid(t *testing.T) {
	msg := &nats.Msg{
		Header: nats.Header{},
	}
	msg.Header.Set(HeaderTenantID, "tenant-123")
	msg.Header.Set(HeaderUserID, "user-456")
	msg.Header.Set(HeaderRequestID, "req-789")
	msg.Header.Set(HeaderRoles, "admin,user")

	rc, err := ExtractContext(msg)
	require.NoError(t, err)
	assert.Equal(t, "tenant-123", rc.TenantID)
	assert.Equal(t, "user-456", rc.UserID)
	assert.Equal(t, "req-789", rc.RequestID)
	assert.Equal(t, []string{"admin", "user"}, rc.Roles)
}

func TestExtractContext_MissingTenantID(t *testing.T) {
	msg := &nats.Msg{
		Header: nats.Header{},
	}
	_, err := ExtractContext(msg)
	assert.Error(t, err)
}

func TestExtractContext_NilMsg(t *testing.T) {
	_, err := ExtractContext(nil)
	assert.Error(t, err)
}

func TestExtractContext_NoHeaders(t *testing.T) {
	msg := &nats.Msg{}
	_, err := ExtractContext(msg)
	assert.Error(t, err)
}

func TestSetHeaders(t *testing.T) {
	msg := &nats.Msg{}
	rc := &RequestContext{
		TenantID:  "t-1",
		UserID:    "u-2",
		RequestID: "r-3",
		Roles:     []string{"admin"},
	}
	SetHeaders(msg, rc)
	assert.Equal(t, "t-1", msg.Header.Get(HeaderTenantID))
	assert.Equal(t, "u-2", msg.Header.Get(HeaderUserID))
	assert.Equal(t, "r-3", msg.Header.Get(HeaderRequestID))
	assert.Equal(t, "admin", msg.Header.Get(HeaderRoles))
}

func TestEnsureStream_NilConfig(t *testing.T) {
	err := EnsureStream(nil, nil)
	assert.Error(t, err)
}
