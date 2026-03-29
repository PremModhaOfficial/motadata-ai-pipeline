// Package dal provides DAL client adapter for audit repository operations.
// [traces-to: US-INC-03.1.01, US-INC-03.1.02, US-INC-03.1.03, US-INC-03.1.04, US-INC-03.1.05, US-INC-03.1.06]
package dal

import (
	"context"
	"fmt"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
)

const auditTable = "incident_audit_entries"

// AuditDALRepo implements ports.AuditRepository using DAL NATS client.
type AuditDALRepo struct {
	client *dal.Client
}

// NewAuditDALRepo creates a new AuditDALRepo.
func NewAuditDALRepo(client *dal.Client) *AuditDALRepo {
	return &AuditDALRepo{client: client}
}

// Create creates an audit entry via DAL.
func (r *AuditDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert(auditTable, data).
		WithReturning("id", "incident_id", "action", "field_name", "created_at")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create audit: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode audit result: %w", err)
	}
	return encoded, nil
}

// List lists audit entries for an incident with optional filters, paginated.
func (r *AuditDALRepo) List(ctx context.Context, tenantID, incidentID string, filters map[string]interface{}, page, pageSize int) ([]byte, error) {
	qs := dal.NewSelect(auditTable, "*").
		Where("incident_id", "eq", incidentID).
		OrderByDesc("created_at").
		Page(page, pageSize)

	// Apply filters
	for k, v := range filters {
		switch k {
		case "action":
			qs = qs.Where("action", "eq", v)
		case "actor_id":
			qs = qs.Where("actor_id", "eq", v)
		case "field_name":
			qs = qs.Where("field_name", "eq", v)
		case "change_type":
			qs = qs.Where("change_type", "eq", v)
		}
	}

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list audit: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode list result: %w", err)
	}
	return encoded, nil
}
