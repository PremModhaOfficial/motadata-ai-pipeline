// Package tenant provides schema provisioning for the DAL.
// [traces-to: ALL]
package tenant

import (
	"context"
	"fmt"
	"regexp"

	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/data-access-layer/internal/pool"
)

// validSchemaName validates that a schema name matches the safe pattern t_{8hex} or _mgmt.
var validSchemaName = regexp.MustCompile(`^(t_[0-9a-f]{8}|_mgmt)$`)

// Provisioner creates tenant schemas and runs initial migrations.
type Provisioner struct {
	poolMgr *pool.Manager
}

// NewProvisioner creates a new tenant Provisioner.
func NewProvisioner(poolMgr *pool.Manager) *Provisioner {
	return &Provisioner{poolMgr: poolMgr}
}

// ProvisionSchema creates a new tenant schema.
// appDB is the target database (e.g., "motadata_app_db").
// tenantID is the UUID used to derive the schema name via tenant.SchemaName().
// The schema is created only if it does not already exist (idempotent).
func (p *Provisioner) ProvisionSchema(ctx context.Context, appDB, tenantID string) error {
	schemaName := tenant.SchemaName(tenantID)

	// Defense-in-depth: validate schema name before use in DDL
	if !validSchemaName.MatchString(schemaName) {
		return fmt.Errorf("provisioner: invalid schema name %q for tenant %s", schemaName, tenantID)
	}

	dbPool, err := p.poolMgr.GetOrCreatePool(ctx, appDB)
	if err != nil {
		return fmt.Errorf("provisioner: get pool for %s: %w", appDB, err)
	}

	conn, err := dbPool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("provisioner: acquire connection: %w", err)
	}
	defer conn.Release()

	// Create schema if not exists — use quoted identifier for safety
	createSQL := fmt.Sprintf(`CREATE SCHEMA IF NOT EXISTS "%s"`, schemaName)
	if _, err := conn.Exec(ctx, createSQL); err != nil {
		return fmt.Errorf("provisioner: create schema %q: %w", schemaName, err)
	}

	return nil
}
