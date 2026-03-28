// Package dal implements repository interfaces using the DAL NATS client.
// [traces-to: US-INC-05.0.01, US-INC-05.1.01, US-INC-05.2.01, US-INC-05.3.01]
package dal

import (
	"context"
	"fmt"

	dalclient "github.com/motadata/platform/pkg/dal"
	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
)

func getString(result *dalclient.Result, colIdx, rowIdx int) string {
	if colIdx < len(result.Data) && rowIdx < len(result.Data[colIdx]) {
		if v, ok := result.Data[colIdx][rowIdx].(string); ok { return v }
	}
	return ""
}

// BusinessHoursRepo implements ports.BusinessHoursRepository.
type BusinessHoursRepo struct{ dal *dalclient.Client }
func NewBusinessHoursRepo(dal *dalclient.Client) *BusinessHoursRepo { return &BusinessHoursRepo{dal: dal} }

func (r *BusinessHoursRepo) Create(ctx context.Context, s *domain.BusinessHoursSchedule) error {
	qs := dalclient.QueryStruct{Operation: "insert", Table: "business_hours_schedules", Values: map[string]interface{}{
		"id": s.ID, "tenant_id": s.TenantID, "name": s.Name, "timezone": s.Timezone, "version": s.Version, "created_at": s.CreatedAt, "updated_at": s.UpdatedAt}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *BusinessHoursRepo) GetByID(ctx context.Context, id string) (*domain.BusinessHoursSchedule, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "business_hours_schedules",
		Columns: []interface{}{"id", "tenant_id", "name", "timezone", "version"},
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}}}, Limit: 1}
	result, err := r.dal.Query(ctx, qs)
	if err != nil { return nil, err }
	if result.Total == 0 { return nil, apperrors.NewNotFound("schedule", id) }
	return &domain.BusinessHoursSchedule{ID: getString(result, 0, 0), TenantID: getString(result, 1, 0), Name: getString(result, 2, 0), Timezone: getString(result, 3, 0)}, nil
}

func (r *BusinessHoursRepo) Update(ctx context.Context, s *domain.BusinessHoursSchedule) error {
	qs := dalclient.QueryStruct{Operation: "update", Table: "business_hours_schedules",
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: s.ID}}},
		Values: map[string]interface{}{"name": s.Name, "timezone": s.Timezone, "version": s.Version, "updated_at": s.UpdatedAt}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *BusinessHoursRepo) Delete(ctx context.Context, id string) error {
	qs := dalclient.QueryStruct{Operation: "delete", Table: "business_hours_schedules",
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}}}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *BusinessHoursRepo) List(ctx context.Context) ([]domain.BusinessHoursSchedule, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "business_hours_schedules",
		Columns: []interface{}{"id", "tenant_id", "name", "timezone"}, Limit: 100}
	result, err := r.dal.Query(ctx, qs)
	if err != nil { return nil, err }
	items := make([]domain.BusinessHoursSchedule, 0)
	if result.Total > 0 && len(result.Data) > 0 && len(result.Data[0]) > 0 {
		for i := range result.Data[0] {
			items = append(items, domain.BusinessHoursSchedule{ID: getString(result, 0, i), Name: getString(result, 2, i), Timezone: getString(result, 3, i)})
		}
	}
	return items, nil
}

func (r *BusinessHoursRepo) AddHoliday(ctx context.Context, h *domain.Holiday) error {
	qs := dalclient.QueryStruct{Operation: "insert", Table: "holidays", Values: map[string]interface{}{
		"id": h.ID, "tenant_id": h.TenantID, "schedule_id": h.ScheduleID, "name": h.Name, "date": h.Date}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *BusinessHoursRepo) RemoveHoliday(ctx context.Context, id string) error {
	qs := dalclient.QueryStruct{Operation: "delete", Table: "holidays",
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}}}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *BusinessHoursRepo) ListHolidays(ctx context.Context, scheduleID string) ([]domain.Holiday, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "holidays",
		Columns: []interface{}{"id", "tenant_id", "schedule_id", "name", "date"},
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "schedule_id", Op: "eq", Value: scheduleID}}}, Limit: 500}
	result, err := r.dal.Query(ctx, qs)
	if err != nil { return nil, err }
	holidays := make([]domain.Holiday, 0)
	if result.Total > 0 && len(result.Data) > 0 && len(result.Data[0]) > 0 {
		for i := range result.Data[0] { holidays = append(holidays, domain.Holiday{ID: getString(result, 0, i), Name: getString(result, 3, i)}) }
	}
	return holidays, nil
}

// SLATargetRepo implements ports.SLATargetRepository.
type SLATargetRepo struct{ dal *dalclient.Client }
func NewSLATargetRepo(dal *dalclient.Client) *SLATargetRepo { return &SLATargetRepo{dal: dal} }

