// Package middleware provides NATS handler middleware for cross-cutting concerns:
// logging, tracing, panic recovery, tenant extraction, and authorization.
// [traces-to: ALL]
package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"time"

	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"
	"go.opentelemetry.io/otel/trace"

	"github.com/motadata/platform/pkg/auth"
	pkgnats "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
)

// Chain applies middleware to a handler in order (first middleware wraps outermost).
func Chain(handler pkgnats.HandlerFunc, mw ...pkgnats.MiddlewareFunc) pkgnats.HandlerFunc {
	for i := len(mw) - 1; i >= 0; i-- {
		handler = mw[i](handler)
	}
	return handler
}

// Logging creates a middleware that logs request details and duration.
func Logging(logger *slog.Logger) pkgnats.MiddlewareFunc {
	return func(next pkgnats.HandlerFunc) pkgnats.HandlerFunc {
		return func(ctx context.Context, msg *gonats.Msg) {
			start := time.Now()
			tc, _ := tenant.FromContext(ctx)

			next(ctx, msg)

			duration := time.Since(start)
			attrs := []any{
				slog.String("subject", msg.Subject),
				slog.Duration("duration", duration),
			}
			if tc != nil {
				attrs = append(attrs, slog.String("tenant_id", tc.TenantID))
				attrs = append(attrs, slog.String("request_id", tc.RequestID))
			}
			logger.Info("nats request handled", attrs...)
		}
	}
}

// Tracing creates a middleware that wraps each handler in an OTel span.
func Tracing(tracer trace.Tracer) pkgnats.MiddlewareFunc {
	return func(next pkgnats.HandlerFunc) pkgnats.HandlerFunc {
		return func(ctx context.Context, msg *gonats.Msg) {
			ctx, span := tracer.Start(ctx, msg.Subject)
			defer span.End()
			next(ctx, msg)
		}
	}
}

// Recovery creates a middleware that recovers from panics and responds with error.
func Recovery(logger *slog.Logger) pkgnats.MiddlewareFunc {
	return func(next pkgnats.HandlerFunc) pkgnats.HandlerFunc {
		return func(ctx context.Context, msg *gonats.Msg) {
			defer func() {
				if r := recover(); r != nil {
					logger.Error("panic recovered in NATS handler",
						slog.String("subject", msg.Subject),
						slog.String("panic", fmt.Sprintf("%v", r)),
						slog.String("stack", string(debug.Stack())),
					)
					errResp := pkgnats.NATSError{
						Code:    "INTERNAL_ERROR",
						Message: "internal server error",
					}
					payload, _ := msgpack.Marshal(errResp)
					_ = msg.Respond(payload)
				}
			}()
			next(ctx, msg)
		}
	}
}

// TenantExtractor creates a middleware that extracts tenant context from NATS headers.
func TenantExtractor() pkgnats.MiddlewareFunc {
	return func(next pkgnats.HandlerFunc) pkgnats.HandlerFunc {
		return func(ctx context.Context, msg *gonats.Msg) {
			tc, err := tenant.FromNATSMsg(msg)
			if err != nil {
				errResp := pkgnats.NATSError{
					Code:    "UNAUTHORIZED",
					Message: err.Error(),
				}
				payload, _ := msgpack.Marshal(errResp)
				_ = msg.Respond(payload)
				return
			}
			ctx = tenant.WithTenant(ctx, tc)
			next(ctx, msg)
		}
	}
}

// Authorization creates a middleware that checks OPA policy before the handler.
func Authorization(opa *auth.OPAClient, action, resource string) pkgnats.MiddlewareFunc {
	return func(next pkgnats.HandlerFunc) pkgnats.HandlerFunc {
		return func(ctx context.Context, msg *gonats.Msg) {
			tc, ok := tenant.FromContext(ctx)
			if !ok {
				errResp := pkgnats.NATSError{Code: "UNAUTHORIZED", Message: "tenant context required"}
				payload, _ := msgpack.Marshal(errResp)
				_ = msg.Respond(payload)
				return
			}

			allowed, err := opa.Authorize(ctx, &auth.AuthzInput{
				TenantID: tc.TenantID,
				UserID:   tc.ActorID,
				Action:   action,
				Resource: resource,
			})
			if err != nil {
				errResp := pkgnats.NATSError{Code: "INTERNAL_ERROR", Message: "authorization check failed"}
				payload, _ := msgpack.Marshal(errResp)
				_ = msg.Respond(payload)
				return
			}
			if !allowed {
				errResp := pkgnats.NATSError{Code: "FORBIDDEN", Message: "insufficient permissions"}
				payload, _ := msgpack.Marshal(errResp)
				_ = msg.Respond(payload)
				return
			}

			next(ctx, msg)
		}
	}
}
