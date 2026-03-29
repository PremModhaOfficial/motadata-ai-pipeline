// Package domain provides domain event types for the tenant service.
// [traces-to: ALL]
package domain

// TenantProvisionedEvent is emitted when a tenant is provisioned.
type TenantProvisionedEvent struct {
	TenantID  string `msgpack:"tenant_id"`
	Name      string `msgpack:"name"`
	Subdomain string `msgpack:"subdomain"`
}

// TenantSuspendedEvent is emitted when a tenant is suspended.
type TenantSuspendedEvent struct {
	TenantID string `msgpack:"tenant_id"`
}
