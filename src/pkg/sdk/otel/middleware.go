// [traces-to: sdk]
package otel

import (
	"context"

	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

// NATSHandlerMiddleware wraps a NATS handler with OTel span extraction/creation.
// It extracts traceparent from NATS headers and creates a child span with the handler name.
func NATSHandlerMiddleware(tracer trace.Tracer, handlerName string, next nats.MsgHandler) nats.MsgHandler {
	return func(msg *nats.Msg) {
		// Extract trace context from NATS headers.
		carrier := &natsHeaderCarrier{header: msg.Header}
		propagator := otel.GetTextMapPropagator()
		ctx := propagator.Extract(context.Background(), carrier)

		// Start a new span as a child of the extracted context.
		ctx, span := tracer.Start(ctx, handlerName,
			trace.WithSpanKind(trace.SpanKindServer),
		)
		defer span.End()

		// Store context in message for downstream use. Since nats.Msg doesn't
		// carry context natively, we rely on the handler reading headers.
		// Inject the span context back into headers for propagation.
		propagator.Inject(ctx, carrier)

		next(msg)
	}
}

// natsHeaderCarrier adapts nats.Header to propagation.TextMapCarrier.
type natsHeaderCarrier struct {
	header nats.Header
}

// Get returns the value for a key from NATS headers.
func (c *natsHeaderCarrier) Get(key string) string {
	if c.header == nil {
		return ""
	}
	return c.header.Get(key)
}

// Set sets a key-value pair in NATS headers.
func (c *natsHeaderCarrier) Set(key, value string) {
	if c.header == nil {
		c.header = make(nats.Header)
	}
	c.header.Set(key, value)
}

// Keys returns all keys from NATS headers.
func (c *natsHeaderCarrier) Keys() []string {
	if c.header == nil {
		return nil
	}
	keys := make([]string, 0, len(c.header))
	for k := range c.header {
		keys = append(keys, k)
	}
	return keys
}
