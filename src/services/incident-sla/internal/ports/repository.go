// Package ports defines interfaces for incident-sla adapters.
// [traces-to: US-INC-05.0.01, US-INC-05.1.01, US-INC-05.2.01, US-INC-05.3.01]
package ports

import (
	"context"

	"github.com/motadata/platform/services/incident-sla/internal/domain"
)

// BusinessHoursRepository defines data access for business hours schedules via DAL.
type BusinessHoursRepository interface {
	Create(ctx context.Context, schedule *domain.BusinessHoursSchedule) error
	GetByID(ctx context.Context, id string) (*domain.BusinessHoursSchedule, error)
	Update(ctx context.Context, schedule *domain.BusinessHoursSchedule) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]domain.BusinessHoursSchedule, error)
	AddHoliday(ctx context.Context, holiday *domain.Holiday) error
	RemoveHoliday(ctx context.Context, id string) error
	ListHolidays(ctx context.Context, scheduleID string) ([]domain.Holiday, error)
}

// SLATargetRepository defines data access for SLA targets via DAL.
type SLATargetRepository interface {
	Create(ctx context.Context, target *domain.SLATarget) error
	GetByID(ctx context.Context, id string) (*domain.SLATarget, error)
	GetByPriority(ctx context.Context, priority domain.Priority) (*domain.SLATarget, error)
	Update(ctx context.Context, target *domain.SLATarget) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]domain.SLATarget, error)
}

// SLATimerRepository defines data access for SLA timers via DAL.
type SLATimerRepository interface {
	Create(ctx context.Context, timer *domain.SLATimer) error
	GetByID(ctx context.Context, id string) (*domain.SLATimer, error)
	Update(ctx context.Context, timer *domain.SLATimer) error
	GetByIncident(ctx context.Context, incidentID string) ([]domain.SLATimer, error)
	ListRunning(ctx context.Context) ([]domain.SLATimer, error)
}

// EscalationRuleRepository defines data access for escalation rules via DAL.
type EscalationRuleRepository interface {
	Create(ctx context.Context, rule *domain.EscalationRule) error
	GetByID(ctx context.Context, id string) (*domain.EscalationRule, error)
	Update(ctx context.Context, rule *domain.EscalationRule) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]domain.EscalationRule, error)
	GetByPriority(ctx context.Context, priority domain.Priority) (*domain.EscalationRule, error)
	AddLevel(ctx context.Context, level *domain.EscalationLevel) error
	UpdateLevel(ctx context.Context, level *domain.EscalationLevel) error
	DeleteLevel(ctx context.Context, id string) error
	ListLevels(ctx context.Context, ruleID string) ([]domain.EscalationLevel, error)
}

// EscalationExecRepository records escalation executions.
type EscalationExecRepository interface {
	Record(ctx context.Context, exec *domain.EscalationExecution) error
	HasExecuted(ctx context.Context, ruleID, levelID, incidentID string) (bool, error)
}

// IncidentCoreClient provides NATS RPC access to incident-core.
type IncidentCoreClient interface {
	GetIncident(ctx context.Context, incidentID string) (map[string]interface{}, error)
	UpdateIncident(ctx context.Context, incidentID string, updates map[string]interface{}) error
}
