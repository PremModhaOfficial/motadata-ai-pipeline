// Package errors tests.
// [traces-to: SDK]
package errors

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppError_Error(t *testing.T) {
	err := &AppError{Code: "TEST", Message: "test error"}
	assert.Equal(t, "TEST: test error", err.Error())
}

func TestAppError_ErrorWithCause(t *testing.T) {
	cause := fmt.Errorf("underlying")
	err := &AppError{Code: "TEST", Message: "test error", Cause: cause}
	assert.Contains(t, err.Error(), "underlying")
}

func TestAppError_Unwrap(t *testing.T) {
	cause := fmt.Errorf("underlying")
	err := &AppError{Code: "TEST", Message: "test", Cause: cause}
	assert.Equal(t, cause, err.Unwrap())
}

func TestNewNotFound(t *testing.T) {
	err := NewNotFound("incident", "123")
	assert.Equal(t, "NOT_FOUND", err.Code)
	assert.Contains(t, err.Message, "incident")
	assert.Contains(t, err.Message, "123")
	assert.Equal(t, 404, err.HTTPStatus)
}

func TestNewValidation(t *testing.T) {
	err := NewValidation("email", "must be valid")
	assert.Equal(t, "VALIDATION_ERROR", err.Code)
	assert.Contains(t, err.Message, "email")
	assert.Contains(t, err.Message, "must be valid")
}

func TestWrap(t *testing.T) {
	cause := fmt.Errorf("db connection failed")
	err := Wrap(cause, "DB_ERROR", "database operation failed")
	assert.Equal(t, "DB_ERROR", err.Code)
	assert.Equal(t, cause, err.Unwrap())
}

func TestWrapInternal(t *testing.T) {
	cause := fmt.Errorf("unexpected")
	err := WrapInternal(cause, "something went wrong")
	assert.Equal(t, ErrInternal.Code, err.Code)
	assert.Equal(t, 500, err.HTTPStatus)
}

func TestIs(t *testing.T) {
	err := NewNotFound("user", "456")
	assert.True(t, Is(err, ErrNotFound))
	assert.False(t, Is(err, ErrValidation))
}

func TestAsAppError(t *testing.T) {
	err := NewValidation("name", "required")
	appErr, ok := AsAppError(err)
	require.True(t, ok)
	assert.Equal(t, "VALIDATION_ERROR", appErr.Code)
}

func TestAsAppError_NonAppError(t *testing.T) {
	err := fmt.Errorf("plain error")
	_, ok := AsAppError(err)
	assert.False(t, ok)
}
