// Package application provides use case orchestration for incident-sla-service.
// [traces-to: US-INC-05.0.01]
// [traces-to: US-INC-05.0.02]
// [traces-to: US-INC-05.0.04]
// [traces-to: US-INC-05.0.05]
// [traces-to: US-INC-05.0.06]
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

// BusinessHoursAppService orchestrates business hours use cases.
type BusinessHoursAppService struct {
	pool      *pgxpool.Pool
	schedules ports.BusinessHoursStorer
	holidays  ports.HolidayStorer
	domainSvc *domain.Service
}

// NewBusinessHoursAppService creates a new BusinessHoursAppService.
func NewBusinessHoursAppService(pool *pgxpool.Pool, schedules ports.BusinessHoursStorer, holidays ports.HolidayStorer) *BusinessHoursAppService {
	return &BusinessHoursAppService{pool: pool, schedules: schedules, holidays: holidays, domainSvc: domain.NewService()}
}

type createScheduleReq struct {
	Name         string          `json:"name"`
	Timezone     string          `json:"timezone"`
	Description  string          `json:"description"`
	WorkingHours json.RawMessage `json:"working_hours"`
	IsDefault    bool            `json:"is_default"`
	CreatedBy    string          `json:"created_by"`
}

// CreateSchedule creates a new business hours schedule.
// [traces-to: US-INC-05.0.01]
func (s *BusinessHoursAppService) CreateSchedule(ctx context.Context, schemaName, tenantID string, req json.RawMessage) (json.RawMessage, error) {
	var r createScheduleReq
	if err := json.Unmarshal(req, &r); err != nil {
		return nil, fmt.Errorf("unmarshal create schedule request: %w", err)
	}

	if r.Name == "" {
		return nil, domain.ErrNameRequired
	}
	if !s.domainSvc.ValidateTimezone(r.Timezone) {
		return nil, domain.ErrInvalidTimezone
	}
	if len(r.WorkingHours) > 0 {
		if _, err := s.domainSvc.ValidateWorkingHours(r.WorkingHours); err != nil {
			return nil, err
		}
	}

	createdBy, _ := uuid.Parse(r.CreatedBy)
	bh := domain.NewBusinessHours(r.Name, r.Timezone, createdBy)
	bh.Description = r.Description
	if len(r.WorkingHours) > 0 {
		bh.WorkingHours = r.WorkingHours
	}
	bh.IsDefault = r.IsDefault

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	// If setting as default, clear other defaults first.
	if bh.IsDefault {
		if err := s.schedules.ClearDefault(ctx, tx); err != nil {
			return nil, fmt.Errorf("clear default: %w", err)
		}
	}

	if err := s.schedules.Create(ctx, tx, bh); err != nil {
		return nil, fmt.Errorf("create schedule: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return json.Marshal(bh)
}

// GetSchedule retrieves a schedule by ID.
// [traces-to: US-INC-05.0.01]
func (s *BusinessHoursAppService) GetSchedule(ctx context.Context, schemaName string, id uuid.UUID) (*domain.BusinessHours, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	bh, err := s.schedules.GetByID(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	tx.Commit(ctx)
	return bh, nil
}

type updateScheduleReq struct {
	Name         *string          `json:"name"`
	Timezone     *string          `json:"timezone"`
	Description  *string          `json:"description"`
	WorkingHours *json.RawMessage `json:"working_hours"`
	IsDefault    *bool            `json:"is_default"`
	Version      int              `json:"version"`
	UpdatedBy    string           `json:"updated_by"`
}

// UpdateSchedule modifies a schedule.
// [traces-to: US-INC-05.0.04]
func (s *BusinessHoursAppService) UpdateSchedule(ctx context.Context, schemaName string, id uuid.UUID, req json.RawMessage) (json.RawMessage, error) {
	var r updateScheduleReq
	if err := json.Unmarshal(req, &r); err != nil {
		return nil, fmt.Errorf("unmarshal update schedule request: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	bh, err := s.schedules.GetByID(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	if r.Name != nil {
		if *r.Name == "" {
			return nil, domain.ErrNameRequired
		}
		bh.Name = *r.Name
	}
	if r.Timezone != nil {
		if !s.domainSvc.ValidateTimezone(*r.Timezone) {
			return nil, domain.ErrInvalidTimezone
		}
		bh.Timezone = *r.Timezone
	}
	if r.Description != nil {
		bh.Description = *r.Description
	}
	if r.WorkingHours != nil {
		if _, err := s.domainSvc.ValidateWorkingHours(*r.WorkingHours); err != nil {
			return nil, err
		}
		bh.WorkingHours = *r.WorkingHours
	}

	updatedBy, _ := uuid.Parse(r.UpdatedBy)
	bh.UpdatedBy = updatedBy
	bh.UpdatedAt = time.Now().UTC()

	if r.IsDefault != nil && *r.IsDefault && !bh.IsDefault {
		if err := s.schedules.ClearDefault(ctx, tx); err != nil {
			return nil, fmt.Errorf("clear default: %w", err)
		}
		bh.IsDefault = true
	} else if r.IsDefault != nil {
		bh.IsDefault = *r.IsDefault
	}

	if err := s.schedules.Update(ctx, tx, bh); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return json.Marshal(bh)
}

// DeleteSchedule soft-deletes a schedule.
// [traces-to: US-INC-05.0.04]
func (s *BusinessHoursAppService) DeleteSchedule(ctx context.Context, schemaName string, id uuid.UUID, version int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return err
	}

	if err := s.schedules.SoftDelete(ctx, tx, id, version); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// ListSchedules returns business hours schedules.
// [traces-to: US-INC-05.0.06]
func (s *BusinessHoursAppService) ListSchedules(ctx context.Context, schemaName string, queryJSON []byte) ([]byte, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	data, err := s.schedules.List(ctx, tx, queryJSON)
	if err != nil {
		return nil, err
	}

	tx.Commit(ctx)
	return data, nil
}

type createHolidayReq struct {
	ScheduleID  string `json:"schedule_id"`
	Name        string `json:"name"`
	HolidayDate string `json:"holiday_date"`
	IsRecurring bool   `json:"is_recurring"`
	CreatedBy   string `json:"created_by"`
}

// CreateHoliday adds a holiday to a schedule.
// [traces-to: US-INC-05.0.02]
func (s *BusinessHoursAppService) CreateHoliday(ctx context.Context, schemaName, tenantID string, req json.RawMessage) (json.RawMessage, error) {
	var r createHolidayReq
	if err := json.Unmarshal(req, &r); err != nil {
		return nil, fmt.Errorf("unmarshal create holiday request: %w", err)
	}

	if r.Name == "" {
		return nil, domain.ErrNameRequired
	}
	if r.HolidayDate == "" {
		return nil, domain.ErrHolidayDateRequired
	}

	scheduleID, err := uuid.Parse(r.ScheduleID)
	if err != nil {
		return nil, domain.ErrScheduleIDRequired
	}

	holidayDate, err := time.Parse("2006-01-02", r.HolidayDate)
	if err != nil {
		return nil, domain.ErrHolidayDateRequired
	}

	createdBy, _ := uuid.Parse(r.CreatedBy)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	// Verify schedule exists.
	if _, err := s.schedules.GetByID(ctx, tx, scheduleID); err != nil {
		return nil, err
	}

	// Check duplicate.
	exists, err := s.holidays.ExistsByScheduleAndDate(ctx, tx, scheduleID, r.HolidayDate)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrDuplicateHoliday
	}

	h := domain.NewHoliday(scheduleID, r.Name, holidayDate, createdBy)
	h.IsRecurring = r.IsRecurring

	if err := s.holidays.Create(ctx, tx, h); err != nil {
		return nil, fmt.Errorf("create holiday: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return json.Marshal(h)
}

// DeleteHoliday soft-deletes a holiday.
// [traces-to: US-INC-05.0.05]
func (s *BusinessHoursAppService) DeleteHoliday(ctx context.Context, schemaName string, id uuid.UUID, version int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return err
	}

	if err := s.holidays.SoftDelete(ctx, tx, id, version); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// ListHolidays returns holidays for a schedule.
// [traces-to: US-INC-05.0.02]
func (s *BusinessHoursAppService) ListHolidays(ctx context.Context, schemaName string, scheduleID uuid.UUID, queryJSON []byte) ([]byte, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	data, err := s.holidays.ListBySchedule(ctx, tx, scheduleID, queryJSON)
	if err != nil {
		return nil, err
	}

	tx.Commit(ctx)
	return data, nil
}

// GetDefaultSchedule returns the default business hours schedule if one exists.
// [traces-to: US-INC-05.2.08]
func (s *BusinessHoursAppService) GetDefaultSchedule(ctx context.Context, schemaName string) (*domain.BusinessHours, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	data, err := s.schedules.List(ctx, tx, []byte(`{"limit":100}`))
	if err != nil {
		return nil, err
	}

	tx.Commit(ctx)

	var items []domain.BusinessHours
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, nil
	}

	for i := range items {
		if items[i].IsDefault {
			return &items[i], nil
		}
	}
	return nil, nil
}
