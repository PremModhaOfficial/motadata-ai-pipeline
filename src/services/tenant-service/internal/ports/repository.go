// Package ports defines repository interfaces for the tenant service.
// [traces-to: ALL]
package ports

import "context"

// TenantRepository defines data access operations for tenants.
type TenantRepository interface {
	Create(ctx context.Context, data map[string]interface{}) ([]byte, error)
	GetByID(ctx context.Context, tenantID string) ([]byte, error)
	List(ctx context.Context, page, pageSize int) ([]byte, error)
	Suspend(ctx context.Context, tenantID string, version int) ([]byte, error)
}
