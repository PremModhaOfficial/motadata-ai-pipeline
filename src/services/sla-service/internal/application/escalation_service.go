// Package application provides escalation rule management.
// [traces-to: US-INC-05.3.01, US-INC-05.3.02, US-INC-05.3.03, US-INC-05.3.04]
// [traces-to: US-INC-05.3.05, US-INC-05.3.06, US-INC-05.3.07, US-INC-05.3.08]
// [traces-to: US-INC-05.3.09]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/errors"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/sla-service/internal/domain"
	"github.com/motadata/platform/services/sla-service/internal/ports"
)

// EscalationService handles escalation rule operations.
type EscalationService struct {
	repo ports.EscalationRepository
	pub  ports.EventPublisher
}

// NewEscalationService creates a new EscalationService.
func NewEscalationService(repo ports.EscalationRepository, pub ports.EventPublisher) *EscalationService {
	return &EscalationService{repo: repo, pub: pub}
}

// Create creates an escalation rule.
func (s *EscalationService) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	rule, err := decodeRuleFromMap(data)
	if err != nil {
		return nil, errors.ErrValidation.WithMessage(err.Error())
	}
	if err := rule.Validate(); err != nil {
		return nil, errors.ErrValidation.WithMessage(err.Error())
	}

	now := time.Now().UTC()
	id := uuid.New().String()

	levelsBytes, _ := msgpack.Marshal(rule.Levels)

	insertData := map[string]interface{}{
		"id":         id,
		"tenant_id":  tenantID,
		"policy_id":  rule.PolicyID,
		"priority":   rule.Priority,
		"name":       rule.Name,
		"levels":     levelsBytes,
		"sort_order": rule.SortOrder,
		"is_active":  true,
		"version":    1,
		"is_deleted": false,
		"created_at": now.Format(time.RFC3339),
		"updated_at": now.Format(time.RFC3339),
	}

	result, err := s.repo.Create(ctx, tenantID, insertData)
	if err != nil {
		return nil, fmt.Errorf("create escalation rule: %w", err)
	}

	subject := natspkg.BuildEventSubject(tenantID, "sla", "escalation_rule", "created")
	_ = s.pub.PublishEvent(ctx, subject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "sla.escalation_rule.created",
		TenantID:  tenantID,
		Timestamp: now.Format(time.RFC3339),
		Payload:   domain.EscalationRuleCreatedEvent{RuleID: id, PolicyID: rule.PolicyID, TenantID: tenantID},
	})

	return result, nil
}

// Get retrieves an escalation rule by ID.
func (s *EscalationService) Get(ctx context.Context, tenantID, ruleID string) ([]byte, error) {
	result, err := s.repo.GetByID(ctx, tenantID, ruleID)
	if err != nil {
		return nil, fmt.Errorf("get escalation rule: %w", err)
	}
	if result == nil || len(result) == 0 {
		return nil, domain.ErrEscalationNotFound
	}
	return result, nil
}

// Update modifies an escalation rule.
func (s *EscalationService) Update(ctx context.Context, tenantID, ruleID string, data map[string]interface{}, version int) ([]byte, error) {
	_, err := s.Get(ctx, tenantID, ruleID)
	if err != nil {
		return nil, err
	}

	data["updated_at"] = time.Now().UTC().Format(time.RFC3339)

	// Re-encode levels if present
	if levelsRaw, ok := data["levels"]; ok {
		if levels, ok := levelsRaw.([]domain.EscalationLevel); ok {
			levelsBytes, _ := msgpack.Marshal(levels)
			data["levels"] = levelsBytes
		}
	}

	result, err := s.repo.Update(ctx, tenantID, ruleID, data, version)
	if err != nil {
		return nil, fmt.Errorf("update escalation rule: %w", err)
	}

	subject := natspkg.BuildEventSubject(tenantID, "sla", "escalation_rule", "updated")
	_ = s.pub.PublishEvent(ctx, subject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "sla.escalation_rule.updated",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   domain.EscalationRuleUpdatedEvent{RuleID: ruleID, TenantID: tenantID},
	})

	return result, nil
}