func (r *SLATargetRepo) Create(ctx context.Context, t *domain.SLATarget) error {
	qs := dalclient.QueryStruct{Operation: "insert", Table: "sla_targets", Values: map[string]interface{}{
		"id": t.ID, "tenant_id": t.TenantID, "priority": string(t.Priority),
		"response_time_minutes": t.ResponseTimeMinutes, "resolution_time_minutes": t.ResolutionTimeMinutes,
		"calculation_mode": string(t.CalculationMode), "schedule_id": t.ScheduleID,
		"version": t.Version, "created_at": t.CreatedAt, "updated_at": t.UpdatedAt}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *SLATargetRepo) GetByID(ctx context.Context, id string) (*domain.SLATarget, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "sla_targets",
		Columns: []interface{}{"id", "tenant_id", "priority", "response_time_minutes", "resolution_time_minutes", "calculation_mode", "schedule_id"},
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}}}, Limit: 1}
	result, err := r.dal.Query(ctx, qs)
	if err != nil { return nil, err }
	if result.Total == 0 { return nil, apperrors.NewNotFound("sla_target", id) }
	return &domain.SLATarget{ID: getString(result, 0, 0), Priority: domain.Priority(getString(result, 2, 0))}, nil
}

func (r *SLATargetRepo) GetByPriority(ctx context.Context, priority domain.Priority) (*domain.SLATarget, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "sla_targets",
		Columns: []interface{}{"id", "tenant_id", "priority", "response_time_minutes", "resolution_time_minutes", "calculation_mode", "schedule_id"},
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "priority", Op: "eq", Value: string(priority)}}}, Limit: 1}
	result, err := r.dal.Query(ctx, qs)
	if err != nil { return nil, err }
	if result.Total == 0 { return nil, apperrors.NewNotFound("sla_target", string(priority)) }
	return &domain.SLATarget{ID: getString(result, 0, 0), Priority: domain.Priority(getString(result, 2, 0))}, nil
}

func (r *SLATargetRepo) Update(ctx context.Context, t *domain.SLATarget) error {
	qs := dalclient.QueryStruct{Operation: "update", Table: "sla_targets",
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: t.ID}}},
		Values: map[string]interface{}{"response_time_minutes": t.ResponseTimeMinutes, "resolution_time_minutes": t.ResolutionTimeMinutes,
			"calculation_mode": string(t.CalculationMode), "schedule_id": t.ScheduleID, "version": t.Version, "updated_at": t.UpdatedAt}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *SLATargetRepo) Delete(ctx context.Context, id string) error {
	qs := dalclient.QueryStruct{Operation: "delete", Table: "sla_targets",
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}}}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *SLATargetRepo) List(ctx context.Context) ([]domain.SLATarget, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "sla_targets",
		Columns: []interface{}{"id", "tenant_id", "priority", "response_time_minutes", "resolution_time_minutes"}, Limit: 50}
	result, err := r.dal.Query(ctx, qs)
	if err != nil { return nil, err }
	targets := make([]domain.SLATarget, 0)
	if result.Total > 0 && len(result.Data) > 0 && len(result.Data[0]) > 0 {
		for i := range result.Data[0] { targets = append(targets, domain.SLATarget{ID: getString(result, 0, i), Priority: domain.Priority(getString(result, 2, i))}) }
	}
	return targets, nil
}

// SLATimerRepo implements ports.SLATimerRepository.
type SLATimerRepo struct{ dal *dalclient.Client }
func NewSLATimerRepo(dal *dalclient.Client) *SLATimerRepo { return &SLATimerRepo{dal: dal} }

func (r *SLATimerRepo) Create(ctx context.Context, t *domain.SLATimer) error {
	qs := dalclient.QueryStruct{Operation: "insert", Table: "sla_timers", Values: map[string]interface{}{
		"id": t.ID, "tenant_id": t.TenantID, "incident_id": t.IncidentID, "timer_type": string(t.TimerType),
		"target_minutes": t.TargetMinutes, "calculation_mode": string(t.CalculationMode), "schedule_id": t.ScheduleID,
		"state": string(t.State), "elapsed_minutes": t.ElapsedMinutes, "started_at": t.StartedAt,
		"last_tick_at": t.LastTickAt, "version": t.Version, "created_at": t.CreatedAt, "updated_at": t.UpdatedAt}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *SLATimerRepo) GetByID(ctx context.Context, id string) (*domain.SLATimer, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "sla_timers",
		Columns: []interface{}{"id", "tenant_id", "incident_id", "timer_type", "target_minutes", "state", "elapsed_minutes"},
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}}}, Limit: 1}
	result, err := r.dal.Query(ctx, qs)
	if err != nil { return nil, err }
	if result.Total == 0 { return nil, apperrors.NewNotFound("sla_timer", id) }
	return &domain.SLATimer{ID: getString(result, 0, 0), IncidentID: getString(result, 2, 0), TimerType: domain.TimerType(getString(result, 3, 0)), State: domain.TimerState(getString(result, 5, 0))}, nil
}

