// [traces-to: sdk]
package middleware

import (
	"context"
	"log/slog"

	"github.com/motadata/platform/pkg/sdk/auth"
	sdknats "github.com/motadata/platform/pkg/sdk/nats"
	"github.com/motadata/platform/pkg/sdk/response"
	"github.com/nats-io/nats.go"
)

// AuthMiddleware validates caller roles against the required permission
// by sending an evaluation request to the permission-service via NATS RPC.
func AuthMiddleware(authorizer *auth.Authorizer, resource string, action string) Middleware {
	return func(next nats.MsgHandler) nats.MsgHandler {
		return func(msg *nats.Msg) {
			tc, err := sdknats.ExtractHeaders(msg)
			if err != nil {
				slog.Warn("auth: tenant extraction failed", "error", err, "subject", msg.Subject)
				_ = msg.Respond(response.FailFromError(err))
				return
			}

			allowed, err := authorizer.Evaluate(context.Background(), tc, resource, action, nil)
			if err != nil || !allowed {
				slog.Warn("auth: access denied",
					"tenant_id", tc.TenantID,
					"user_id", tc.UserID,
					"resource", resource,
					"action", action,
					"error", err,
				)
				_ = msg.Respond(response.FailFromError(err))
				return
			}

			next(msg)
		}
	}
}
