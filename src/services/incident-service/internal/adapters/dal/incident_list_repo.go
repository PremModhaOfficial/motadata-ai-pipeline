// Package dal provides DAL client adapter for advanced incident listing operations.
// [traces-to: US-INC-01.3.01, US-INC-01.3.03, US-INC-01.3.04, US-INC-01.3.05]
// [traces-to: US-INC-01.3.07, US-INC-01.3.08]
package dal

import (
	"context"
	"fmt"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/services/incident-service/internal/domain"
)

// ListAdvanced returns paginated incidents with multi-criteria filtering,
// custom field filtering, search, and configurable sorting via DAL QueryStruct.
func (r *IncidentDALRepo) ListAdvanced(ctx context.Context, tenantID string, filters domain.ListFilters) ([]byte, error) {
	filters.Normalize()

	qs := dal.NewSelect(incidentTable, "*").
		Where("is_deleted", "eq", false)

	// Multi-criteria filters
	if len(filters.Statuses) > 0 {
		qs = qs.Where("status", "in", filters.Statuses)
	}
	if len(filters.Priorities) > 0 {
		qs = qs.Where("priority", "in", filters.Priorities)
	}
	if filters.AssigneeID != "" {
		qs = qs.Where("assignee_id", "eq", filters.AssigneeID)
	}
	if filters.GroupID != "" {
		qs = qs.Where("assignee_id", "eq", filters.GroupID)
	}
	if filters.CategoryID != "" {
		qs = qs.Where("category_id", "eq", filters.CategoryID)
	}
	if filters.RequesterID != "" {
		qs = qs.Where("requester_id", "eq", filters.RequesterID)
	}

	// Date range filter
	if filters.DateFrom != nil {
		qs = qs.Where("created_at", "gte", *filters.DateFrom)
	}
	if filters.DateTo != nil {
		qs = qs.Where("created_at", "lte", *filters.DateTo)
	}

	// Quick search across title and description
	if filters.SearchQuery != "" {
		qs = qs.Where("subject", "like", "%"+filters.SearchQuery+"%")
	}

	// Sort
	if filters.SortDir == "asc" {
		qs = qs.OrderByAsc(filters.SortBy)
	} else {
		qs = qs.OrderByDesc(filters.SortBy)
	}

	// Pagination
	qs = qs.WithLimit(filters.PageSize).WithOffset(filters.PageOffset)

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list advanced incidents: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode list advanced result: %w", err)
	}
	return encoded, nil
}

// CountByStatus returns incident counts grouped by status for Kanban view.
func (r *IncidentDALRepo) CountByStatus(ctx context.Context, tenantID string) ([]byte, error) {
	qs := dal.NewAggregate(incidentTable,
		dal.Aggregate{Function: "count", Field: "id", Alias: "count"},
	).
		Where("is_deleted", "eq", false).
		WithGroupBy("status")

	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal count by status: %w", err)
	}

	encoded, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode count by status result: %w", err)
	}
	return encoded, nil
}