func (r *SLATimerRepo) Update(ctx context.Context, t *domain.SLATimer) error {
	qs := dalclient.QueryStruct{Operation: "update", Table: "sla_timers",
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: t.ID}}},
		Values: map[string]interface{}{"state": string(t.State), "elapsed_minutes": t.ElapsedMinutes, "paused_at": t.PausedAt,
			"breached_at": t.BreachedAt, "met_at": t.MetAt, "last_tick_at": t.LastTickAt, "version": t.Version, "updated_at": t.UpdatedAt}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *SLATimerRepo) GetByIncident(ctx context.Context, incidentID string) ([]domain.SLATimer, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "sla_timers",
		Columns: []interface{}{"id", "tenant_id", "incident_id", "timer_type", "target_minutes", "state", "elapsed_minutes", "schedule_id", "calculation_mode"},
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "incident_id", Op: "eq", Value: incidentID}}}, Limit: 10}
	result, err := r.dal.Query(ctx, qs)
	if err != nil { return nil, err }
	timers := make([]domain.SLATimer, 0)
	if result.Total > 0 && len(result.Data) > 0 && len(result.Data[0]) > 0 {
		for i := range result.Data[0] {
			timers = append(timers, domain.SLATimer{ID: getString(result, 0, i), IncidentID: getString(result, 2, i),
				TimerType: domain.TimerType(getString(result, 3, i)), State: domain.TimerState(getString(result, 5, i)), ScheduleID: getString(result, 7, i)})
		}
	}
	return timers, nil
}

func (r *SLATimerRepo) ListRunning(ctx context.Context) ([]domain.SLATimer, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "sla_timers",
		Columns: []interface{}{"id", "tenant_id", "incident_id", "timer_type", "target_minutes", "state", "elapsed_minutes", "schedule_id", "calculation_mode", "started_at"},
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "state", Op: "eq", Value: string(domain.TimerRunning)}}}, Limit: 10000}
	result, err := r.dal.Query(ctx, qs)
	if err != nil { return nil, fmt.Errorf("list running timers: %w", err) }
	timers := make([]domain.SLATimer, 0)
	if result.Total > 0 && len(result.Data) > 0 && len(result.Data[0]) > 0 {
		for i := range result.Data[0] {
			timers = append(timers, domain.SLATimer{ID: getString(result, 0, i), IncidentID: getString(result, 2, i),
				TimerType: domain.TimerType(getString(result, 3, i)), State: domain.TimerState(getString(result, 5, i)),
				ScheduleID: getString(result, 7, i), CalculationMode: domain.CalcMode(getString(result, 8, i))})
		}
	}
	return timers, nil
}

// EscalationRuleRepo implements ports.EscalationRuleRepository.
type EscalationRuleRepo struct{ dal *dalclient.Client }
func NewEscalationRuleRepo(dal *dalclient.Client) *EscalationRuleRepo { return &EscalationRuleRepo{dal: dal} }

func (r *EscalationRuleRepo) Create(ctx context.Context, rule *domain.EscalationRule) error {
	qs := dalclient.QueryStruct{Operation: "insert", Table: "escalation_rules", Values: map[string]interface{}{
		"id": rule.ID, "tenant_id": rule.TenantID, "priority": string(rule.Priority), "name": rule.Name,
		"is_active": rule.IsActive, "version": rule.Version, "created_at": rule.CreatedAt, "updated_at": rule.UpdatedAt}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *EscalationRuleRepo) GetByID(ctx context.Context, id string) (*domain.EscalationRule, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "escalation_rules",
		Columns: []interface{}{"id", "tenant_id", "priority", "name", "is_active", "version"},
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}}}, Limit: 1}
	result, err := r.dal.Query(ctx, qs)
	if err != nil { return nil, err }
	if result.Total == 0 { return nil, apperrors.NewNotFound("escalation_rule", id) }
	return &domain.EscalationRule{ID: getString(result, 0, 0), TenantID: getString(result, 1, 0), Name: getString(result, 3, 0)}, nil
}

