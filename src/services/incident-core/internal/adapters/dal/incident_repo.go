// Package dal implements repository interfaces using the DAL NATS client.
// Entity services NEVER import pgxpool -- all DB operations go through DAL.
// [traces-to: US-INC-01.1.01]
package dal

import (
	"context"
	"fmt"
	"time"

	dalclient "github.com/motadata/platform/pkg/dal"
	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/services/incident-core/internal/domain"
	"github.com/motadata/platform/services/incident-core/internal/ports"
)

// IncidentRepo implements ports.IncidentRepository using the DAL client.
type IncidentRepo struct {
	dal *dalclient.Client
}

// NewIncidentRepo creates a new IncidentRepo.
func NewIncidentRepo(dal *dalclient.Client) *IncidentRepo {
	return &IncidentRepo{dal: dal}
}

// Create inserts a new incident via DAL.
func (r *IncidentRepo) Create(ctx context.Context, incident *domain.Incident) error {
	qs := dalclient.QueryStruct{
		Operation: "insert",
		Table:     "incidents",
		Values: map[string]interface{}{
			"id":            incident.ID,
			"tenant_id":     incident.TenantID,
			"title":         incident.Title,
			"description":   incident.Description,
			"status":        string(incident.Status),
			"priority":      string(incident.Priority),
			"category_id":   incident.CategoryID,
			"assignee_id":   incident.AssigneeID,
			"reporter_id":   incident.ReporterID,
			"custom_fields": incident.CustomFields,
			"tags":          incident.Tags,
			"version":       incident.Version,
			"created_at":    incident.CreatedAt,
			"updated_at":    incident.UpdatedAt,
		},
	}

	_, err := r.dal.Mutate(ctx, qs)
	if err != nil {
		return fmt.Errorf("insert incident: %w", err)
	}
	return nil
}

// GetByID retrieves an incident by ID via DAL.
func (r *IncidentRepo) GetByID(ctx context.Context, id string) (*domain.Incident, error) {
	qs := dalclient.QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Columns:   []interface{}{"id", "tenant_id", "title", "description", "status", "priority", "category_id", "assignee_id", "reporter_id", "custom_fields", "tags", "due_date", "resolved_at", "closed_at", "version", "created_at", "updated_at", "deleted_at"},
		Where: &dalclient.WhereClause{
			And: []dalclient.Condition{
				{Field: "id", Op: "eq", Value: id},
				{Field: "deleted_at", Op: "is_null"},
			},
		},
		Limit: 1,
	}

	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return nil, fmt.Errorf("get incident by id: %w", err)
	}

	if result.Total == 0 {
		return nil, apperrors.NewNotFound("incident", id)
	}

	return mapResultToIncident(result, 0)
}

// Update modifies an existing incident via DAL.
func (r *IncidentRepo) Update(ctx context.Context, incident *domain.Incident) error {
	qs := dalclient.QueryStruct{
		Operation: "update",
		Table:     "incidents",
		Where: &dalclient.WhereClause{
			And: []dalclient.Condition{
				{Field: "id", Op: "eq", Value: incident.ID},
			},
		},
		Values: map[string]interface{}{
			"title":         incident.Title,
			"description":   incident.Description,
			"status":        string(incident.Status),
			"priority":      string(incident.Priority),
			"category_id":   incident.CategoryID,
			"assignee_id":   incident.AssigneeID,
			"custom_fields": incident.CustomFields,
			"tags":          incident.Tags,
			"due_date":      incident.DueDate,
			"resolved_at":   incident.ResolvedAt,
			"closed_at":     incident.ClosedAt,
			"version":       incident.Version,
			"updated_at":    incident.UpdatedAt,
		},
	}

	_, err := r.dal.Mutate(ctx, qs)
	if err != nil {
		return fmt.Errorf("update incident: %w", err)
	}
	return nil
}

// Delete soft-deletes an incident via DAL.
func (r *IncidentRepo) Delete(ctx context.Context, id string) error {
	now := time.Now().UTC()
	qs := dalclient.QueryStruct{
		Operation: "update",
		Table:     "incidents",
		Where: &dalclient.WhereClause{
			And: []dalclient.Condition{
				{Field: "id", Op: "eq", Value: id},
			},
		},
		Values: map[string]interface{}{
			"deleted_at": now,
			"updated_at": now,
		},
	}

	_, err := r.dal.Mutate(ctx, qs)
	if err != nil {
		return fmt.Errorf("soft delete incident: %w", err)
	}
	return nil
}

// List retrieves incidents matching filters via DAL.
func (r *IncidentRepo) List(ctx context.Context, filters ports.ListFilters) ([]*domain.Incident, int64, error) {
	conditions := []dalclient.Condition{
		{Field: "deleted_at", Op: "is_null"},
	}
	if filters.Status != "" {
		conditions = append(conditions, dalclient.Condition{Field: "status", Op: "eq", Value: filters.Status})
	}
	if filters.Priority != "" {
		conditions = append(conditions, dalclient.Condition{Field: "priority", Op: "eq", Value: filters.Priority})
	}
	if filters.Assignee != "" {
		conditions = append(conditions, dalclient.Condition{Field: "assignee_id", Op: "eq", Value: filters.Assignee})
	}
	if filters.Category != "" {
		conditions = append(conditions, dalclient.Condition{Field: "category_id", Op: "eq", Value: filters.Category})
	}
	if filters.Search != "" {
		conditions = append(conditions, dalclient.Condition{Field: "title", Op: "like", Value: "%" + filters.Search + "%"})
	}

	limit := filters.Limit
	if limit <= 0 {
		limit = 20
	}

	qs := dalclient.QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Columns:   []interface{}{"id", "tenant_id", "title", "description", "status", "priority", "category_id", "assignee_id", "reporter_id", "version", "created_at", "updated_at"},
		Where:     &dalclient.WhereClause{And: conditions},
		Limit:     limit,
		Offset:    filters.Offset,
	}

	if filters.SortField != "" {
		qs.OrderBy = []dalclient.OrderSpec{{Field: filters.SortField, Desc: filters.SortDesc}}
	} else {
		qs.OrderBy = []dalclient.OrderSpec{{Field: "created_at", Desc: true}}
	}

	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return nil, 0, fmt.Errorf("list incidents: %w", err)
	}

	incidents := make([]*domain.Incident, 0)
	if result.Total > 0 && len(result.Data) > 0 && len(result.Data[0]) > 0 {
		for i := range result.Data[0] {
			inc, err := mapResultToIncident(result, i)
			if err != nil {
				continue
			}
			incidents = append(incidents, inc)
		}
	}

	return incidents, result.Total, nil
}

// mapResultToIncident converts a columnar result row to an Incident.
func mapResultToIncident(result *dalclient.Result, idx int) (*domain.Incident, error) {
	if len(result.Data) == 0 || idx >= len(result.Data[0]) {
		return nil, fmt.Errorf("index out of range")
	}

	getString := func(colIdx int) string {
		if colIdx < len(result.Data) {
			if v, ok := result.Data[colIdx][idx].(string); ok {
				return v
			}
		}
		return ""
	}

	inc := &domain.Incident{
		ID:          getString(0),
		TenantID:    getString(1),
		Title:       getString(2),
		Description: getString(3),
		Status:      domain.IncidentStatus(getString(4)),
		Priority:    domain.IncidentPriority(getString(5)),
	}
	return inc, nil
}
