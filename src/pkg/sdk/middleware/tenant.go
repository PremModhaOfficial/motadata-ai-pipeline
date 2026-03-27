// [traces-to: sdk]
package middleware

import (
	"context"
	"log/slog"

	sdknats "github.com/motadata/platform/pkg/sdk/nats"
	"github.com/motadata/platform/pkg/sdk/response"
	"github.com/motadata/platform/pkg/sdk/tenant"
	"github.com/nats-io/nats.go"
)

// TenantMiddleware extracts X-Tenant-ID from NATS headers, resolves the schema,
// and injects TenantContext headers into the message for downstream handlers.
func TenantMiddleware(resolver *tenant.SchemaResolver, pool tenant.PoolQuerier) Middleware {
	return func(next nats.MsgHandler) nats.MsgHandler {
		return func(msg *nats.Msg) {
			tc, err := sdknats.ExtractHeaders(msg)
			if err != nil {
				slog.Warn("tenant extraction failed", "error", err, "subject", msg.Subject)
				_ = msg.Respond(response.FailFromError(err))
				return
			}

			// Resolve schema name if not already set.
			if tc.SchemaName == "" && resolver != nil && pool != nil {
				schema, err := resolver.Resolve(context.Background(), pool, tc.TenantID)
				if err != nil {
					slog.Warn("schema resolution failed", "tenant_id", tc.TenantID, "error", err)
					_ = msg.Respond(response.FailFromError(err))
					return
				}
				tc.SchemaName = schema
				// Store resolved schema in header for downstream.
				if msg.Header == nil {
					msg.Header = make(nats.Header)
				}
				msg.Header.Set("X-Tenant-Schema", tc.SchemaName)
			}

			next(msg)
		}
	}
}

// SimpleTenantMiddleware only extracts tenant context without schema resolution.
// Use this when schema resolution is handled elsewhere (e.g., in WithTenant).
func SimpleTenantMiddleware() Middleware {
	return func(next nats.MsgHandler) nats.MsgHandler {
		return func(msg *nats.Msg) {
			_, err := sdknats.ExtractHeaders(msg)
			if err != nil {
				slog.Warn("tenant extraction failed", "error", err, "subject", msg.Subject)
				_ = msg.Respond(response.FailFromError(err))
				return
			}
			next(msg)
		}
	}
}
