// Package application provides SLA policy management.
// [traces-to: US-INC-05.1.01, US-INC-05.1.02, US-INC-05.1.03, US-INC-05.1.04]
// [traces-to: US-INC-05.1.05, US-INC-05.1.06]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/pkg/errors"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/sla-service/internal/domain"
	"github.com/motadata/platform/services/sla-service/internal/ports"
)

// SLAPolicyService handles SLA policy CRUD and target management.
type SLAPolicyService struct {
	policyRepo ports.SLAPolicyRepository
	targetRepo ports.SLATargetRepository
	pub        ports.EventPublisher
}

// NewSLAPolicyService creates a new SLAPolicyService.
func NewSLAPolicyService(
	policyRepo ports.SLAPolicyRepository,
	targetRepo ports.SLATargetRepository,
	pub ports.EventPublisher,
) *SLAPolicyService {
	return &SLAPolicyService{
		policyRepo: policyRepo,
		targetRepo: targetRepo,
		pub:        pub,
	}
}

// CreatePolicy creates a new SLA policy.
func (s *SLAPolicyService) CreatePolicy(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	name, _ := data["name"].(string)
	schedType, _ := data["schedule_type"].(string)
	bhID, _ := data["business_hours_id"].(string)
	isDefault, _ := data["is_default"].(bool)

	policy := &domain.SLAPolicy{
		Name:            name,
		ScheduleType:    schedType,
		BusinessHoursID: bhID,
		IsDefault:       isDefault,
	}
	if err := policy.Validate(); err != nil {
		return nil, errors.ErrValidation.WithMessage(err.Error())
	}

	// Check name uniqueness
	existing, _ := s.policyRepo.GetByName(ctx, tenantID, name)
	if existing != nil && len(existing) > 0 {
		return nil, domain.ErrDuplicateName
	}

	// Check default uniqueness if setting as default
	if isDefault {
		defResult, _ := s.policyRepo.GetDefault(ctx, tenantID)
		if defResult != nil && len(defResult) > 0 {
			var res dal.Result
			if err := msgpack.Unmarshal(defResult, &res); err == nil && res.Total > 0 {
				return nil, domain.ErrDefaultPolicyExists
			}
		}
	}

	now := time.Now().UTC()
	id := uuid.New().String()
	insertData := map[string]interface{}{
		"id":                id,
		"tenant_id":         tenantID,
		"name":              name,
		"description":       data["description"],
		"schedule_type":     schedType,
		"business_hours_id": bhID,
		"is_default":        isDefault,
		"is_active":         true,
		"version":           1,
		"is_deleted":        false,
		"created_at":        now.Format(time.RFC3339),
		"updated_at":        now.Format(time.RFC3339),
	}

	result, err := s.policyRepo.Create(ctx, tenantID, insertData)
	if err != nil {
		return nil, fmt.Errorf("create policy: %w", err)
	}

	subject := natspkg.BuildEventSubject(tenantID, "sla", "sla_policy", "created")
	_ = s.pub.PublishEvent(ctx, subject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "sla.sla_policy.created",
		TenantID:  tenantID,
		Timestamp: now.Format(time.RFC3339),
		Payload:   domain.SLAPolicyCreatedEvent{PolicyID: id, TenantID: tenantID, Name: name},
	})

	return result, nil
}

// GetPolicy retrieves a policy by ID.
func (s *SLAPolicyService) GetPolicy(ctx context.Context, tenantID, policyID string) ([]byte, error) {
	result, err := s.policyRepo.GetByID(ctx, tenantID, policyID)
	if err != nil {
		return nil, fmt.Errorf("get policy: %w", err)
	}
	if result == nil || len(result) == 0 {
		return nil, domain.ErrPolicyNotFound
	}
	return result, nil
}

// UpdatePolicy modifies an SLA policy.
func (s *SLAPolicyService) UpdatePolicy(ctx context.Context, tenantID, policyID string, data map[string]interface{}, version int) ([]byte, error) {
	_, err := s.GetPolicy(ctx, tenantID, policyID)
	if err != nil {
		return nil, err
	}

	data["updated_at"] = time.Now().UTC().Format(time.RFC3339)

	result, err := s.policyRepo.Update(ctx, tenantID, policyID, data, version)
	if err != nil {
		return nil, fmt.Errorf("update policy: %w", err)
	}

	subject := natspkg.BuildEventSubject(tenantID, "sla", "sla_policy", "updated")
	_ = s.pub.PublishEvent(ctx, subject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "sla.sla_policy.updated",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   domain.SLAPolicyUpdatedEvent{PolicyID: policyID, TenantID: tenantID},
	})

	return result, nil
}

