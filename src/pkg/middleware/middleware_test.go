// [traces-to: ALL]
package middleware

import (
	"context"
	"log/slog"
	"os"
	"testing"

	gonats "github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel/trace/noop"

	pkgnats "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestChain_OrderPreservation(t *testing.T) {
	var order []int
	mw1 := func(next pkgnats.HandlerFunc) pkgnats.HandlerFunc {
		return func(ctx context.Context, msg *gonats.Msg) {
			order = append(order, 1)
			next(ctx, msg)
		}
	}
	mw2 := func(next pkgnats.HandlerFunc) pkgnats.HandlerFunc {
		return func(ctx context.Context, msg *gonats.Msg) {
			order = append(order, 2)
			next(ctx, msg)
		}
	}
	handler := func(_ context.Context, _ *gonats.Msg) {
		order = append(order, 3)
	}

	chained := Chain(handler, mw1, mw2)
	chained(context.Background(), &gonats.Msg{})

	if len(order) != 3 || order[0] != 1 || order[1] != 2 || order[2] != 3 {
		t.Errorf("execution order = %v, want [1 2 3]", order)
	}
}

func TestChain_EmptyMiddleware(t *testing.T) {
	called := false
	handler := func(_ context.Context, _ *gonats.Msg) {
		called = true
	}
	chained := Chain(handler)
	chained(context.Background(), &gonats.Msg{})
	if !called {
		t.Error("handler was not called")
	}
}

func TestLogging(t *testing.T) {
	logger := testLogger()
	called := false
	handler := func(_ context.Context, _ *gonats.Msg) {
		called = true
	}
	mw := Logging(logger)
	wrapped := mw(handler)
	wrapped(context.Background(), &gonats.Msg{Subject: "test.subject"})
	if !called {
		t.Error("handler was not called through logging middleware")
	}
}

func TestTracing(t *testing.T) {
	called := false
	handler := func(_ context.Context, _ *gonats.Msg) {
		called = true
	}
	tracer := noop.NewTracerProvider().Tracer("test")
	mw := Tracing(tracer)
	wrapped := mw(handler)
	wrapped(context.Background(), &gonats.Msg{Subject: "test.subject"})
	if !called {
		t.Error("handler was not called through tracing middleware")
	}
}

func TestRecovery_NoPanic(t *testing.T) {
	logger := testLogger()
	called := false
	handler := func(_ context.Context, _ *gonats.Msg) {
		called = true
	}
	mw := Recovery(logger)
	wrapped := mw(handler)
	wrapped(context.Background(), &gonats.Msg{Subject: "test.subject"})
	if !called {
		t.Error("handler was not called")
	}
}

func TestRecovery_WithPanic(t *testing.T) {
	logger := testLogger()
	handler := func(_ context.Context, _ *gonats.Msg) {
		panic("test panic")
	}
	mw := Recovery(logger)
	wrapped := mw(handler)
	// Should not panic
	wrapped(context.Background(), &gonats.Msg{Subject: "test.subject"})
}

func TestTenantExtractor_WithHeaders(t *testing.T) {
	var gotTenantID string
	handler := func(ctx context.Context, _ *gonats.Msg) {
		tc, ok := tenant.FromContext(ctx)
		if ok {
			gotTenantID = tc.TenantID
		}
	}
	mw := TenantExtractor()
	wrapped := mw(handler)

	msg := &gonats.Msg{
		Subject: "test.subject",
		Header: gonats.Header{
			tenant.HeaderTenantID: []string{"tid-123"},
			tenant.HeaderActorID:  []string{"actor-456"},
		},
	}
	wrapped(context.Background(), msg)

	if gotTenantID != "tid-123" {
		t.Errorf("TenantID = %q, want %q", gotTenantID, "tid-123")
	}
}

func TestTenantExtractor_MissingHeaders(t *testing.T) {
	called := false
	handler := func(_ context.Context, _ *gonats.Msg) {
		called = true
	}
	mw := TenantExtractor()
	wrapped := mw(handler)

	msg := &gonats.Msg{Subject: "test.subject"}
	wrapped(context.Background(), msg)

	if called {
		t.Error("handler should not be called when tenant headers are missing")
	}
}
