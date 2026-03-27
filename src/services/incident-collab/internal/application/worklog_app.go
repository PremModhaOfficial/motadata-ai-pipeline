// Package application provides worklog use case orchestration.
// [traces-to: US-INC-04.2.01]
// [traces-to: US-INC-04.2.02]
// [traces-to: US-INC-04.2.03]
// [traces-to: US-INC-04.2.04]
// [traces-to: US-INC-04.2.05]
// [traces-to: US-INC-04.2.06]
package application

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	sdkdb "github.com/motadata/platform/pkg/sdk/database"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
	"github.com/motadata/platform/services/incident-collab/internal/ports"
)

// WorklogAppService orchestrates worklog entry use cases.
type WorklogAppService struct {
	pool      *pgxpool.Pool
	worklogs  ports.WorklogStorer
	publisher ports.EventPublisher
}

// NewWorklogAppService creates a new WorklogAppService.
func NewWorklogAppService(pool *pgxpool.Pool, worklogs ports.WorklogStorer, publisher ports.EventPublisher) *WorklogAppService {
	return &WorklogAppService{pool: pool, worklogs: worklogs, publisher: publisher}
}

// createWorklogRequest is the JSON request body for creating a worklog entry.
type createWorklogRequest struct {
	IncidentID       string `json:"incident_id"`
	AgentID          string `json:"agent_id"`
	LoggedDate       string `json:"logged_date"`
	TimeSpentSeconds int    `json:"time_spent_seconds"`
	Description      string `json:"description"`
}

// Create adds a new worklog entry.
// [traces-to: US-INC-04.2.01]
func (s *WorklogAppService) Create(ctx context.Context, schemaName, tenantID string, req json.RawMessage) (json.RawMessage, error) {
	var r createWorklogRequest
	if err := json.Unmarshal(req, &r); err != nil {
		return nil, fmt.Errorf("unmarshal create worklog request: %w", err)
	}

	if r.TimeSpentSeconds <= 0 {
		return nil, domain.ErrInvalidTimeSpent
	}

	r.Description = strings.TrimSpace(r.Description)
	if r.Description == "" {
		return nil, fmt.Errorf("description is required: %w", domain.ErrBodyRequired)
	}

	incidentID, err := uuid.Parse(r.IncidentID)
	if err != nil {
		return nil, fmt.Errorf("parse incident_id: %w", err)
	}
	agentID, err := uuid.Parse(r.AgentID)
	if err != nil {
		return nil, fmt.Errorf("parse agent_id: %w", err)
	}

	loggedDate := time.Now().UTC()
	if r.LoggedDate != "" {
		loggedDate, err = time.Parse("2006-01-02", r.LoggedDate)
		if err != nil {
			return nil, fmt.Errorf("parse logged_date: %w", err)
		}
	}

	entry := domain.NewWorklogEntry(incidentID, agentID, loggedDate, r.TimeSpentSeconds)
	entry.Description = r.Description

	err = sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		return s.worklogs.Create(ctx, tx, entry)
	})
	if err != nil {
		return nil, fmt.Errorf("create worklog entry: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishWorklogAdded(ctx, tenantID, entry)
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return nil, fmt.Errorf("marshal worklog entry: %w", err)
	}
	return data, nil
}

// updateWorklogRequest is the JSON request body for updating a worklog entry.
type updateWorklogRequest struct {
	LoggedDate       string `json:"logged_date"`
	TimeSpentSeconds int    `json:"time_spent_seconds"`
	Description      string `json:"description"`
	UpdatedBy        string `json:"updated_by"`
	Version          int    `json:"version"`
}

// Update modifies an existing worklog entry.
// [traces-to: US-INC-04.2.02]
func (s *WorklogAppService) Update(ctx context.Context, schemaName, tenantID string, id uuid.UUID, req json.RawMessage) (json.RawMessage, error) {
	var r updateWorklogRequest
	if err := json.Unmarshal(req, &r); err != nil {
		return nil, fmt.Errorf("unmarshal update worklog request: %w", err)
	}

	if r.TimeSpentSeconds <= 0 {
		return nil, domain.ErrInvalidTimeSpent
	}

	updatedBy, err := uuid.Parse(r.UpdatedBy)
	if err != nil {
		return nil, fmt.Errorf("parse updated_by: %w", err)
	}

	loggedDate := time.Now().UTC()
	if r.LoggedDate != "" {
		loggedDate, err = time.Parse("2006-01-02", r.LoggedDate)
		if err != nil {
			return nil, fmt.Errorf("parse logged_date: %w", err)
		}
	}

	entry := &domain.WorklogEntry{
		ID:               id,
		LoggedDate:       loggedDate,
		TimeSpentSeconds: r.TimeSpentSeconds,
		Description:      r.Description,
		UpdatedBy:        updatedBy,
		Version:          r.Version,
	}

	err = sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		return s.worklogs.Update(ctx, tx, entry)
	})
	if err != nil {
		return nil, fmt.Errorf("update worklog entry: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishWorklogUpdated(ctx, tenantID, entry)
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return nil, fmt.Errorf("marshal worklog entry: %w", err)
	}
	return data, nil
}

// Delete soft-deletes a worklog entry.
// [traces-to: US-INC-04.2.03]
func (s *WorklogAppService) Delete(ctx context.Context, schemaName, tenantID string, id uuid.UUID, version int) error {
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		return s.worklogs.SoftDelete(ctx, tx, id, version)
	})
	if err != nil {
		return err
	}
	if s.publisher != nil {
		_ = s.publisher.PublishWorklogDeleted(ctx, tenantID, id)
	}
	return nil
}

// ListByIncident returns worklog entries for an incident.
// [traces-to: US-INC-04.2.04]
func (s *WorklogAppService) ListByIncident(ctx context.Context, schemaName string, incidentID uuid.UUID, queryJSON []byte) ([]byte, error) {
	var result []byte
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		result, err = s.worklogs.ListByIncident(ctx, tx, incidentID, queryJSON)
		return err
	})
	return result, err
}

// TotalTimeSpent returns the total time spent in seconds for an incident.
// [traces-to: US-INC-04.2.05]
func (s *WorklogAppService) TotalTimeSpent(ctx context.Context, schemaName string, incidentID uuid.UUID) (int64, error) {
	var total int64
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		total, err = s.worklogs.SumTimeSpent(ctx, tx, incidentID)
		return err
	})
	return total, err
}

// TimeRollupByDateRange returns the total time spent within a date range.
// [traces-to: US-INC-04.2.06]
func (s *WorklogAppService) TimeRollupByDateRange(ctx context.Context, schemaName string, incidentID uuid.UUID, from, to time.Time) (int64, error) {
	if from.After(to) {
		return 0, domain.ErrInvalidDateRange
	}
	var total int64
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		total, err = s.worklogs.SumByDateRange(ctx, tx, incidentID, from, to)
		return err
	})
	return total, err
}
