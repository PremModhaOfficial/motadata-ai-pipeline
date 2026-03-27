// [traces-to: sdk]
package nats

import (
	"github.com/motadata/platform/pkg/sdk/tenant"
	"github.com/nats-io/nats.go"
)

// InjectHeaders adds tenant context and trace headers to a NATS message.
// Headers: X-Tenant-ID, X-User-ID, X-User-Roles, X-Request-ID, traceparent.
func InjectHeaders(msg *nats.Msg, tc tenant.TenantContext) *nats.Msg {
	if msg.Header == nil {
		msg.Header = make(nats.Header)
	}
	if tc.TenantID != "" {
		msg.Header.Set(tenant.HeaderTenantID, tc.TenantID)
	}
	if tc.UserID != "" {
		msg.Header.Set(tenant.HeaderUserID, tc.UserID)
	}
	if len(tc.Roles) > 0 {
		roles := ""
		for i, r := range tc.Roles {
			if i > 0 {
				roles += ","
			}
			roles += r
		}
		msg.Header.Set(tenant.HeaderUserRoles, roles)
	}
	if tc.RequestID != "" {
		msg.Header.Set(tenant.HeaderRequestID, tc.RequestID)
	}
	return msg
}

// ExtractHeaders reads tenant context from a NATS message.
// This is a convenience wrapper around tenant.FromHeaders.
func ExtractHeaders(msg *nats.Msg) (tenant.TenantContext, error) {
	return tenant.FromHeaders(&natsHeaderAdapter{msg: msg})
}

// natsHeaderAdapter adapts *nats.Msg to tenant.HeaderGetter.
type natsHeaderAdapter struct {
	msg *nats.Msg
}

func (a *natsHeaderAdapter) Header() map[string][]string {
	if a.msg.Header == nil {
		return nil
	}
	return map[string][]string(a.msg.Header)
}
