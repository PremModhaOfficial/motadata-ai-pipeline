// Package application provides escalation rule use case orchestration.
// [traces-to: US-INC-05.3.01]
// [traces-to: US-INC-05.3.02]
// [traces-to: US-INC-05.3.03]
// [traces-to: US-INC-05.3.04]
// [traces-to: US-INC-05.3.05]
// [traces-to: US-INC-05.3.06]
// [traces-to: US-INC-05.3.07]
// [traces-to: US-INC-05.3.08]
// [traces-to: US-INC-05.3.09]
// [traces-to: US-INC-05.4.01]
// [traces-to: US-INC-05.4.02]
// [traces-to: US-INC-05.4.03]
// [traces-to: US-INC-05.4.04]
// [traces-to: US-INC-05.4.05]
// [traces-to: US-INC-05.4.06]
package application

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
	"github.com/motadata/platform/services/incident-sla/internal/ports"
)

// EscalationRuleAppService orchestrates escalation rule use cases.
type EscalationRuleAppService struct {
	pool      *pgxpool.Pool
	rules     ports.EscalationRuleStorer
	levels    ports.EscalationLevelStorer
	actions   ports.EscalationActionStorer
	publisher ports.EventPublisher
	domainSvc *domain.Service
}

// NewEscalationRuleAppService creates a new EscalationRuleAppService.
func NewEscalationRuleAppService(
	pool *pgxpool.Pool,
	rules ports.EscalationRuleStorer,
	levels ports.EscalationLevelStorer,
	actions ports.EscalationActionStorer,
	publisher ports.EventPublisher,
) *EscalationRuleAppService {
	return &EscalationRuleAppService{
		pool:      pool,
		rules:     rules,
		levels:    levels,
		actions:   actions,
		publisher: publisher,
		domainSvc: domain.NewService(),
	}
}

type createEscRuleReq struct {
	Name        string              `json:"name"`
	Priority    string              `json:"priority"`
	SLAType     string              `json:"sla_type"`
	Description string              `json:"description"`
	Levels      []createEscLevelReq `json:"levels"`
	CreatedBy   string              `json:"created_by"`
}

type createEscLevelReq struct {
	LevelNumber    int                  `json:"level_number"`
	ThresholdType  string               `json:"threshold_type"`
	ThresholdValue int                  `json:"threshold_value"`
	Description    string               `json:"description"`
	Actions        []createEscActionReq `json:"actions"`
}

type createEscActionReq struct {
	ActionType   string          `json:"action_type"`
	ActionConfig json.RawMessage `json:"action_config"`
	SortOrder    int             `json:"sort_order"`
}

