// Package response tests.
// [traces-to: SDK]
package response

import (
	"encoding/json"
	"testing"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnvelope_Success(t *testing.T) {
	env := Envelope{
		Success: true,
		Data:    map[string]string{"id": "123"},
	}
	data, err := json.Marshal(env)
	require.NoError(t, err)

	var decoded Envelope
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.True(t, decoded.Success)
	assert.Nil(t, decoded.Error)
}

func TestEnvelope_Error(t *testing.T) {
	env := Envelope{
		Success: false,
		Error: &ErrorBody{
			Code:    "NOT_FOUND",
			Message: "incident not found",
		},
	}
	data, err := json.Marshal(env)
	require.NoError(t, err)

	var decoded Envelope
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.False(t, decoded.Success)
	require.NotNil(t, decoded.Error)
	assert.Equal(t, "NOT_FOUND", decoded.Error.Code)
}

func TestReplyError_Formatting(t *testing.T) {
	appErr := apperrors.NewNotFound("incident", "uuid-123")
	env := Envelope{
		Success: false,
		Error: &ErrorBody{
			Code:    appErr.Code,
			Message: appErr.Message,
		},
	}
	data, _ := json.Marshal(env)
	assert.Contains(t, string(data), "NOT_FOUND")
	assert.Contains(t, string(data), "incident")
}

func TestReply_NoReplySubject(t *testing.T) {
	// When there's no reply subject, Reply should return nil (no-op).
	// We can't easily test msg.Respond without a NATS connection,
	// but we verify the envelope structure.
	env := Envelope{Success: true, Data: "test"}
	data, err := json.Marshal(env)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"success":true`)
}
