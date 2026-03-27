// Package postgres implements SLA timer repository for incident-sla-service.
// [traces-to: US-INC-05.1.01]
// [traces-to: US-INC-05.1.03]
// [traces-to: US-INC-05.1.04]
// [traces-to: US-INC-05.2.01]
package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
)

// SLATimerRepo implements ports.SLATimerStorer.
type SLATimerRepo struct{}

// NewSLATimerRepo creates a new SLATimerRepo.
func NewSLATimerRepo() *SLATimerRepo { return &SLATimerRepo{} }

// Create inserts a new SLA timer.
func (r *SLATimerRepo) Create(ctx context.Context, tx pgx.Tx, timer *domain.SLATimer) error {
	sql := `INSERT INTO sla_timers
		(id, created_at, updated_at, created_by, updated_by, version,
		 incident_id, sla_type, target_seconds, schedule_id, priority,
		 timer_status, elapsed_seconds, last_started_at, started_at,
		 paused_at, met_at, breached_at, due_at,
		 last_escalation_level, last_escalated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)`
	_, err := tx.Exec(ctx, sql,
		timer.ID, timer.CreatedAt, timer.UpdatedAt, timer.CreatedBy, timer.UpdatedBy,
		timer.Version, timer.IncidentID, timer.SLAType, timer.TargetSeconds,
		timer.ScheduleID, timer.Priority, timer.TimerStatus, timer.ElapsedSeconds,
		timer.LastStartedAt, timer.StartedAt, timer.PausedAt, timer.MetAt,
		timer.BreachedAt, timer.DueAt, timer.LastEscalationLevel, timer.LastEscalatedAt)
	if err != nil {
		return fmt.Errorf("insert sla_timers: %w", err)
	}
	return nil
}

// Update modifies a timer with optimistic locking.
func (r *SLATimerRepo) Update(ctx context.Context, tx pgx.Tx, timer *domain.SLATimer) error {
	sql := `UPDATE sla_timers
		SET updated_at = $1, version = version + 1,
		    timer_status = $2, elapsed_seconds = $3,
		    last_started_at = $4, paused_at = $5, met_at = $6,
		    breached_at = $7, due_at = $8,
		    last_escalation_level = $9, last_escalated_at = $10
		WHERE id = $11 AND version = $12 AND is_deleted = false`
	tag, err := tx.Exec(ctx, sql,
		timer.UpdatedAt, timer.TimerStatus, timer.ElapsedSeconds,
		timer.LastStartedAt, timer.PausedAt, timer.MetAt,
		timer.BreachedAt, timer.DueAt,
		timer.LastEscalationLevel, timer.LastEscalatedAt,
		timer.ID, timer.Version)
	if err != nil {
		return fmt.Errorf("update sla_timers: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOptimisticLockConflict
	}
	return nil
}

// GetByIncident retrieves a timer by incident ID and SLA type.
func (r *SLATimerRepo) GetByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, slaType string) (*domain.SLATimer, error) {
	sql := `SELECT id, created_at, updated_at, created_by, updated_by, is_deleted, deleted_at,
		version, incident_id, sla_type, target_seconds, schedule_id, priority,
		timer_status, elapsed_seconds, last_started_at, started_at,
		paused_at, met_at, breached_at, due_at,
		last_escalation_level, last_escalated_at
		FROM sla_timers
		WHERE incident_id = $1 AND sla_type = $2 AND is_deleted = false`
	row := tx.QueryRow(ctx, sql, incidentID, slaType)
	t := &domain.SLATimer{}
	err := row.Scan(
		&t.ID, &t.CreatedAt, &t.UpdatedAt, &t.CreatedBy, &t.UpdatedBy,
		&t.IsDeleted, &t.DeletedAt, &t.Version, &t.IncidentID, &t.SLAType,
		&t.TargetSeconds, &t.ScheduleID, &t.Priority, &t.TimerStatus,
		&t.ElapsedSeconds, &t.LastStartedAt, &t.StartedAt, &t.PausedAt,
		&t.MetAt, &t.BreachedAt, &t.DueAt,
		&t.LastEscalationLevel, &t.LastEscalatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrSLATimerNotFound
		}
		return nil, fmt.Errorf("get sla_timer by incident: %w", err)
	}
	return t, nil
}

// ListRunning returns all running timers for tick processing.
func (r *SLATimerRepo) ListRunning(ctx context.Context, tx pgx.Tx) ([]*domain.SLATimer, error) {
	sql := `SELECT id, created_at, updated_at, created_by, updated_by, is_deleted, deleted_at,
		version, incident_id, sla_type, target_seconds, schedule_id, priority,
		timer_status, elapsed_seconds, last_started_at, started_at,
		paused_at, met_at, breached_at, due_at,
		last_escalation_level, last_escalated_at
		FROM sla_timers
		WHERE timer_status = 'running' AND is_deleted = false
		ORDER BY created_at ASC LIMIT 1000`
	rows, err := tx.Query(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("list running sla_timers: %w", err)
	}
	defer rows.Close()

	var timers []*domain.SLATimer
	for rows.Next() {
		t := &domain.SLATimer{}
		if err := rows.Scan(
			&t.ID, &t.CreatedAt, &t.UpdatedAt, &t.CreatedBy, &t.UpdatedBy,
			&t.IsDeleted, &t.DeletedAt, &t.Version, &t.IncidentID, &t.SLAType,
			&t.TargetSeconds, &t.ScheduleID, &t.Priority, &t.TimerStatus,
			&t.ElapsedSeconds, &t.LastStartedAt, &t.StartedAt, &t.PausedAt,
			&t.MetAt, &t.BreachedAt, &t.DueAt,
			&t.LastEscalationLevel, &t.LastEscalatedAt); err != nil {
			return nil, fmt.Errorf("scan sla_timer: %w", err)
		}
		timers = append(timers, t)
	}
	return timers, nil
}
