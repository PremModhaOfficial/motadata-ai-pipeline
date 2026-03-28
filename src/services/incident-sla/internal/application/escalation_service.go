// Package application implements escalation operations.
// [traces-to: US-INC-05.3.01, US-INC-05.4.01, US-INC-05.4.02, US-INC-05.4.03, US-INC-05.4.04, US-INC-05.4.05, US-INC-05.4.06]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
	"github.com/motadata/platform/services/incident-sla/internal/ports"
)

// EscalationService orchestrates escalation rule and execution operations.
type EscalationService struct {
	ruleRepo  ports.EscalationRuleRepository
	execRepo  ports.EscalationExecRepository
	coreCl    ports.IncidentCoreClient
	publisher ports.SLAPublisher
}

// NewEscalationService creates a new EscalationService.
func NewEscalationService(
	ruleRepo ports.EscalationRuleRepository,
	execRepo ports.EscalationExecRepository,
	coreCl ports.IncidentCoreClient,
	publisher ports.SLAPublisher,
) *EscalationService {
	return &EscalationService{
		ruleRepo:  ruleRepo,
		execRepo:  execRepo,
		coreCl:    coreCl,
		publisher: publisher,
	}
}

// CreateRule creates a new escalation rule.
// [traces-to: US-INC-05.3.01]
func (s *EscalationService) CreateRule(ctx context.Context, rule *domain.EscalationRule) (*domain.EscalationRule, error) {
	tenantID, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("create rule: %w", err)
	}

	rule.ID = uuid.New().String()
	rule.TenantID = tenantID
	rule.IsActive = true
	rule.Version = 1
	rule.CreatedAt = time.Now().UTC()
	rule.UpdatedAt = rule.CreatedAt

	if err := rule.Validate(); err != nil {
		return nil, apperrors.NewValidation("escalation_rule", err.Error())
	}

	if err := s.ruleRepo.Create(ctx, rule); err != nil {
		return nil, fmt.Errorf("create rule: %w", err)
	}

	return rule, nil
}

// UpdateRule modifies an escalation rule.
// [traces-to: US-INC-05.3.02]
func (s *EscalationService) UpdateRule(ctx context.Context, id string, updates map[string]interface{}) (*domain.EscalationRule, error) {
	rule, err := s.ruleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("update rule: %w", err)
	}

	if name, ok := updates["name"].(string); ok {
		rule.Name = name
	}
	if active, ok := updates["is_active"].(bool); ok {
		rule.IsActive = active
	}

	rule.UpdatedAt = time.Now().UTC()
	rule.Version++

	if err := s.ruleRepo.Update(ctx, rule); err != nil {
		return nil, fmt.Errorf("update rule: %w", err)
	}

	return rule, nil
}

// DeleteRule removes an escalation rule.
// [traces-to: US-INC-05.3.03]
func (s *EscalationService) DeleteRule(ctx context.Context, id string) error {
	return s.ruleRepo.Delete(ctx, id)
}

// ListRules returns all escalation rules.
// [traces-to: US-INC-05.3.09]
func (s *EscalationService) ListRules(ctx context.Context) ([]domain.EscalationRule, error) {
	return s.ruleRepo.List(ctx)
}

// AddLevel adds an escalation level to a rule.
// [traces-to: US-INC-05.3.04]
func (s *EscalationService) AddLevel(ctx context.Context, level *domain.EscalationLevel) (*domain.EscalationLevel, error) {
	level.ID = uuid.New().String()
	for i := range level.Actions {
		level.Actions[i].ID = uuid.New().String()
		level.Actions[i].LevelID = level.ID
	}

	if err := s.ruleRepo.AddLevel(ctx, level); err != nil {
		return nil, fmt.Errorf("add level: %w", err)
	}

	return level, nil
}

// EvaluateRules evaluates escalation rules against a timer's current state.
// [traces-to: US-INC-05.4.01]
func (s *EscalationService) EvaluateRules(ctx context.Context, incidentID string, timer *domain.SLATimer) error {
	rule, err := s.ruleRepo.GetByPriority(ctx, domain.Priority(timer.IncidentID))
	if err != nil {
		// No rule for this priority, that is fine
		return nil
	}

	if !rule.IsActive {
		return nil
	}

	levels, err := s.ruleRepo.ListLevels(ctx, rule.ID)
	if err != nil {
		return fmt.Errorf("evaluate rules: %w", err)
	}

	for _, level := range levels {
		shouldTrigger := false

		switch level.ThresholdType {
		case domain.ThresholdPercentage:
			pct := float64(timer.ElapsedMinutes) / float64(timer.TargetMinutes) * 100
			shouldTrigger = pct >= float64(level.ThresholdValue)
		case domain.ThresholdOnBreach:
			shouldTrigger = timer.State == domain.TimerBreached
		case domain.ThresholdPostBreach:
			if timer.BreachedAt != nil {
				postBreachMinutes := int(time.Since(*timer.BreachedAt).Minutes())
				shouldTrigger = postBreachMinutes >= level.ThresholdValue
			}
		}

		if !shouldTrigger {
			continue
		}

		already, _ := s.execRepo.HasExecuted(ctx, rule.ID, level.ID, incidentID)
		if already {
			continue
		}

		if err := s.ExecuteActions(ctx, &level, incidentID, rule.TenantID); err != nil {
			return fmt.Errorf("execute actions: %w", err)
		}

		tenantID, _ := tenant.FromContext(ctx)
		_ = s.execRepo.Record(ctx, &domain.EscalationExecution{
			ID:         uuid.New().String(),
			TenantID:   tenantID,
			RuleID:     rule.ID,
			LevelID:    level.ID,
			IncidentID: incidentID,
			ExecutedAt: time.Now().UTC(),
		})

		if s.publisher != nil {
			_ = s.publisher.PublishEscalationTriggered(ctx, rule.ID, level.ID, incidentID, rule.TenantID)
		}
	}

	return nil
}

// ExecuteActions carries out the actions for an escalation level.
// [traces-to: US-INC-05.4.02, US-INC-05.4.03, US-INC-05.4.04]
func (s *EscalationService) ExecuteActions(ctx context.Context, level *domain.EscalationLevel, incidentID, tenantID string) error {
	for _, action := range level.Actions {
		switch action.ActionType {
		case domain.ActionReassign:
			if s.coreCl != nil {
				_ = s.coreCl.UpdateIncident(ctx, incidentID, map[string]interface{}{
					"assignee_id": action.TargetID,
				})
			}
		case domain.ActionChangeStatus:
			if s.coreCl != nil {
				_ = s.coreCl.UpdateIncident(ctx, incidentID, map[string]interface{}{
					"status": action.FieldValue,
				})
			}
		case domain.ActionChangeField:
			if s.coreCl != nil {
				_ = s.coreCl.UpdateIncident(ctx, incidentID, map[string]interface{}{
					action.FieldName: action.FieldValue,
				})
			}
		case domain.ActionNotifyUser, domain.ActionNotifyGroup:
			// Notification would be sent via NATS event - handled by the publisher
		}
	}
	return nil
}
