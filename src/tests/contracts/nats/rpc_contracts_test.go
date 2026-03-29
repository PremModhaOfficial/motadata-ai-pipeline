//go:build contract

// Package nats_contracts — NATS RPC request-reply contract tests.
// Verifies MsgPack request/response round-trips for core NATS RPC patterns.
// RPC uses core NATS nc.Request() / nc.QueueSubscribe() — NOT JetStream.
// [traces-to: ALL]
package nats_contracts_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	gonats "github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/tests/contracts/helpers"
)

// ─────────────────────────────────────────────────────────────────────────────
// Standard NATS request/response envelope contract
// ─────────────────────────────────────────────────────────────────────────────

func TestNATSResponse_SuccessEnvelope_MsgPackRoundTrip(t *testing.T) {
	t.Parallel()

	type UserData struct {
		ID    string `msgpack:"id"`
		Email string `msgpack:"email"`
		Name  string `msgpack:"name"`
	}

	original := &helpers.NATSResponse{
		RequestID: uuid.New().String(),
		Success:   true,
		Data: &UserData{
			ID:    uuid.New().String(),
			Email: "alice@example.com",
			Name:  "Alice",
		},
	}

	data := helpers.MarshalMsgPack(t, original)

	var decoded helpers.NATSResponse
	helpers.UnmarshalMsgPack(t, data, &decoded)

	assert.Equal(t, original.RequestID, decoded.RequestID)
	assert.True(t, decoded.Success)
	assert.Nil(t, decoded.Error)
}

func TestNATSResponse_ErrorEnvelope_MsgPackRoundTrip(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		code    string
		message string
	}{
		{name: "not_found", code: "NOT_FOUND", message: "incident not found"},
		{name: "validation_error", code: "VALIDATION_ERROR", message: "title is required"},
		{name: "forbidden", code: "FORBIDDEN", message: "insufficient permissions"},
		{name: "conflict", code: "CONFLICT", message: "incident already closed"},
		{name: "internal_error", code: "INTERNAL_ERROR", message: "unexpected failure"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			errResp := &helpers.NATSResponse{
				RequestID: uuid.New().String(),
				Success:   false,
				Error:     &helpers.NATSError{Code: tc.code, Message: tc.message},
			}

			data := helpers.MarshalMsgPack(t, errResp)

			var decoded helpers.NATSResponse
			helpers.UnmarshalMsgPack(t, data, &decoded)

			assert.False(t, decoded.Success)
			require.NotNil(t, decoded.Error)
			assert.Equal(t, tc.code, decoded.Error.Code)
			assert.Equal(t, tc.message, decoded.Error.Message)
		})
	}
}

func TestNATSResponse_PaginatedEnvelope_MetaFieldPresent(t *testing.T) {
	t.Parallel()

	listResp := &helpers.NATSResponse{
		RequestID: uuid.New().String(),
		Success:   true,
		Data:      []map[string]interface{}{{"id": uuid.New().String()}},
		Meta: &helpers.PageMeta{
			Page:     1,
			PageSize: 20,
			Total:    42,
		},
	}

	data := helpers.MarshalMsgPack(t, listResp)

	var decoded helpers.NATSResponse
	helpers.UnmarshalMsgPack(t, data, &decoded)

	assert.True(t, decoded.Success)
	require.NotNil(t, decoded.Meta)
	assert.Equal(t, 1, decoded.Meta.Page)
	assert.Equal(t, 20, decoded.Meta.PageSize)
	assert.Equal(t, 42, decoded.Meta.Total)
}

// ─────────────────────────────────────────────────────────────────────────────
// Gateway → Identity Service RPC contract
// ─────────────────────────────────────────────────────────────────────────────

func TestGatewayIdentity_CreateUser_RequestReplyContract(t *testing.T) {
	t.Parallel()

	url := helpers.StartEmbeddedNATS(t)
	nc := helpers.ConnectNATS(t, url)
	tc := helpers.NewTenantContextFixed("abc12345", uuid.New().String())

	subject := helpers.BuildSubject(tc.TenantID, "identity", "user", "create")

	type CreateUserRequest struct {
		RequestID string `msgpack:"request_id"`
		TenantID  string `msgpack:"tenant_id"`
		ActorID   string `msgpack:"actor_id"`
		Email     string `msgpack:"email"`
		Name      string `msgpack:"name"`
		RoleID    string `msgpack:"role_id"`
	}

	type UserData struct {
		ID     string `msgpack:"id"`
		Email  string `msgpack:"email"`
		Name   string `msgpack:"name"`
		Status string `msgpack:"status"`
	}

	helpers.RegisterRPCHandler(t, nc, subject, "identity-user-create", func(msg *gonats.Msg) {
		var req CreateUserRequest
		if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
			helpers.RespondMsgPack(t, msg, &helpers.NATSResponse{
				RequestID: req.RequestID,
				Success:   false,
				Error:     &helpers.NATSError{Code: "VALIDATION_ERROR", Message: err.Error()},
			})
			return
		}

		helpers.RespondMsgPack(t, msg, &helpers.NATSResponse{
			RequestID: req.RequestID,
			Success:   true,
			Data: &UserData{
				ID:     uuid.New().String(),
				Email:  req.Email,
				Name:   req.Name,
				Status: "active",
			},
		})
	})

	reqPayload := helpers.MarshalMsgPack(t, &CreateUserRequest{
		RequestID: tc.RequestID,
		TenantID:  tc.TenantID,
		ActorID:   tc.ActorID,
		Email:     "bob@acme.com",
		Name:      "Bob Smith",
		RoleID:    uuid.New().String(),
	})

	reply := helpers.RequestReply(t, nc, subject, reqPayload, 5*time.Second)

	var resp helpers.NATSResponse
	helpers.UnmarshalMsgPack(t, reply.Data, &resp)

	assert.True(t, resp.Success)
	assert.Nil(t, resp.Error)
	assert.NotNil(t, resp.Data)
}

