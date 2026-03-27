// Package middleware provides composable NATS handler middleware
// for tenant extraction, authorization, and observability.
// [traces-to: sdk]
package middleware

import (
	"github.com/nats-io/nats.go"
)

// Middleware wraps a NATS message handler with additional behavior.
type Middleware func(nats.MsgHandler) nats.MsgHandler

// Chain composes multiple NATS handler middlewares.
// Middlewares are applied in order: the first middleware in the list
// wraps the outermost layer.
// Standard chain: OTel -> TenantExtract -> Auth -> Handler.
func Chain(handler nats.MsgHandler, middlewares ...Middleware) nats.MsgHandler {
	// Apply in reverse order so that the first middleware in the list
	// is the outermost wrapper.
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}
