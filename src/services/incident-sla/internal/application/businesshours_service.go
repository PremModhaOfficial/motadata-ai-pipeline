// Package application implements the incident-sla application layer.
// [traces-to: US-INC-05.0.01, US-INC-05.0.02, US-INC-05.0.03, US-INC-05.0.04, US-INC-05.0.05, US-INC-05.0.06]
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

// BusinessHoursService orchestrates business hours operations.
type BusinessHoursService struct {
	repo      ports.BusinessHoursRepository
	publisher ports.SLAPublisher
}

// NewBusinessHoursService creates a new BusinessHoursService.
func NewBusinessHoursService(repo ports.BusinessHoursRepository, publisher ports.SLAPublisher) *BusinessHoursService {
	return &BusinessHoursService{repo: repo, publisher: publisher}
}

// Create creates a new business hours schedule.
// [traces-to: US-INC-05.0.01]
func (s *BusinessHoursService) Create(ctx context.Context, schedule *domain.BusinessHoursSchedule) (*domain.BusinessHoursSchedule, error) {
	tenantID, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("create schedule: %w", err)
	}

	schedule.ID = uuid.New().String()
	schedule.TenantID = tenantID
	schedule.Version = 1
	schedule.CreatedAt = time.Now().UTC()
	schedule.UpdatedAt = schedule.CreatedAt

	if err := schedule.Validate(); err != nil {
		return nil, apperrors.NewValidation("schedule", err.Error())
	}

	if err := s.repo.Create(ctx, schedule); err != nil {
		return nil, fmt.Errorf("create schedule: %w", err)
	}

	return schedule, nil
}

// Update modifies a business hours schedule.
// [traces-to: US-INC-05.0.02]
func (s *BusinessHoursService) Update(ctx context.Context, id string, schedule *domain.BusinessHoursSchedule) (*domain.BusinessHoursSchedule, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("update schedule: %w", err)
	}

	existing.Name = schedule.Name
	existing.Timezone = schedule.Timezone
	existing.WorkingDays = schedule.WorkingDays
	existing.UpdatedAt = time.Now().UTC()
	existing.Version++

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, fmt.Errorf("update schedule: %w", err)
	}

	return existing, nil
}

// Delete removes a schedule.
// [traces-to: US-INC-05.0.03]
func (s *BusinessHoursService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// List returns all schedules.
// [traces-to: US-INC-05.0.06]
func (s *BusinessHoursService) List(ctx context.Context) ([]domain.BusinessHoursSchedule, error) {
	return s.repo.List(ctx)
}

// AddHoliday adds a holiday to a schedule.
// [traces-to: US-INC-05.0.04]
func (s *BusinessHoursService) AddHoliday(ctx context.Context, scheduleID, name string, date time.Time) (*domain.Holiday, error) {
	tenantID, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("add holiday: %w", err)
	}

	holiday := &domain.Holiday{
		ID:         uuid.New().String(),
		TenantID:   tenantID,
		ScheduleID: scheduleID,
		Name:       name,
		Date:       date,
	}

	if err := s.repo.AddHoliday(ctx, holiday); err != nil {
		return nil, fmt.Errorf("add holiday: %w", err)
	}

	return holiday, nil
}

// RemoveHoliday removes a holiday.
// [traces-to: US-INC-05.0.05]
func (s *BusinessHoursService) RemoveHoliday(ctx context.Context, id string) error {
	return s.repo.RemoveHoliday(ctx, id)
}

// ListHolidays returns holidays for a schedule.
func (s *BusinessHoursService) ListHolidays(ctx context.Context, scheduleID string) ([]domain.Holiday, error) {
	return s.repo.ListHolidays(ctx, scheduleID)
}
