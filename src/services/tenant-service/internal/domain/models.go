// Package domain provides domain entity types for the tenant service.
// [traces-to: ALL]
package domain

import "time"

// Tenant represents a platform tenant.
type Tenant struct {
	ID          string    `msgpack:"id"`
	Name        string    `msgpack:"name"`
	Subdomain   string    `msgpack:"subdomain"`
	Status      string    `msgpack:"status"`
	Plan        string    `msgpack:"plan"`
	SchemaName  string    `msgpack:"schema_name"`
	AdminEmail  string    `msgpack:"admin_email"`
	Version     int       `msgpack:"version"`
	CreatedAt   time.Time `msgpack:"created_at"`
	UpdatedAt   time.Time `msgpack:"updated_at"`
	SuspendedAt time.Time `msgpack:"suspended_at"`
}

// NewTenant creates a new Tenant.
func NewTenant(id, name, subdomain, adminEmail string) *Tenant {
	now := time.Now().UTC()
	return &Tenant{
		ID:         id,
		Name:       name,
		Subdomain:  subdomain,
		Status:     "active",
		Plan:       "standard",
		AdminEmail: adminEmail,
		Version:    1,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}