// DeletePolicy soft-deletes a policy.
func (s *SLAPolicyService) DeletePolicy(ctx context.Context, tenantID, policyID string) error {
	_, err := s.policyRepo.Delete(ctx, tenantID, policyID)
	return err
}

// ListPolicies returns paginated policies.
func (s *SLAPolicyService) ListPolicies(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	return s.policyRepo.List(ctx, tenantID, page, pageSize)
}

// GetDefault retrieves the default SLA policy.
func (s *SLAPolicyService) GetDefault(ctx context.Context, tenantID string) ([]byte, error) {
	return s.policyRepo.GetDefault(ctx, tenantID)
}

// SetTarget creates or updates an SLA target for a policy and priority.
func (s *SLAPolicyService) SetTarget(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	policyID, _ := data["policy_id"].(string)
	priority, _ := data["priority"].(string)
	responseMin := toInt(data["response_time_minutes"])
	resolutionMin := toInt(data["resolution_time_minutes"])
	warningPct := toInt(data["warning_threshold_pct"])
	criticalPct := toInt(data["critical_threshold_pct"])

	if warningPct == 0 {
		warningPct = domain.DefaultWarningPct
	}
	if criticalPct == 0 {
		criticalPct = domain.DefaultCriticalPct
	}

	target := &domain.SLATarget{
		PolicyID:              policyID,
		Priority:              priority,
		ResponseTimeMinutes:   responseMin,
		ResolutionTimeMinutes: resolutionMin,
		WarningThresholdPct:   warningPct,
		CriticalThresholdPct:  criticalPct,
	}
	if err := target.Validate(); err != nil {
		return nil, errors.ErrValidation.WithMessage(err.Error())
	}

	// Check if target already exists for this policy+priority (upsert)
	existing, _ := s.targetRepo.GetByPolicyAndPriority(ctx, tenantID, policyID, priority)
	if existing != nil && len(existing) > 0 {
		var res dal.Result
		if err := msgpack.Unmarshal(existing, &res); err == nil && res.Total > 0 {
			// Get existing target ID from result
			if len(res.Rows) > 0 && len(res.Rows[0]) > 0 {
				existingID, _ := res.Rows[0][0].(string)
				if existingID != "" {
					updateData := map[string]interface{}{
						"response_time_minutes":   responseMin,
						"resolution_time_minutes": resolutionMin,
						"warning_threshold_pct":   warningPct,
						"critical_threshold_pct":  criticalPct,
					}
					return s.targetRepo.Update(ctx, tenantID, existingID, updateData, 0)
				}
			}
		}
	}

	id := uuid.New().String()
	insertData := map[string]interface{}{
		"id":                      id,
		"tenant_id":               tenantID,
		"policy_id":               policyID,
		"priority":                priority,
		"response_time_minutes":   responseMin,
		"resolution_time_minutes": resolutionMin,
		"warning_threshold_pct":   warningPct,
		"critical_threshold_pct":  criticalPct,
		"version":                 1,
		"is_deleted":              false,
	}

	result, err := s.targetRepo.Create(ctx, tenantID, insertData)
	if err != nil {
		return nil, fmt.Errorf("set target: %w", err)
	}

	subject := natspkg.BuildEventSubject(tenantID, "sla", "sla_target", "set")
	_ = s.pub.PublishEvent(ctx, subject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "sla.sla_target.set",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   domain.SLATargetSetEvent{TargetID: id, PolicyID: policyID, Priority: priority, TenantID: tenantID},
	})

	return result, nil
}

// GetTargetsSummary returns all targets for a policy.
func (s *SLAPolicyService) GetTargetsSummary(ctx context.Context, tenantID, policyID string) ([]byte, error) {
	return s.targetRepo.ListByPolicy(ctx, tenantID, policyID)
}

func toInt(v interface{}) int {
	switch n := v.(type) {
	case int:
		return n
	case int8:
		return int(n)
	case int16:
		return int(n)
	case int32:
		return int(n)
	case int64:
		return int(n)
	case uint8:
		return int(n)
	case uint16:
		return int(n)
	case uint32:
		return int(n)
	case uint64:
		return int(n)
	case float64:
		return int(n)
	case float32:
		return int(n)
	default:
		return 0
	}
}
