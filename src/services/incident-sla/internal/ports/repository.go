// Package ports defines the port interfaces for incident-sla-service.
// [traces-to: US-INC-05.0.01]
// [traces-to: US-INC-05.0.02]
// [traces-to: US-INC-05.0.03]
// [traces-to: US-INC-05.1.01]
// [traces-to: US-INC-05.3.01]
package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
)

// BusinessHoursStorer defines the repository interface for BusinessHours.
type BusinessHoursStorer interface {
	Create(ctx context.Context, tx pgx.Tx, bh *domain.BusinessHours) error
	GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.BusinessHours, error)
	Update(ctx context.Context, tx pgx.Tx, bh *domain.BusinessHours) error
	SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error
	List(ctx context.Context, tx pgx.Tx, queryJSON []byte) ([]byte, error)
	ClearDefault(ctx context.Context, tx pgx.Tx) error
}

// HolidayStorer defines the repository interface for Holiday.
type HolidayStorer interface {
	Create(ctx context.Context, tx pgx.Tx, h *domain.Holiday) error
	GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.Holiday, error)
	SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error
	ListBySchedule(ctx context.Context, tx pgx.Tx, scheduleID uuid.UUID, queryJSON []byte) ([]byte, error)
	ExistsByScheduleAndDate(ctx context.Context, tx pgx.Tx, scheduleID uuid.UUID, date string) (bool, error)
}

// SLATargetStorer defines the repository interface for SLATarget (config).
type SLATargetStorer interface {
	Create(ctx context.Context, tx pgx.Tx, target *domain.SLATarget) error
	GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.SLATarget, error)
	Update(ctx context.Context, tx pgx.Tx, target *domain.SLATarget) error
	List(ctx context.Context, tx pgx.Tx, queryJSON []byte) ([]byte, error)
	GetByPriorityAndType(ctx context.Context, tx pgx.Tx, priority, slaType string) (*domain.SLATarget, error)
}

// SLATimerStorer defines the repository interface for SLATimer.
type SLATimerStorer interface {
	Create(ctx context.Context, tx pgx.Tx, timer *domain.SLATimer) error
	Update(ctx context.Context, tx pgx.Tx, timer *domain.SLATimer) error
	GetByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, slaType string) (*domain.SLATimer, error)
	ListRunning(ctx context.Context, tx pgx.Tx) ([]*domain.SLATimer, error)
}

// EscalationRuleStorer defines the repository interface for EscalationRule.
type EscalationRuleStorer interface {
	Create(ctx context.Context, tx pgx.Tx, rule *domain.EscalationRule) error
	GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.EscalationRule, error)
	Update(ctx context.Context, tx pgx.Tx, rule *domain.EscalationRule) error
	SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error
	List(ctx context.Context, tx pgx.Tx, queryJSON []byte) ([]byte, error)
}

// EscalationLevelStorer defines the repository interface for EscalationLevel.
type EscalationLevelStorer interface {
	Create(ctx context.Context, tx pgx.Tx, level *domain.EscalationLevel) error
	ListByRuleID(ctx context.Context, tx pgx.Tx, ruleID uuid.UUID) ([]*domain.EscalationLevel, error)
	DeleteByRuleID(ctx context.Context, tx pgx.Tx, ruleID uuid.UUID) error
}

// EscalationActionStorer defines the repository interface for EscalationAction.
type EscalationActionStorer interface {
	Create(ctx context.Context, tx pgx.Tx, action *domain.EscalationAction) error
	ListByLevelID(ctx context.Context, tx pgx.Tx, levelID uuid.UUID) ([]*domain.EscalationAction, error)
	DeleteByLevelID(ctx context.Context, tx pgx.Tx, levelID uuid.UUID) error
}
