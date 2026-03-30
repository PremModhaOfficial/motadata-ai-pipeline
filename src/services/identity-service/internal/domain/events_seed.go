// Package domain provides seed-related domain event types.
// [traces-to: US-FND-03.0.01]
// [traces-to: US-FND-03.0.02]
package domain

// RolesSeedEvent is emitted when seed roles are created for a tenant.
type RolesSeedEvent struct {
	TenantID string   `msgpack:"tenant_id"`
	RoleIDs  []string `msgpack:"role_ids"`
}

// PermissionsSeededEvent is emitted when permissions are seeded for a role.
type PermissionsSeededEvent struct {
	TenantID      string `msgpack:"tenant_id"`
	RoleID        string `msgpack:"role_id"`
	RoleName      string `msgpack:"role_name"`
	PermCount     int    `msgpack:"perm_count"`
}
