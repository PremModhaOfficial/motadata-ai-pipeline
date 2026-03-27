// Package response provides the standard NATS response envelope format
// used by all incident management services.
// [traces-to: sdk]
package response

import (
	"encoding/json"
	"log/slog"

	sdkerrors "github.com/motadata/platform/pkg/sdk/errors"
)

// Envelope is the standard NATS response format (mirrors HTTP envelope).
type Envelope struct {
	Success bool       `json:"success"`
	Data    any        `json:"data,omitempty"`
	Error   *ErrorBody `json:"error,omitempty"`
	Meta    *Meta      `json:"meta,omitempty"`
}

// ErrorBody carries error details in the envelope.
type ErrorBody struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

// Meta carries pagination metadata.
type Meta struct {
	NextCursor string `json:"next_cursor,omitempty"`
	Total      int64  `json:"total,omitempty"`
}

// OK creates a success envelope with data.
func OK(data any) []byte {
	return marshal(Envelope{
		Success: true,
		Data:    data,
	})
}

// OKPaginated creates a success envelope with cursor pagination metadata.
func OKPaginated(data any, nextCursor string, total int64) []byte {
	return marshal(Envelope{
		Success: true,
		Data:    data,
		Meta: &Meta{
			NextCursor: nextCursor,
			Total:      total,
		},
	})
}

// Fail creates an error envelope from an AppError.
func Fail(err *sdkerrors.AppError) []byte {
	if err == nil {
		err = sdkerrors.ErrInternal
	}
	return marshal(Envelope{
		Success: false,
		Error: &ErrorBody{
			Code:    err.Code,
			Message: err.Message,
			Details: err.Details,
		},
	})
}

// FailFromError converts any error to an AppError and creates an error envelope.
func FailFromError(err error) []byte {
	return Fail(sdkerrors.From(err))
}

func marshal(env Envelope) []byte {
	data, err := json.Marshal(env)
	if err != nil {
		slog.Error("failed to marshal response envelope", "error", err)
		// Fallback to a minimal error response.
		return []byte(`{"success":false,"error":{"code":"INTERNAL_ERROR","message":"failed to marshal response"}}`)
	}
	return data
}
