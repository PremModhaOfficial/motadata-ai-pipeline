// [traces-to: sdk]
package otel

import (
	"testing"

	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel/trace/noop"
)

func TestNATSHandlerMiddleware(t *testing.T) {
	tracer := noop.NewTracerProvider().Tracer("test")
	called := false

	handler := NATSHandlerMiddleware(tracer, "test.handler", func(msg *nats.Msg) {
		called = true
	})

	msg := &nats.Msg{
		Subject: "test.subject",
		Header:  make(nats.Header),
	}
	handler(msg)

	if !called {
		t.Error("middleware did not call next handler")
	}
}

func TestNATSHandlerMiddleware_NilHeaders(t *testing.T) {
	tracer := noop.NewTracerProvider().Tracer("test")
	called := false

	handler := NATSHandlerMiddleware(tracer, "test.handler", func(msg *nats.Msg) {
		called = true
	})

	msg := &nats.Msg{Subject: "test"}
	handler(msg)

	if !called {
		t.Error("middleware did not call next handler with nil headers")
	}
}

func TestNATSHeaderCarrier(t *testing.T) {
	t.Run("get and set", func(t *testing.T) {
		c := &natsHeaderCarrier{header: make(nats.Header)}
		c.Set("traceparent", "00-abc-def-01")
		if got := c.Get("traceparent"); got != "00-abc-def-01" {
			t.Errorf("Get() = %q, want traceparent value", got)
		}
	})

	t.Run("keys", func(t *testing.T) {
		h := make(nats.Header)
		h.Set("A", "1")
		h.Set("B", "2")
		c := &natsHeaderCarrier{header: h}
		keys := c.Keys()
		if len(keys) != 2 {
			t.Errorf("Keys() len = %d, want 2", len(keys))
		}
	})

	t.Run("nil header get", func(t *testing.T) {
		c := &natsHeaderCarrier{}
		if got := c.Get("anything"); got != "" {
			t.Errorf("Get() on nil = %q, want empty", got)
		}
	})

	t.Run("nil header keys", func(t *testing.T) {
		c := &natsHeaderCarrier{}
		if keys := c.Keys(); keys != nil {
			t.Errorf("Keys() on nil = %v, want nil", keys)
		}
	})
}

func TestTracer(t *testing.T) {
	tr := Tracer("test-service")
	if tr == nil {
		t.Error("Tracer() returned nil")
	}
}