// Delete soft-deletes an escalation rule.
func (s *EscalationService) Delete(ctx context.Context, tenantID, ruleID string) error {
	_, err := s.Get(ctx, tenantID, ruleID)
	if err != nil {
		return err
	}

	_, err = s.repo.Delete(ctx, tenantID, ruleID)
	if err != nil {
		return fmt.Errorf("delete escalation rule: %w", err)
	}

	subject := natspkg.BuildEventSubject(tenantID, "sla", "escalation_rule", "deleted")
	_ = s.pub.PublishEvent(ctx, subject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "sla.escalation_rule.deleted",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   domain.EscalationRuleDeletedEvent{RuleID: ruleID, TenantID: tenantID},
	})
	return nil
}

// ListByPolicy returns escalation rules for a specific policy.
func (s *EscalationService) ListByPolicy(ctx context.Context, tenantID, policyID string, page, pageSize int) ([]byte, error) {
	return s.repo.ListByPolicy(ctx, tenantID, policyID, page, pageSize)
}

// ListByPriority returns escalation rules for a specific priority.
func (s *EscalationService) ListByPriority(ctx context.Context, tenantID, priority string, page, pageSize int) ([]byte, error) {
	return s.repo.ListByPriority(ctx, tenantID, priority, page, pageSize)
}

// Activate activates an escalation rule.
func (s *EscalationService) Activate(ctx context.Context, tenantID, ruleID string, version int) ([]byte, error) {
	return s.Update(ctx, tenantID, ruleID, map[string]interface{}{"is_active": true}, version)
}

// Deactivate deactivates an escalation rule.
func (s *EscalationService) Deactivate(ctx context.Context, tenantID, ruleID string, version int) ([]byte, error) {
	return s.Update(ctx, tenantID, ruleID, map[string]interface{}{"is_active": false}, version)
}

// Reorder updates the sort_order of escalation rules.
func (s *EscalationService) Reorder(ctx context.Context, tenantID string, ruleOrders map[string]int) error {
	for ruleID, order := range ruleOrders {
		_, err := s.repo.Update(ctx, tenantID, ruleID, map[string]interface{}{
			"sort_order":  order,
			"updated_at": time.Now().UTC().Format(time.RFC3339),
		}, 0)
		if err != nil {
			return fmt.Errorf("reorder rule %s: %w", ruleID, err)
		}
	}
	return nil
}

func decodeRuleFromMap(data map[string]interface{}) (*domain.EscalationRule, error) {
	rule := &domain.EscalationRule{}
	rule.Name, _ = data["name"].(string)
	rule.PolicyID, _ = data["policy_id"].(string)
	rule.Priority, _ = data["priority"].(string)
	rule.SortOrder = toInt(data["sort_order"])
	if rule.SortOrder == 0 {
		rule.SortOrder = 1
	}

	// Decode levels
	if levelsRaw, ok := data["levels"]; ok {
		switch v := levelsRaw.(type) {
		case []byte:
			var levels []domain.EscalationLevel
			if err := msgpack.Unmarshal(v, &levels); err == nil {
				rule.Levels = levels
			}
		case []interface{}:
			for i, item := range v {
				if m, ok := item.(map[string]interface{}); ok {
					level := domain.EscalationLevel{
						LevelOrder: i + 1,
					}
					if lo := toInt(m["level_order"]); lo > 0 {
						level.LevelOrder = lo
					}
					level.ThresholdType, _ = m["threshold_type"].(string)
					level.ThresholdPct = toInt(m["threshold_pct"])
					level.ActionType, _ = m["action_type"].(string)
					level.ActionTarget, _ = m["action_target"].(string)
					if rids, ok := m["recipient_ids"].([]interface{}); ok {
						for _, rid := range rids {
							if s, ok := rid.(string); ok {
								level.RecipientIDs = append(level.RecipientIDs, s)
							}
						}
					}
					rule.Levels = append(rule.Levels, level)
				}
			}
		}
	}
	return rule, nil
}
