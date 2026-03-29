// Package ports defines repository interfaces for the SLA service.
// [traces-to: US-INC-05.0.01, US-INC-05.0.02, US-INC-05.0.03, US-INC-05.0.04]
// [traces-to: US-INC-05.0.05, US-INC-05.0.06]
// [traces-to: US-INC-05.1.01, US-INC-05.1.02, US-INC-05.1.03, US-INC-05.1.04]
// [traces-to: US-INC-05.1.05, US-INC-05.1.06]
// [traces-to: US-INC-05.3.01, US-INC-05.3.02, US-INC-05.3.03, US-INC-05.3.04]
// [traces-to: US-INC-05.3.05, US-INC-05.3.06, US-INC-05.3.07, US-INC-05.3.08]
// [traces-to: US-INC-05.3.09]
package ports

import "context"

// BusinessHoursRepository defines data access operations for business hours.
type BusinessHoursRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByID(ctx context.Context, tenantID, scheduleID string) ([]byte, error)
	Update(ctx context.Context, tenantID, scheduleID string, data map[string]interface{}, version int) ([]byte, error)
	Delete(ctx context.Context, tenantID, scheduleID string) ([]byte, error)
	List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
	GetByName(ctx context.Context, tenantID, name string) ([]byte, error)
}

// HolidayRepository defines data access operations for holidays.
type HolidayRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByID(ctx context.Context, tenantID, holidayID string) ([]byte, error)
	Delete(ctx context.Context, tenantID, holidayID string) ([]byte, error)
	ListBySchedule(ctx context.Context, tenantID, scheduleID string, page, pageSize int) ([]byte, error)
	GetByDate(ctx context.Context, tenantID, scheduleID, date string) ([]byte, error)
}

// SLAPolicyRepository defines data access operations for SLA policies.
type SLAPolicyRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByID(ctx context.Context, tenantID, policyID string) ([]byte, error)
	Update(ctx context.Context, tenantID, policyID string, data map[string]interface{}, version int) ([]byte, error)
	Delete(ctx context.Context, tenantID, policyID string) ([]byte, error)
	List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
	GetDefault(ctx context.Context, tenantID string) ([]byte, error)
	GetByName(ctx context.Context, tenantID, name string) ([]byte, error)
	GetByBusinessHoursID(ctx context.Context, tenantID, bhID string) ([]byte, error)
}

// SLATargetRepository defines data access operations for SLA targets.
type SLATargetRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByID(ctx context.Context, tenantID, targetID string) ([]byte, error)
	Update(ctx context.Context, tenantID, targetID string, data map[string]interface{}, version int) ([]byte, error)
	Delete(ctx context.Context, tenantID, targetID string) ([]byte, error)
	ListByPolicy(ctx context.Context, tenantID, policyID string) ([]byte, error)
	GetByPolicyAndPriority(ctx context.Context, tenantID, policyID, priority string) ([]byte, error)
}

// EscalationRepository defines data access operations for escalation rules.
type EscalationRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByID(ctx context.Context, tenantID, ruleID string) ([]byte, error)
	Update(ctx context.Context, tenantID, ruleID string, data map[string]interface{}, version int) ([]byte, error)
	Delete(ctx context.Context, tenantID, ruleID string) ([]byte, error)
	ListByPolicy(ctx context.Context, tenantID, policyID string, page, pageSize int) ([]byte, error)
	ListByPriority(ctx context.Context, tenantID, priority string, page, pageSize int) ([]byte, error)
}

// SLATimerRepository defines data access operations for SLA timers.
type SLATimerRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByIncident(ctx context.Context, tenantID, incidentID string) ([]byte, error)
	Update(ctx context.Context, tenantID, timerID string, data map[string]interface{}, version int) ([]byte, error)
	ListRunning(ctx context.Context, tenantID string) ([]byte, error)
}