func TestGatewayIdentity_GetUser_NotFound_ErrorContract(t *testing.T) {
	t.Parallel()

	url := helpers.StartEmbeddedNATS(t)
	nc := helpers.ConnectNATS(t, url)
	tc := helpers.NewTenantContextFixed("abc12345", uuid.New().String())

	subject := helpers.BuildSubject(tc.TenantID, "identity", "user", "get")

	helpers.RegisterRPCHandler(t, nc, subject, "identity-user-get", func(msg *gonats.Msg) {
		helpers.RespondMsgPack(t, msg, &helpers.NATSResponse{
			RequestID: tc.RequestID,
			Success:   false,
			Error:     &helpers.NATSError{Code: "NOT_FOUND", Message: "user not found"},
		})
	})

	reqPayload := helpers.MarshalMsgPack(t, map[string]interface{}{
		"request_id": tc.RequestID,
		"tenant_id":  tc.TenantID,
		"id":         uuid.New().String(),
	})

	reply := helpers.RequestReply(t, nc, subject, reqPayload, 5*time.Second)

	var resp helpers.NATSResponse
	helpers.UnmarshalMsgPack(t, reply.Data, &resp)

	assert.False(t, resp.Success)
	require.NotNil(t, resp.Error)
	assert.Equal(t, "NOT_FOUND", resp.Error.Code)
}

// ─────────────────────────────────────────────────────────────────────────────
// Multi-tenant header propagation contract
// ─────────────────────────────────────────────────────────────────────────────

func TestRPC_Headers_TenantIDPropagated(t *testing.T) {
	t.Parallel()

	url := helpers.StartEmbeddedNATS(t)
	nc := helpers.ConnectNATS(t, url)
	tc := helpers.NewTenantContextFixed("tid-header-test", uuid.New().String())

	subject := helpers.BuildSubject(tc.TenantID, "incident", "incident", "get")

	receivedTenantID := ""
	receivedActorID := ""

	helpers.RegisterRPCHandler(t, nc, subject, "incident-incident-get-hdr", func(msg *gonats.Msg) {
		receivedTenantID = msg.Header.Get("X-Tenant-ID")
		receivedActorID = msg.Header.Get("X-Actor-ID")

		helpers.RespondMsgPack(t, msg, &helpers.NATSResponse{
			RequestID: tc.RequestID,
			Success:   true,
			Data:      map[string]interface{}{"id": uuid.New().String()},
		})
	})

	msg := &gonats.Msg{
		Subject: subject,
		Data:    helpers.MarshalMsgPack(t, map[string]interface{}{"request_id": tc.RequestID}),
		Header:  gonats.Header{},
	}
	helpers.InjectHeaders(msg, tc)

	reply, err := nc.RequestMsg(msg, 5*time.Second)
	require.NoError(t, err)
	require.NotNil(t, reply)

	assert.Equal(t, tc.TenantID, receivedTenantID, "X-Tenant-ID header must be propagated")
	assert.Equal(t, tc.ActorID, receivedActorID, "X-Actor-ID header must be propagated")
}

// ─────────────────────────────────────────────────────────────────────────────
// RPC timeout contract
// ─────────────────────────────────────────────────────────────────────────────

func TestRPC_Timeout_ReturnsErrorWhenNoResponse(t *testing.T) {
	t.Parallel()

	url := helpers.StartEmbeddedNATS(t)
	nc := helpers.ConnectNATS(t, url)
	tc := helpers.NewTenantContext()

	subject := helpers.BuildSubject(tc.TenantID, "identity", "user", "get_timeout_test")

	_, err := nc.Request(subject, []byte{}, 100*time.Millisecond)
	assert.Error(t, err, "RPC with no handler must timeout")
	assert.Contains(t, err.Error(), "nats: no responders available for request")
}
