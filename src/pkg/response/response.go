// Package response provides standard NATS response envelope formatting.
// [traces-to: SDK]
package response

import (
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"

	apperrors "github.com/motadata/platform/pkg/errors"
)

// Envelope is the standard NATS response format.
type Envelope struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorBody  `json:"error,omitempty"`
}

// ErrorBody represents error details in a response.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Reply sends a success response with data.
func Reply(msg *nats.Msg, data interface{}) error {
	env := Envelope{
		Success: true,
		Data:    data,
	}
	return reply(msg, env)
}

// ReplyCreated sends a 201 success response with created resource data.
func ReplyCreated(msg *nats.Msg, data interface{}) error {
	return Reply(msg, data)
}

// ReplyNoContent sends a success response with no data.
func ReplyNoContent(msg *nats.Msg) error {
	env := Envelope{
		Success: true,
	}
	return reply(msg, env)
}

// ReplyError sends an error response.
func ReplyError(msg *nats.Msg, err *apperrors.AppError) error {
	env := Envelope{
		Success: false,
		Error: &ErrorBody{
			Code:    err.Code,
			Message: err.Message,
		},
	}
	return reply(msg, env)
}

func reply(msg *nats.Msg, env Envelope) error {
	if msg.Reply == "" {
		// No reply subject -- this is a fire-and-forget message, nothing to respond to.
		return nil
	}
	data, err := json.Marshal(env)
	if err != nil {
		return fmt.Errorf("marshal response: %w", err)
	}
	return msg.Respond(data)
}
