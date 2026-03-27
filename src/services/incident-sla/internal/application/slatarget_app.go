// Package application provides SLA target use case orchestration.
// [traces-to: US-INC-05.0.03]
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

// SLATargetAppService orchestrates SLA target configuration use cases.
type SLATargetAppService struct {
	pool      *pgxpool.Pool
	targets   ports.SLATargetStorer
	domainSvc *domain.Service
}

// NewSLATargetAppService creates a new SLATargetAppService.
func NewSLATargetAppService(pool *pgxpool.Pool, targets ports.SLATargetStorer) *SLATargetAppService {
	return &SLATargetAppService{pool: pool, targets: targets, domainSvc: domain.NewService()}
}

type createTargetReq struct {
	Priority      string  `json:"priority"`
	SLAType       string  `json:"sla_type"`
	TargetSeconds int     `json:"target_seconds"`
	ScheduleID    *string `json:"schedule_id,omitempty"`
	CreatedBy     string  `json:"created_by"`
}

// Create creates a new SLA target config.
// [traces-to: US-INC-05.0.03]
func (s *SLATargetAppService) Create(ctx context.Context, schemaName, tenantID string, req json.RawMessage) (json.RawMessage, error) {
	var r createTargetReq
	if err := json.Unmarshal(req, &r); err != nil {
		return nil, fmt.Errorf("unmarshal create target request: %w", err)
	}

	if !s.domainSvc.ValidatePriority(r.Priority) {
		return nil, domain.ErrInvalidPriority
	}
	if !s.domainSvc.ValidateSLAType(r.SLAType) {
		return nil, domain.ErrInvalidSLAType
	}
	if r.TargetSeconds <= 0 {
		return nil, domain.ErrInvalidTargetSeconds
	}

	createdBy, _ := uuid.Parse(r.CreatedBy)
	target := domain.NewSLATarget(r.Priority, r.SLAType, r.TargetSeconds, createdBy)
	if r.ScheduleID != nil {
		sid, err := uuid.Parse(*r.ScheduleID)
		if err == nil {
			target.ScheduleID = &sid
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	// Check for duplicate priority+type.
	existing, err := s.targets.GetByPriorityAndType(ctx, tx, r.Priority, r.SLAType)
	if err == nil && existing != nil {
		return nil, domain.ErrDuplicateSLATarget
	}

	if err := s.targets.Create(ctx, tx, target); err != nil {
		return nil, fmt.Errorf("create target: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return json.Marshal(target)
}

// Get retrieves an SLA target by ID.
// [traces-to: US-INC-05.0.03]
func (s *SLATargetAppService) Get(ctx context.Context, schemaName string, id uuid.UUID) (*domain.SLATarget, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	target, err := s.targets.GetByID(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	tx.Commit(ctx)
	return target, nil
}

type updateTargetReq struct {
	Priority      *string `json:"priority"`
	SLAType       *string `json:"sla_type"`
	TargetSeconds *int    `json:"target_seconds"`
	ScheduleID    *string `json:"schedule_id"`
	IsActive      *bool   `json:"is_active"`
	Version       int     `json:"version"`
	UpdatedBy     string  `json:"updated_by"`
}

// Update modifies an SLA target.
// [traces-to: US-INC-05.0.03]
func (s *SLATargetAppService) Update(ctx context.Context, schemaName string, id uuid.UUID, req json.RawMessage) (json.RawMessage, error) {
	var r updateTargetReq
	if err := json.Unmarshal(req, &r); err != nil {
		return nil, fmt.Errorf("unmarshal update target request: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	target, err := s.targets.GetByID(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	if r.Priority != nil {
		if !s.domainSvc.ValidatePriority(*r.Priority) {
			return nil, domain.ErrInvalidPriority
		}
		target.Priority = *r.Priority
	}
	if r.SLAType != nil {
		if !s.domainSvc.ValidateSLAType(*r.SLAType) {
			return nil, domain.ErrInvalidSLAType
		}
		target.SLAType = *r.SLAType
	}
	if r.TargetSeconds != nil {
		if *r.TargetSeconds <= 0 {
			return nil, domain.ErrInvalidTargetSeconds
		}
		target.TargetSeconds = *r.TargetSeconds
	}
	if r.ScheduleID != nil {
		sid, err := uuid.Parse(*r.ScheduleID)
		if err == nil {
			target.ScheduleID = &sid
		}
	}
	if r.IsActive != nil {
		target.IsActive = *r.IsActive
	}

	updatedBy, _ := uuid.Parse(r.UpdatedBy)
	target.UpdatedBy = updatedBy
	target.UpdatedAt = time.Now().UTC()

	if err := s.targets.Update(ctx, tx, target); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return json.Marshal(target)
}

// List returns SLA targets.
// [traces-to: US-INC-05.0.03]
func (s *SLATargetAppService) List(ctx context.Context, schemaName string, queryJSON []byte) ([]byte, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	data, err := s.targets.List(ctx, tx, queryJSON)
	if err != nil {
		return nil, err
	}

	tx.Commit(ctx)
	return data, nil
}
