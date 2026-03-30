// Package dal provides escalation and timer DAL repositories.
// [traces-to: US-INC-05.3.01, US-INC-05.3.02, US-INC-05.3.03, US-INC-05.3.04]
// [traces-to: US-INC-05.3.05, US-INC-05.3.06, US-INC-05.3.07, US-INC-05.3.08]
// [traces-to: US-INC-05.3.09]
package dal

import (
	"context"
	"fmt"

	"github.com/motadata/platform/pkg/cache"
	"github.com/motadata/platform/pkg/dal"
)

const (
	tableEscalationRules = "escalation_rules"
	tableSLATimers       = "sla_timers"
)

// EscalationDALRepo implements ports.EscalationRepository.
type EscalationDALRepo struct {
	client *dal.Client
	l1     *cache.Cache
}

// NewEscalationDALRepo creates a new EscalationDALRepo.
func NewEscalationDALRepo(client *dal.Client, l1 *cache.Cache) *EscalationDALRepo {
	return &EscalationDALRepo{client: client, l1: l1}
}

// Create creates a rule.
func (r *EscalationDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert(tableEscalationRules, data).
		WithReturning("id", "policy_id", "priority", "name", "sort_order", "is_active", "version", "created_at")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create escalation rule: %w", err)
	}
	return marshalResult(result)
}

// GetByID retrieves a rule with L1 cache.
func (r *EscalationDALRepo) GetByID(ctx context.Context, tenantID, ruleID string) ([]byte, error) {
	if r.l1 != nil {
		if cached, ok := r.l1.Get(tenantID, tableEscalationRules, ruleID); ok {
			return cached, nil
		}
	}
	qs := dal.NewSelect(tableEscalationRules,
		"id", "policy_id", "priority", "name", "levels", "sort_order", "is_active", "version", "is_deleted", "created_at", "updated_at").
		Where("id", "eq", ruleID).
		Where("is_deleted", "eq", false).
		WithLimit(1)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get escalation rule: %w", err)
	}
	data, err := marshalResult(result)
	if err != nil {
		return nil, err
	}
	if r.l1 != nil && result.Total > 0 {
		_ = r.l1.Set(tenantID, tableEscalationRules, ruleID, data, cache.DefaultTTL)
	}
	return data, nil
}

// Update modifies a rule.
func (r *EscalationDALRepo) Update(ctx context.Context, tenantID, ruleID string, data map[string]interface{}, version int) ([]byte, error) {
	qs := dal.NewUpdate(tableEscalationRules, data).
		Where("id", "eq", ruleID).
		Where("is_deleted", "eq", false)
	if version > 0 {
		qs = qs.Where("version", "eq", version)
		data["version"] = version + 1
	}
	qs.WithReturning("id", "name", "version", "updated_at")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal update escalation rule: %w", err)
	}
	if r.l1 != nil {
		r.l1.Delete(tenantID, tableEscalationRules, ruleID)
	}
	return marshalResult(result)
}

// Delete soft-deletes a rule.
func (r *EscalationDALRepo) Delete(ctx context.Context, tenantID, ruleID string) ([]byte, error) {
	qs := dal.NewSoftDelete(tableEscalationRules).Where("id", "eq", ruleID)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal delete escalation rule: %w", err)
	}
	if r.l1 != nil {
		r.l1.Delete(tenantID, tableEscalationRules, ruleID)
	}
	return marshalResult(result)
}

// ListByPolicy returns rules for a policy sorted by sort_order.
func (r *EscalationDALRepo) ListByPolicy(ctx context.Context, tenantID, policyID string, page, pageSize int) ([]byte, error) {
	qs := dal.NewSelect(tableEscalationRules,
		"id", "policy_id", "priority", "name", "levels", "sort_order", "is_active", "version", "created_at").
		Where("policy_id", "eq", policyID).
		Where("is_deleted", "eq", false).
		OrderByAsc("sort_order").
		Page(page, pageSize)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list escalation rules by policy: %w", err)
	}
	return marshalResult(result)
}

// ListByPriority returns rules for a priority sorted by sort_order.
func (r *EscalationDALRepo) ListByPriority(ctx context.Context, tenantID, priority string, page, pageSize int) ([]byte, error) {
	qs := dal.NewSelect(tableEscalationRules,
		"id", "policy_id", "priority", "name", "sort_order", "is_active", "version", "created_at").
		Where("priority", "eq", priority).
		Where("is_deleted", "eq", false).
		OrderByAsc("sort_order").
		Page(page, pageSize)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list escalation rules by priority: %w", err)
	}
	return marshalResult(result)
}

// SLATimerDALRepo implements ports.SLATimerRepository.
type SLATimerDALRepo struct {
	client *dal.Client
}

// NewSLATimerDALRepo creates a new SLATimerDALRepo.
func NewSLATimerDALRepo(client *dal.Client) *SLATimerDALRepo {
	return &SLATimerDALRepo{client: client}
}

// Create creates a timer.
func (r *SLATimerDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert(tableSLATimers, data).WithReturning("id", "incident_id", "target_id", "state", "version")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create timer: %w", err)
	}
	return marshalResult(result)
}

// GetByIncident retrieves timers for an incident.
func (r *SLATimerDALRepo) GetByIncident(ctx context.Context, tenantID, incidentID string) ([]byte, error) {
	qs := dal.NewSelect(tableSLATimers,
		"id", "incident_id", "target_id", "timer_type", "state", "elapsed_minutes", "target_minutes", "version").
		Where("incident_id", "eq", incidentID).
		WithLimit(10)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get timers by incident: %w", err)
	}
	return marshalResult(result)
}

// Update modifies a timer.
func (r *SLATimerDALRepo) Update(ctx context.Context, tenantID, timerID string, data map[string]interface{}, version int) ([]byte, error) {
	qs := dal.NewUpdate(tableSLATimers, data).Where("id", "eq", timerID)
	if version > 0 {
		qs = qs.Where("version", "eq", version)
		data["version"] = version + 1
	}
	qs.WithReturning("id", "state", "version")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal update timer: %w", err)
	}
	return marshalResult(result)
}

// ListRunning returns running timers.
func (r *SLATimerDALRepo) ListRunning(ctx context.Context, tenantID string) ([]byte, error) {
	qs := dal.NewSelect(tableSLATimers,
		"id", "incident_id", "target_id", "timer_type", "state", "elapsed_minutes", "target_minutes", "started_at", "version").
		Where("state", "eq", "running").
		WithLimit(100)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list running timers: %w", err)
	}
	return marshalResult(result)
}
