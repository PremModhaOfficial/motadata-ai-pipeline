// Package observability tests.
// [traces-to: SDK]
package observability

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTracerFromContext(t *testing.T) {
	tracer := TracerFromContext(context.Background(), "test-service")
	assert.NotNil(t, tracer)
}
