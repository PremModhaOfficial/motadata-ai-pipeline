// Package tenant provides tenant schema lookup and caching for the DAL.
// [traces-to: ALL]
package tenant

import (
	"sync"
)

// Registry caches tenant-to-schema mappings.
type Registry struct {
	schemas map[string]string
	mu      sync.RWMutex
}

// NewRegistry creates a new tenant Registry.
func NewRegistry() *Registry {
	return &Registry{
		schemas: make(map[string]string),
	}
}

// GetSchema returns the schema name for a tenant ID.
func (r *Registry) GetSchema(tenantID string) (string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.schemas[tenantID]
	return s, ok
}

// SetSchema caches a tenant-to-schema mapping.
func (r *Registry) SetSchema(tenantID, schemaName string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.schemas[tenantID] = schemaName
}