func (r *EscalationRuleRepo) Update(ctx context.Context, rule *domain.EscalationRule) error {
	qs := dalclient.QueryStruct{Operation: "update", Table: "escalation_rules",
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: rule.ID}}},
		Values: map[string]interface{}{"name": rule.Name, "is_active": rule.IsActive, "version": rule.Version, "updated_at": rule.UpdatedAt}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *EscalationRuleRepo) Delete(ctx context.Context, id string) error {
	qs := dalclient.QueryStruct{Operation: "delete", Table: "escalation_rules",
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}}}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *EscalationRuleRepo) List(ctx context.Context) ([]domain.EscalationRule, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "escalation_rules",
		Columns: []interface{}{"id", "tenant_id", "priority", "name", "is_active"}, Limit: 100}
	result, err := r.dal.Query(ctx, qs)
	if err != nil { return nil, err }
	rules := make([]domain.EscalationRule, 0)
	if result.Total > 0 && len(result.Data) > 0 && len(result.Data[0]) > 0 {
		for i := range result.Data[0] { rules = append(rules, domain.EscalationRule{ID: getString(result, 0, i), Name: getString(result, 3, i)}) }
	}
	return rules, nil
}

func (r *EscalationRuleRepo) GetByPriority(ctx context.Context, priority domain.Priority) (*domain.EscalationRule, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "escalation_rules",
		Columns: []interface{}{"id", "tenant_id", "priority", "name", "is_active"},
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "priority", Op: "eq", Value: string(priority)}, {Field: "is_active", Op: "eq", Value: true}}}, Limit: 1}
	result, err := r.dal.Query(ctx, qs)
	if err != nil { return nil, err }
	if result.Total == 0 { return nil, apperrors.NewNotFound("escalation_rule", string(priority)) }
	return &domain.EscalationRule{ID: getString(result, 0, 0), TenantID: getString(result, 1, 0), Name: getString(result, 3, 0)}, nil
}

func (r *EscalationRuleRepo) AddLevel(ctx context.Context, level *domain.EscalationLevel) error {
	qs := dalclient.QueryStruct{Operation: "insert", Table: "escalation_levels", Values: map[string]interface{}{
		"id": level.ID, "rule_id": level.RuleID, "level_number": level.LevelNumber,
		"threshold_type": string(level.ThresholdType), "threshold_value": level.ThresholdValue}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *EscalationRuleRepo) UpdateLevel(ctx context.Context, level *domain.EscalationLevel) error {
	qs := dalclient.QueryStruct{Operation: "update", Table: "escalation_levels",
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: level.ID}}},
		Values: map[string]interface{}{"level_number": level.LevelNumber, "threshold_type": string(level.ThresholdType), "threshold_value": level.ThresholdValue}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *EscalationRuleRepo) DeleteLevel(ctx context.Context, id string) error {
	qs := dalclient.QueryStruct{Operation: "delete", Table: "escalation_levels",
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}}}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *EscalationRuleRepo) ListLevels(ctx context.Context, ruleID string) ([]domain.EscalationLevel, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "escalation_levels",
		Columns: []interface{}{"id", "rule_id", "level_number", "threshold_type", "threshold_value"},
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "rule_id", Op: "eq", Value: ruleID}}},
		OrderBy: []dalclient.OrderSpec{{Field: "level_number"}}, Limit: 50}
	result, err := r.dal.Query(ctx, qs)
	if err != nil { return nil, err }
	levels := make([]domain.EscalationLevel, 0)
	if result.Total > 0 && len(result.Data) > 0 && len(result.Data[0]) > 0 {
		for i := range result.Data[0] {
			levels = append(levels, domain.EscalationLevel{ID: getString(result, 0, i), RuleID: getString(result, 1, i), ThresholdType: domain.ThresholdType(getString(result, 3, i))})
		}
	}
	return levels, nil
}

// EscalationExecRepo implements ports.EscalationExecRepository.
type EscalationExecRepo struct{ dal *dalclient.Client }
func NewEscalationExecRepo(dal *dalclient.Client) *EscalationExecRepo { return &EscalationExecRepo{dal: dal} }

func (r *EscalationExecRepo) Record(ctx context.Context, exec *domain.EscalationExecution) error {
	qs := dalclient.QueryStruct{Operation: "insert", Table: "escalation_executions", Values: map[string]interface{}{
		"id": exec.ID, "tenant_id": exec.TenantID, "rule_id": exec.RuleID, "level_id": exec.LevelID, "incident_id": exec.IncidentID, "executed_at": exec.ExecutedAt}}
	_, err := r.dal.Mutate(ctx, qs); return err
}

func (r *EscalationExecRepo) HasExecuted(ctx context.Context, ruleID, levelID, incidentID string) (bool, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "escalation_executions", Columns: []interface{}{"id"},
		Where: &dalclient.WhereClause{And: []dalclient.Condition{
			{Field: "rule_id", Op: "eq", Value: ruleID}, {Field: "level_id", Op: "eq", Value: levelID}, {Field: "incident_id", Op: "eq", Value: incidentID}}}, Limit: 1}
	result, err := r.dal.Query(ctx, qs)
	if err != nil { return false, err }
	return result.Total > 0, nil
}
