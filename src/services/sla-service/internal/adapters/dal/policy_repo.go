// Package dal provides SLA policy and target DAL repositories.
// [traces-to: US-INC-05.1.01, US-INC-05.1.02, US-INC-05.1.03, US-INC-05.1.04]
// [traces-to: US-INC-05.1.05, US-INC-05.1.06]
package dal

import (
	"context"
	"fmt"

	"github.com/motadata/platform/pkg/cache"
	"github.com/motadata/platform/pkg/dal"
)

const (
	tableSLAPolicies = "sla_policies"
	tableSLATargets  = "sla_targets"
)

// SLAPolicyDALRepo implements ports.SLAPolicyRepository.
type SLAPolicyDALRepo struct {
	client *dal.Client
	l1     *cache.Cache
}

// NewSLAPolicyDALRepo creates a new SLAPolicyDALRepo.
func NewSLAPolicyDALRepo(client *dal.Client, l1 *cache.Cache) *SLAPolicyDALRepo {
	return &SLAPolicyDALRepo{client: client, l1: l1}
}

// Create creates a policy.
func (r *SLAPolicyDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert(tableSLAPolicies, data).WithReturning("id", "name", "schedule_type", "business_hours_id", "is_default", "is_active", "version", "created_at")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create policy: %w", err)
	}
	return marshalResult(result)
}

// GetByID retrieves a policy with L1 cache.
func (r *SLAPolicyDALRepo) GetByID(ctx context.Context, tenantID, policyID string) ([]byte, error) {
	if r.l1 != nil {
		if cached, ok := r.l1.Get(tenantID, tableSLAPolicies, policyID); ok {
			return cached, nil
		}
	}
	qs := dal.NewSelect(tableSLAPolicies, "id", "name", "description", "schedule_type", "business_hours_id", "is_default", "is_active", "version", "is_deleted", "created_at", "updated_at").
		Where("id", "eq", policyID).
		Where("is_deleted", "eq", false).
		WithLimit(1)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get policy: %w", err)
	}
	data, err := marshalResult(result)
	if err != nil {
		return nil, err
	}
	if r.l1 != nil && result.Total > 0 {
		_ = r.l1.Set(tenantID, tableSLAPolicies, policyID, data, cache.DefaultTTL)
	}
	return data, nil
}

// Update modifies a policy.
func (r *SLAPolicyDALRepo) Update(ctx context.Context, tenantID, policyID string, data map[string]interface{}, version int) ([]byte, error) {
	qs := dal.NewUpdate(tableSLAPolicies, data).
		Where("id", "eq", policyID).
		Where("is_deleted", "eq", false)
	if version > 0 {
		qs = qs.Where("version", "eq", version)
		data["version"] = version + 1
	}
	qs.WithReturning("id", "name", "version", "updated_at")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal update policy: %w", err)
	}
	if r.l1 != nil {
		r.l1.Delete(tenantID, tableSLAPolicies, policyID)
	}
	return marshalResult(result)
}

// Delete soft-deletes a policy.
func (r *SLAPolicyDALRepo) Delete(ctx context.Context, tenantID, policyID string) ([]byte, error) {
	qs := dal.NewSoftDelete(tableSLAPolicies).Where("id", "eq", policyID)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal delete policy: %w", err)
	}
	if r.l1 != nil {
		r.l1.Delete(tenantID, tableSLAPolicies, policyID)
	}
	return marshalResult(result)
}

// List returns paginated policies.
func (r *SLAPolicyDALRepo) List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	qs := dal.NewSelect(tableSLAPolicies, "id", "name", "schedule_type", "is_default", "is_active", "version", "created_at").
		Where("is_deleted", "eq", false).
		OrderByDesc("created_at").
		Page(page, pageSize)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list policies: %w", err)
	}
	return marshalResult(result)
}

// GetDefault retrieves the default policy.
func (r *SLAPolicyDALRepo) GetDefault(ctx context.Context, tenantID string) ([]byte, error) {
	qs := dal.NewSelect(tableSLAPolicies, "id", "name", "schedule_type", "business_hours_id", "is_active", "version").
		Where("is_default", "eq", true).
		Where("is_deleted", "eq", false).
		WithLimit(1)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get default policy: %w", err)
	}
	return marshalResult(result)
}

