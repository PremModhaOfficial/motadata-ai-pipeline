// Package postgres implements the PostgreSQL repository adapters for incident-core-service.
// [traces-to: US-INC-01.1.01]
// [traces-to: US-INC-01.3.01]
package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-core/internal/domain"
)

// IncidentRepo implements ports.IncidentStorer using PostgreSQL.
type IncidentRepo struct{}

// NewIncidentRepo creates a new IncidentRepo.
func NewIncidentRepo() *IncidentRepo {
	return &IncidentRepo{}
}

// Create inserts a new incident within a tenant-scoped transaction.
// [traces-to: US-INC-01.1.01]
func (r *IncidentRepo) Create(ctx context.Context, tx pgx.Tx, inc *domain.Incident) error {
	tagsJSON, err := json.Marshal(inc.Tags)
	if err != nil {
		return fmt.Errorf("incident repo marshal tags: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO incidents (
			id, created_at, updated_at, created_by, updated_by,
			is_deleted, version, incident_number, title, description,
			status, priority, category_id, assignee_id, group_id,
			requester_id, sla_response_due_at, sla_resolution_due_at,
			sla_response_status, sla_resolution_status,
			custom_field_values, source, tags
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15,
			$16, $17, $18,
			$19, $20,
			$21, $22, $23::text[]
		)`,
		inc.ID, inc.CreatedAt, inc.UpdatedAt, inc.CreatedBy, inc.UpdatedBy,
		inc.IsDeleted, inc.Version, inc.IncidentNumber, inc.Title, inc.Description,
		inc.Status, inc.Priority, inc.CategoryID, inc.AssigneeID, inc.GroupID,
		inc.RequesterID, inc.SLAResponseDueAt, inc.SLAResolutionDueAt,
		inc.SLAResponseStatus, inc.SLAResolutionStatus,
		inc.CustomFieldValues, inc.Source, string(tagsJSON),
	)
	if err != nil {
		return fmt.Errorf("incident repo create: %w", err)
	}
	return nil
}

// GetByID retrieves a single incident by ID (non-deleted only).
func (r *IncidentRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.Incident, error) {
	row := tx.QueryRow(ctx, `
		SELECT id, created_at, updated_at, created_by, updated_by,
			is_deleted, deleted_at, version, incident_number, title, description,
			status, priority, category_id, assignee_id, group_id,
			requester_id, sla_response_due_at, sla_resolution_due_at,
			sla_response_status, sla_resolution_status,
			custom_field_values, source, tags
		FROM incidents
		WHERE id = $1 AND is_deleted = false`, id)

	inc := &domain.Incident{}
	err := row.Scan(
		&inc.ID, &inc.CreatedAt, &inc.UpdatedAt, &inc.CreatedBy, &inc.UpdatedBy,
		&inc.IsDeleted, &inc.DeletedAt, &inc.Version, &inc.IncidentNumber, &inc.Title, &inc.Description,
		&inc.Status, &inc.Priority, &inc.CategoryID, &inc.AssigneeID, &inc.GroupID,
		&inc.RequesterID, &inc.SLAResponseDueAt, &inc.SLAResolutionDueAt,
		&inc.SLAResponseStatus, &inc.SLAResolutionStatus,
		&inc.CustomFieldValues, &inc.Source, &inc.Tags,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrIncidentNotFound
		}
		return nil, fmt.Errorf("incident repo get by id: %w", err)
	}
	return inc, nil
}

// Update applies changes with optimistic locking.
func (r *IncidentRepo) Update(ctx context.Context, tx pgx.Tx, inc *domain.Incident) error {
	tagsJSON, err := json.Marshal(inc.Tags)
	if err != nil {
		return fmt.Errorf("incident repo marshal tags: %w", err)
	}

	ct, err := tx.Exec(ctx, `
		UPDATE incidents SET
			updated_at = $1, updated_by = $2,
			title = $3, description = $4, status = $5,
			priority = $6, category_id = $7, assignee_id = $8,
			group_id = $9, requester_id = $10,
			sla_response_due_at = $11, sla_resolution_due_at = $12,
			sla_response_status = $13, sla_resolution_status = $14,
			custom_field_values = $15, source = $16, tags = $17::text[],
			version = version + 1
		WHERE id = $18 AND version = $19 AND is_deleted = false`,
		inc.UpdatedAt, inc.UpdatedBy,
		inc.Title, inc.Description, inc.Status,
		inc.Priority, inc.CategoryID, inc.AssigneeID,
		inc.GroupID, inc.RequesterID,
		inc.SLAResponseDueAt, inc.SLAResolutionDueAt,
		inc.SLAResponseStatus, inc.SLAResolutionStatus,
		inc.CustomFieldValues, inc.Source, string(tagsJSON),
		inc.ID, inc.Version,
	)
	if err != nil {
		return fmt.Errorf("incident repo update: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// SoftDelete marks an incident as deleted.
func (r *IncidentRepo) SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error {
	ct, err := tx.Exec(ctx, `
		UPDATE incidents SET is_deleted = true, deleted_at = now(), updated_at = now()
		WHERE id = $1 AND version = $2 AND is_deleted = false`, id, version)
	if err != nil {
		return fmt.Errorf("incident repo soft delete: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrIncidentNotFound
	}
	return nil
}

// incidentListFilters represents query filters for listing incidents.
// [traces-to: US-INC-01.3.01]
type incidentListFilters struct {
	Limit      int     `json:"limit"`
	Offset     int     `json:"offset"`
	Status     string  `json:"status"`
	Priority   string  `json:"priority"`
	AssigneeID string  `json:"assignee_id"`
	GroupID    string  `json:"group_id"`
	Search     string  `json:"search"`
	SortBy     string  `json:"sort_by"`
	SortOrder  string  `json:"sort_order"`
}

// List returns incidents matching query parameters as JSON bytes.
// [traces-to: US-INC-01.3.01]
func (r *IncidentRepo) List(ctx context.Context, tx pgx.Tx, queryJSON []byte) ([]byte, error) {
	filters := incidentListFilters{Limit: defaultLimit, Offset: 0, SortBy: "created_at", SortOrder: "DESC"}
	if len(queryJSON) > 0 {
		_ = json.Unmarshal(queryJSON, &filters)
	}
	if filters.Limit <= 0 {
		filters.Limit = defaultLimit
	}
	if filters.Limit > maxLimit {
		filters.Limit = maxLimit
	}
	if filters.Offset < 0 {
		filters.Offset = 0
	}

	// Build dynamic WHERE clause with parameterized queries.
	var conditions []string
	var args []any
	argIdx := 1

	conditions = append(conditions, "is_deleted = false")

	if filters.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, filters.Status)
		argIdx++
	}
	if filters.Priority != "" {
		conditions = append(conditions, fmt.Sprintf("priority = $%d", argIdx))
		args = append(args, filters.Priority)
		argIdx++
	}
	if filters.AssigneeID != "" {
		id, err := uuid.Parse(filters.AssigneeID)
		if err == nil {
			conditions = append(conditions, fmt.Sprintf("assignee_id = $%d", argIdx))
			args = append(args, id)
			argIdx++
		}
	}
	if filters.GroupID != "" {
		id, err := uuid.Parse(filters.GroupID)
		if err == nil {
			conditions = append(conditions, fmt.Sprintf("group_id = $%d", argIdx))
			args = append(args, id)
			argIdx++
		}
	}
	if filters.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(title ILIKE $%d OR description ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+filters.Search+"%")
		argIdx++
	}

	// Validate sort column to prevent SQL injection.
	allowedSorts := map[string]bool{
		"created_at":      true,
		"updated_at":      true,
		"priority":        true,
		"status":          true,
		"incident_number": true,
		"title":           true,
	}
	sortBy := "created_at"
	if allowedSorts[filters.SortBy] {
		sortBy = filters.SortBy
	}
	sortOrder := "DESC"
	if strings.EqualFold(filters.SortOrder, "ASC") {
		sortOrder = "ASC"
	}

	query := fmt.Sprintf(`
		SELECT id, created_at, updated_at, created_by, updated_by,
			is_deleted, deleted_at, version, incident_number, title, description,
			status, priority, category_id, assignee_id, group_id,
			requester_id, sla_response_due_at, sla_resolution_due_at,
			sla_response_status, sla_resolution_status,
			custom_field_values, source, tags
		FROM incidents
		WHERE %s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d`,
		strings.Join(conditions, " AND "), sortBy, sortOrder, argIdx, argIdx+1)

	args = append(args, filters.Limit, filters.Offset)

	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("incident repo list: %w", err)
	}
	defer rows.Close()

	var incidents []*domain.Incident
	for rows.Next() {
		inc := &domain.Incident{}
		if err := rows.Scan(
			&inc.ID, &inc.CreatedAt, &inc.UpdatedAt, &inc.CreatedBy, &inc.UpdatedBy,
			&inc.IsDeleted, &inc.DeletedAt, &inc.Version, &inc.IncidentNumber, &inc.Title, &inc.Description,
			&inc.Status, &inc.Priority, &inc.CategoryID, &inc.AssigneeID, &inc.GroupID,
			&inc.RequesterID, &inc.SLAResponseDueAt, &inc.SLAResolutionDueAt,
			&inc.SLAResponseStatus, &inc.SLAResolutionStatus,
			&inc.CustomFieldValues, &inc.Source, &inc.Tags,
		); err != nil {
			return nil, fmt.Errorf("incident repo scan: %w", err)
		}
		incidents = append(incidents, inc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("incident repo rows: %w", err)
	}

	data, err := json.Marshal(incidents)
	if err != nil {
		return nil, fmt.Errorf("incident repo marshal: %w", err)
	}
	return data, nil
}

// NextIncidentNumber generates the next sequential incident number.
// [traces-to: US-INC-01.1.01]
func (r *IncidentRepo) NextIncidentNumber(ctx context.Context, tx pgx.Tx) (int64, error) {
	var num int64
	err := tx.QueryRow(ctx, "SELECT nextval('incident_number_seq')").Scan(&num)
	if err != nil {
		return 0, fmt.Errorf("incident repo next number: %w", err)
	}
	return num, nil
}
