// Package dal provides DAL client adapters for the tenant service.
// Tenant data lives in the _mgmt schema, so we use "mgmt" as the tenant ID
// for all DAL requests (DAL routes "mgmt" to the _mgmt schema).
// [traces-to: US-FND-01.1.01, US-FND-01.1.02]
package dal

import (
	"context"
	"fmt"
	"time"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
)

const (
	tableTenants = "tenants"
	mgmtTenantID = "mgmt"
)

// TenantDALRepo implements ports.TenantRepository.
type TenantDALRepo struct {
	client *dal.Client
}

// NewTenantDALRepo creates a new TenantDALRepo.
func NewTenantDALRepo(client *dal.Client) *TenantDALRepo {
	return &TenantDALRepo{client: client}
}

// Create creates a new tenant record in the _mgmt schema.
func (r *TenantDALRepo) Create(ctx context.Context, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert(tableTenants, data).
		WithReturning("id", "name", "subdomain", "status", "schema_name", "version")
	result, err := r.client.Execute(ctx, mgmtTenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create tenant: %w", err)
	}
	return marshalResult(result)
}

// GetByID retrieves a tenant by ID.
func (r *TenantDALRepo) GetByID(ctx context.Context, tenantID string) ([]byte, error) {
	qs := dal.NewSelect(tableTenants,
		"id", "name", "subdomain", "status", "plan", "schema_name",
		"admin_email", "version", "created_at", "updated_at", "suspended_at").
		Where("id", "eq", tenantID).
		WithLimit(1)
	result, err := r.client.Execute(ctx, mgmtTenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get tenant: %w", err)
	}
	return marshalResult(result)
}

// List returns paginated tenants.
func (r *TenantDALRepo) List(ctx context.Context, page, pageSize int) ([]byte, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	qs := dal.NewSelect(tableTenants,
		"id", "name", "subdomain", "status", "plan", "schema_name",
		"admin_email", "version", "created_at").
		OrderByDesc("created_at").
		Page(page, pageSize)
	result, err := r.client.Execute(ctx, mgmtTenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list tenants: %w", err)
	}
	return marshalResult(result)
}

// Suspend marks a tenant as suspended with optimistic locking.
func (r *TenantDALRepo) Suspend(ctx context.Context, tenantID string, version int) ([]byte, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	qs := dal.NewUpdate(tableTenants, map[string]interface{}{
		"status":       "suspended",
		"suspended_at": now,
		"updated_at":   now,
		"version":      version + 1,
	}).
		Where("id", "eq", tenantID).
		Where("version", "eq", version).
		WithReturning("id", "status", "version")
	result, err := r.client.Execute(ctx, mgmtTenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal suspend tenant: %w", err)
	}
	return marshalResult(result)
}

func marshalResult(result *dal.Result) ([]byte, error) {
	if result == nil {
		return nil, nil
	}
	data, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("marshal result: %w", err)
	}
	return data, nil
}
