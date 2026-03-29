// Package dal provides DAL client adapter for incident repository operations.
// [traces-to: US-INC-01.1.01, US-INC-01.1.02, US-INC-01.1.03, US-INC-01.1.04, US-INC-01.1.05]
package dal

import (
	"context"
	"fmt"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/cache"
	"github.com/motadata/platform/pkg/dal"
)

const incidentTable = "incidents"

// IncidentDALRepo implements ports.IncidentRepository using DAL NATS client.
type IncidentDALRepo struct {
	client *dal.Client
	l1     *cache.Cache
}

// NewIncidentDALRepo creates a new IncidentDALRepo.
func NewIncidentDALRepo(client *dal.Client, l1 *cache.Cache) *IncidentDALRepo {
	return &IncidentDALRepo{client: client, l1: l1}
}

// Create inserts a new incident via DAL.
func (r *IncidentDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert(incidentTable, data).
		WithReturning("id", "subject", "status", "priority", "created_at")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create incident: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode create result: %w", err)
	}
	return encoded, nil
}

// GetByID retrieves an incident by ID, checking L1 cache first.
func (r *IncidentDALRepo) GetByID(ctx context.Context, tenantID, incidentID string) ([]byte, error) {
	// Check L1 cache
	if cached, ok := r.l1.Get(tenantID, incidentTable, incidentID); ok {
		return cached, nil
	}

	qs := dal.NewSelect(incidentTable, "*").
		Where("id", "eq", incidentID).
		Where("is_deleted", "eq", false).
		WithLimit(1)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get incident: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode get result: %w", err)
	}

	// Store in L1 cache
	_ = r.l1.Set(tenantID, incidentTable, incidentID, encoded, cache.DefaultTTL)

	return encoded, nil
}

// Update modifies incident fields with optional optimistic locking.
func (r *IncidentDALRepo) Update(ctx context.Context, tenantID, incidentID string, data map[string]interface{}, version int) ([]byte, error) {
	qs := dal.NewUpdate(incidentTable, data).
		Where("id", "eq", incidentID).
		Where("is_deleted", "eq", false).
		WithReturning("id", "subject", "status", "priority", "version", "updated_at")

	if version > 0 {
		qs = qs.Where("version", "eq", version)
		data["version"] = version + 1
		qs.Data = data
	}

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal update incident: %w", err)
	}

	// Invalidate L1 cache
	r.l1.Delete(tenantID, incidentTable, incidentID)

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode update result: %w", err)
	}
	return encoded, nil
}

// List returns paginated incidents with optional filters.
func (r *IncidentDALRepo) List(ctx context.Context, tenantID string, filters map[string]interface{}, page, pageSize int) ([]byte, error) {
	qs := dal.NewSelect(incidentTable, "*").
		Where("is_deleted", "eq", false).
		OrderByDesc("created_at").
		Page(page, pageSize)

	// Apply dynamic filters
	for k, v := range filters {
		switch k {
		case "status":
			qs = qs.Where("status", "eq", v)
		case "priority":
			qs = qs.Where("priority", "eq", v)
		case "category_id":
			qs = qs.Where("category_id", "eq", v)
		case "assignee_id":
			qs = qs.Where("assignee_id", "eq", v)
		}
	}

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list incidents: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode list result: %w", err)
	}
	return encoded, nil
}

// SoftDelete soft-deletes an incident.
func (r *IncidentDALRepo) SoftDelete(ctx context.Context, tenantID, incidentID string) ([]byte, error) {
	qs := dal.NewSoftDelete(incidentTable).
		Where("id", "eq", incidentID).
		WithReturning("id")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal soft delete incident: %w", err)
	}

	r.l1.Delete(tenantID, incidentTable, incidentID)

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode delete result: %w", err)
	}
	return encoded, nil
}

// CountByCategoryID counts active incidents linked to a category.
func (r *IncidentDALRepo) CountByCategoryID(ctx context.Context, tenantID, categoryID string) (int, error) {
	qs := dal.NewCount(incidentTable).
		Where("category_id", "eq", categoryID).
		Where("is_deleted", "eq", false)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return 0, fmt.Errorf("dal count incidents by category: %w", err)
	}

	return result.Total, nil
}
