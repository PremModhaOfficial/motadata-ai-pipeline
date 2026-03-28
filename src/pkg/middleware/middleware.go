// Package middleware provides NATS handler middleware for tenant extraction, auth, and observability.
// [traces-to: SDK]
package middleware

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	apperrors "github.com/motadata/platform/pkg/errors"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/response"
	"github.com/motadata/platform/pkg/tenant"
)

// HandlerFunc is a NATS message handler that receives context and the message.
type HandlerFunc func(ctx context.Context, msg *nats.Msg) error

// Middleware wraps a HandlerFunc and returns a new one.
type Middleware func(HandlerFunc) HandlerFunc

// Chain composes middleware around a handler and returns a nats.MsgHandler.
// Middleware is applied in order: first middleware wraps outermost.
// Mandatory order: OTel -> Tenant -> Auth
func Chain(handler HandlerFunc, middlewares ...Middleware) nats.MsgHandler {
	// Apply middleware in reverse order so the first middleware is outermost.
	h := handler
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}

	return func(msg *nats.Msg) {
		ctx := context.Background()
		if err := h(ctx, msg); err != nil {
			appErr, ok := apperrors.AsAppError(err)
			if ok {
				_ = response.ReplyError(msg, appErr)
			} else {
				_ = response.ReplyError(msg, apperrors.WrapInternal(err, "internal error"))
			}
		}
	}
}

// OTel creates a middleware that extracts/creates trace spans from NATS headers.
func OTel(serviceName string) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(ctx context.Context, msg *nats.Msg) error {
			tracer := otel.Tracer(serviceName)
			ctx, span := tracer.Start(ctx, msg.Subject,
				trace.WithAttributes(
					attribute.String("nats.subject", msg.Subject),
				),
			)
			defer span.End()
			return next(ctx, msg)
		}
	}
}

// Tenant creates a middleware that extracts X-Tenant-ID from NATS headers
// and validates it, then injects it into the context.
func Tenant() Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(ctx context.Context, msg *nats.Msg) error {
			rc, err := natspkg.ExtractContext(msg)
			if err != nil {
				return fmt.Errorf("tenant middleware: %w", err)
			}

			if err := tenant.Validate(rc.TenantID); err != nil {
				return fmt.Errorf("tenant middleware: %w", err)
			}

			ctx = tenant.WithTenantID(ctx, rc.TenantID)
			ctx = tenant.WithUserID(ctx, rc.UserID)
			ctx = tenant.WithRequestID(ctx, rc.RequestID)
			ctx = tenant.WithRoles(ctx, rc.Roles)

			slog.InfoContext(ctx, "request received",
				"tenant_id", rc.TenantID,
				"user_id", rc.UserID,
				"subject", msg.Subject,
			)

			return next(ctx, msg)
		}
	}
}

// Auth creates a middleware that validates the user has access.
// For now, it extracts roles from context -- OPA check is done at the handler level.
func Auth() Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(ctx context.Context, msg *nats.Msg) error {
			userID := tenant.UserIDFromContext(ctx)
			if userID == "" {
				return &apperrors.AppError{
					Code:    apperrors.ErrUnauthorized.Code,
					Message: "user_id not found in context",
				}
			}
			return next(ctx, msg)
		}
	}
}
