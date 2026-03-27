// [traces-to: sdk]
package middleware

import (
	"testing"

	"github.com/nats-io/nats.go"
)

func TestChain_Empty(t *testing.T) {
	called := false
	handler := func(msg *nats.Msg) {
		called = true
	}

	chained := Chain(handler)
	chained(&nats.Msg{})

	if !called {
		t.Error("expected handler to be called")
	}
}

func TestChain_Order(t *testing.T) {
	var order []string

	mw1 := func(next nats.MsgHandler) nats.MsgHandler {
		return func(msg *nats.Msg) {
			order = append(order, "mw1-before")
			next(msg)
			order = append(order, "mw1-after")
		}
	}

	mw2 := func(next nats.MsgHandler) nats.MsgHandler {
		return func(msg *nats.Msg) {
			order = append(order, "mw2-before")
			next(msg)
			order = append(order, "mw2-after")
		}
	}

	handler := func(msg *nats.Msg) {
		order = append(order, "handler")
	}

	chained := Chain(handler, mw1, mw2)
	chained(&nats.Msg{})

	expected := []string{"mw1-before", "mw2-before", "handler", "mw2-after", "mw1-after"}
	if len(order) != len(expected) {
		t.Fatalf("order len = %d, want %d: %v", len(order), len(expected), order)
	}
	for i, v := range expected {
		if order[i] != v {
			t.Errorf("order[%d] = %q, want %q", i, order[i], v)
		}
	}
}

func TestChain_MiddlewareCanShortCircuit(t *testing.T) {
	handlerCalled := false

	blocker := func(next nats.MsgHandler) nats.MsgHandler {
		return func(msg *nats.Msg) {
			// Do not call next -- short circuit.
		}
	}

	handler := func(msg *nats.Msg) {
		handlerCalled = true
	}

	chained := Chain(handler, blocker)
	chained(&nats.Msg{})

	if handlerCalled {
		t.Error("handler should not be called when middleware short-circuits")
	}
}

func TestSimpleTenantMiddleware_MissingHeader(t *testing.T) {
	handlerCalled := false
	handler := func(msg *nats.Msg) {
		handlerCalled = true
	}

	mw := SimpleTenantMiddleware()
	wrapped := mw(handler)

	// Message without tenant header -- should fail.
	msg := &nats.Msg{
		Subject: "test",
		Header:  make(nats.Header),
	}
	// SimpleTenantMiddleware calls msg.Respond which will fail on a non-connected msg.
	// That's OK for the test -- we just verify the handler is NOT called.
	wrapped(msg)

	if handlerCalled {
		t.Error("handler should not be called without tenant header")
	}
}