// Create creates a new escalation rule with levels and actions.
// [traces-to: US-INC-05.3.01]
func (s *EscalationRuleAppService) Create(ctx context.Context, schemaName, tenantID string, req json.RawMessage) (json.RawMessage, error) {
	var r createEscRuleReq
	if err := json.Unmarshal(req, &r); err != nil {
		return nil, fmt.Errorf("unmarshal create escalation rule request: %w", err)
	}

	if r.Name == "" {
		return nil, domain.ErrNameRequired
	}
	if !s.domainSvc.ValidatePriority(r.Priority) {
		return nil, domain.ErrInvalidPriority
	}
	if !s.domainSvc.ValidateSLAType(r.SLAType) {
		return nil, domain.ErrInvalidSLAType
	}

	createdBy, _ := uuid.Parse(r.CreatedBy)
	rule := domain.NewEscalationRule(r.Name, r.Priority, r.SLAType, createdBy)
	rule.Description = r.Description

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	if err := s.rules.Create(ctx, tx, rule); err != nil {
		return nil, fmt.Errorf("create escalation rule: %w", err)
	}

	now := time.Now().UTC()

	// Create levels and their actions.
	for _, lvl := range r.Levels {
		if !s.domainSvc.ValidateThresholdType(lvl.ThresholdType) {
			return nil, domain.ErrInvalidThresholdType
		}
		if lvl.ThresholdValue <= 0 {
			return nil, domain.ErrInvalidThresholdValue
		}

		level := &domain.EscalationLevel{
			ID:             uuid.New(),
			CreatedAt:      now,
			UpdatedAt:      now,
			CreatedBy:      createdBy,
			UpdatedBy:      createdBy,
			Version:        1,
			RuleID:         rule.ID,
			LevelNumber:    lvl.LevelNumber,
			ThresholdType:  lvl.ThresholdType,
			ThresholdValue: lvl.ThresholdValue,
			Description:    lvl.Description,
		}

		if err := s.levels.Create(ctx, tx, level); err != nil {
			return nil, fmt.Errorf("create escalation level: %w", err)
		}

		for _, act := range lvl.Actions {
			if !s.domainSvc.ValidateActionType(act.ActionType) {
				return nil, domain.ErrInvalidActionType
			}
			action := &domain.EscalationAction{
				ID:           uuid.New(),
				CreatedAt:    now,
				UpdatedAt:    now,
				CreatedBy:    createdBy,
				UpdatedBy:    createdBy,
				Version:      1,
				LevelID:      level.ID,
				ActionType:   act.ActionType,
				ActionConfig: act.ActionConfig,
				SortOrder:    act.SortOrder,
			}
			if err := s.actions.Create(ctx, tx, action); err != nil {
				return nil, fmt.Errorf("create escalation action: %w", err)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return json.Marshal(rule)
}

// Get retrieves an escalation rule by ID with its levels and actions.
// [traces-to: US-INC-05.3.01]
func (s *EscalationRuleAppService) Get(ctx context.Context, schemaName string, id uuid.UUID) (*domain.EscalationRule, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	rule, err := s.rules.GetByID(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	tx.Commit(ctx)
	return rule, nil
}

// GetRuleWithLevels retrieves a rule with all levels and actions, for escalation execution.
// [traces-to: US-INC-05.4.04]
func (s *EscalationRuleAppService) GetRuleWithLevels(ctx context.Context, schemaName string, id uuid.UUID) (*domain.EscalationRule, []*domain.EscalationLevel, map[uuid.UUID][]*domain.EscalationAction, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, nil, nil, err
	}

	rule, err := s.rules.GetByID(ctx, tx, id)
	if err != nil {
		return nil, nil, nil, err
	}

	levels, err := s.levels.ListByRuleID(ctx, tx, rule.ID)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("list levels: %w", err)
	}

	actionsMap := make(map[uuid.UUID][]*domain.EscalationAction)
	for _, lvl := range levels {
		acts, err := s.actions.ListByLevelID(ctx, tx, lvl.ID)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("list actions for level %d: %w", lvl.LevelNumber, err)
		}
		actionsMap[lvl.ID] = acts
	}

	tx.Commit(ctx)
	return rule, levels, actionsMap, nil
}

type updateEscRuleReq struct {
	Name        *string `json:"name"`
	Priority    *string `json:"priority"`
	SLAType     *string `json:"sla_type"`
	Description *string `json:"description"`
	IsActive    *bool   `json:"is_active"`
	Version     int     `json:"version"`
	UpdatedBy   string  `json:"updated_by"`
}

// Update modifies an escalation rule.
// [traces-to: US-INC-05.3.02]
func (s *EscalationRuleAppService) Update(ctx context.Context, schemaName string, id uuid.UUID, req json.RawMessage) (json.RawMessage, error) {
	var r updateEscRuleReq
	if err := json.Unmarshal(req, &r); err != nil {
		return nil, fmt.Errorf("unmarshal update escalation rule request: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	rule, err := s.rules.GetByID(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	if r.Name != nil {
		if *r.Name == "" {
			return nil, domain.ErrNameRequired
		}
		rule.Name = *r.Name
	}
	if r.Priority != nil {
		if !s.domainSvc.ValidatePriority(*r.Priority) {
			return nil, domain.ErrInvalidPriority
		}
		rule.Priority = *r.Priority
	}
	if r.SLAType != nil {
		if !s.domainSvc.ValidateSLAType(*r.SLAType) {
			return nil, domain.ErrInvalidSLAType
		}
		rule.SLAType = *r.SLAType
	}
	if r.Description != nil {
		rule.Description = *r.Description
	}
	if r.IsActive != nil {
		rule.IsActive = *r.IsActive
	}

	updatedBy, _ := uuid.Parse(r.UpdatedBy)
	rule.UpdatedBy = updatedBy
	rule.UpdatedAt = time.Now().UTC()

	if err := s.rules.Update(ctx, tx, rule); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return json.Marshal(rule)
}

// Delete soft-deletes an escalation rule.
// [traces-to: US-INC-05.3.03]
func (s *EscalationRuleAppService) Delete(ctx context.Context, schemaName string, id uuid.UUID, version int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return err
	}

	if err := s.rules.SoftDelete(ctx, tx, id, version); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// List returns escalation rules.
// [traces-to: US-INC-05.3.09]
func (s *EscalationRuleAppService) List(ctx context.Context, schemaName string, queryJSON []byte) ([]byte, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	data, err := s.rules.List(ctx, tx, queryJSON)
	if err != nil {
		return nil, err
	}

	tx.Commit(ctx)
	return data, nil
}