// GetByName retrieves a policy by name.
func (r *SLAPolicyDALRepo) GetByName(ctx context.Context, tenantID, name string) ([]byte, error) {
	qs := dal.NewSelect(tableSLAPolicies, "id").
		Where("name", "eq", name).
		Where("is_deleted", "eq", false).
		WithLimit(1)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get policy by name: %w", err)
	}
	return marshalResult(result)
}

// GetByBusinessHoursID retrieves policies using a specific business hours schedule.
func (r *SLAPolicyDALRepo) GetByBusinessHoursID(ctx context.Context, tenantID, bhID string) ([]byte, error) {
	qs := dal.NewSelect(tableSLAPolicies, "id").
		Where("business_hours_id", "eq", bhID).
		Where("is_deleted", "eq", false).
		WithLimit(1)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get policy by bh_id: %w", err)
	}
	return marshalResult(result)
}

// SLATargetDALRepo implements ports.SLATargetRepository.
type SLATargetDALRepo struct {
	client *dal.Client
}

// NewSLATargetDALRepo creates a new SLATargetDALRepo.
func NewSLATargetDALRepo(client *dal.Client) *SLATargetDALRepo {
	return &SLATargetDALRepo{client: client}
}

// Create creates a target.
func (r *SLATargetDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert(tableSLATargets, data).WithReturning("id", "policy_id", "priority", "response_time_minutes", "resolution_time_minutes", "warning_threshold_pct", "critical_threshold_pct", "version")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create target: %w", err)
	}
	return marshalResult(result)
}

// GetByID retrieves a target.
func (r *SLATargetDALRepo) GetByID(ctx context.Context, tenantID, targetID string) ([]byte, error) {
	qs := dal.NewSelect(tableSLATargets, "id", "policy_id", "priority", "response_time_minutes", "resolution_time_minutes", "warning_threshold_pct", "critical_threshold_pct", "version").
		Where("id", "eq", targetID).
		Where("is_deleted", "eq", false).
		WithLimit(1)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get target: %w", err)
	}
	return marshalResult(result)
}

// Update modifies a target.
func (r *SLATargetDALRepo) Update(ctx context.Context, tenantID, targetID string, data map[string]interface{}, version int) ([]byte, error) {
	qs := dal.NewUpdate(tableSLATargets, data).
		Where("id", "eq", targetID).
		Where("is_deleted", "eq", false)
	if version > 0 {
		qs = qs.Where("version", "eq", version)
		data["version"] = version + 1
	}
	qs.WithReturning("id", "policy_id", "priority", "version")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal update target: %w", err)
	}
	return marshalResult(result)
}

// Delete soft-deletes a target.
func (r *SLATargetDALRepo) Delete(ctx context.Context, tenantID, targetID string) ([]byte, error) {
	qs := dal.NewSoftDelete(tableSLATargets).Where("id", "eq", targetID)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal delete target: %w", err)
	}
	return marshalResult(result)
}

// ListByPolicy returns all targets for a policy.
func (r *SLATargetDALRepo) ListByPolicy(ctx context.Context, tenantID, policyID string) ([]byte, error) {
	qs := dal.NewSelect(tableSLATargets, "id", "policy_id", "priority", "response_time_minutes", "resolution_time_minutes", "warning_threshold_pct", "critical_threshold_pct", "version").
		Where("policy_id", "eq", policyID).
		Where("is_deleted", "eq", false).
		OrderByAsc("priority").
		WithLimit(10)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list targets: %w", err)
	}
	return marshalResult(result)
}

// GetByPolicyAndPriority retrieves a target for a given policy and priority.
func (r *SLATargetDALRepo) GetByPolicyAndPriority(ctx context.Context, tenantID, policyID, priority string) ([]byte, error) {
	qs := dal.NewSelect(tableSLATargets, "id", "version").
		Where("policy_id", "eq", policyID).
		Where("priority", "eq", priority).
		Where("is_deleted", "eq", false).
		WithLimit(1)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get target by policy+priority: %w", err)
	}
	return marshalResult(result)
}
