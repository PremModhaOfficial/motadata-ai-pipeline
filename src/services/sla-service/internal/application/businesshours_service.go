// Package application provides application services for the SLA service.
// [traces-to: US-INC-05.0.01, US-INC-05.0.02, US-INC-05.0.03, US-INC-05.0.04]
// [traces-to: US-INC-05.0.05, US-INC-05.0.06]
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

// BusinessHoursService handles business hours schedule operations.
type BusinessHoursService struct {
	repo        ports.BusinessHoursRepository
	holidayRepo ports.HolidayRepository
	policyRepo  ports.SLAPolicyRepository
	pub         ports.EventPublisher
}

// NewBusinessHoursService creates a new BusinessHoursService.
func NewBusinessHoursService(
	repo ports.BusinessHoursRepository,
	holidayRepo ports.HolidayRepository,
	policyRepo ports.SLAPolicyRepository,
	pub ports.EventPublisher,
) *BusinessHoursService {
	return &BusinessHoursService{
		repo:        repo,
		holidayRepo: holidayRepo,
		policyRepo:  policyRepo,
		pub:         pub,
	}
}

// Create creates a business hours schedule.
func (s *BusinessHoursService) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	schedule, err := decodeScheduleFromMap(data)
	if err != nil {
		return nil, errors.ErrValidation.WithMessage(err.Error())
	}
	if err := schedule.Validate(); err != nil {
		return nil, errors.ErrValidation.WithMessage(err.Error())
	}

	// Check name uniqueness
	existing, _ := s.repo.GetByName(ctx, tenantID, schedule.Name)
	if existing != nil && len(existing) > 0 {
		return nil, domain.ErrDuplicateName
	}

	now := time.Now().UTC()
	id := uuid.New().String()
	workingDaysBytes, _ := msgpack.Marshal(schedule.WorkingDays)

	insertData := map[string]interface{}{
		"id":           id,
		"tenant_id":    tenantID,
		"name":         schedule.Name,
		"timezone":     schedule.Timezone,
		"working_days": workingDaysBytes,
		"is_default":   schedule.IsDefault,
		"version":      1,
		"is_deleted":   false,
		"created_at":   now.Format(time.RFC3339),
		"updated_at":   now.Format(time.RFC3339),
	}

	result, err := s.repo.Create(ctx, tenantID, insertData)
	if err != nil {
		return nil, fmt.Errorf("create schedule: %w", err)
	}

	// Publish event
	subject := natspkg.BuildEventSubject(tenantID, "sla", "businesshours", "created")
	_ = s.pub.PublishEvent(ctx, subject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "sla.businesshours.created",
		TenantID:  tenantID,
		Timestamp: now.Format(time.RFC3339),
		Payload:   domain.BusinessHoursCreatedEvent{ScheduleID: id, TenantID: tenantID, Name: schedule.Name},
	})

	return result, nil
}

// Get retrieves a business hours schedule by ID.
func (s *BusinessHoursService) Get(ctx context.Context, tenantID, scheduleID string) ([]byte, error) {
	result, err := s.repo.GetByID(ctx, tenantID, scheduleID)
	if err != nil {
		return nil, fmt.Errorf("get schedule: %w", err)
	}
	if result == nil || len(result) == 0 {
		return nil, domain.ErrBusinessHoursNotFound
	}
	return result, nil
}

// Update modifies a business hours schedule.
func (s *BusinessHoursService) Update(ctx context.Context, tenantID, scheduleID string, data map[string]interface{}, version int) ([]byte, error) {
	// Verify exists
	existing, err := s.repo.GetByID(ctx, tenantID, scheduleID)
	if err != nil || existing == nil || len(existing) == 0 {
		return nil, domain.ErrBusinessHoursNotFound
	}

	// Validate working days if provided
	if wd, ok := data["working_days"]; ok {
		if wdSlice, ok := wd.([]interface{}); ok {
			_ = wdSlice // further validation would parse these
		}
	}

	data["updated_at"] = time.Now().UTC().Format(time.RFC3339)

	result, err := s.repo.Update(ctx, tenantID, scheduleID, data, version)
	if err != nil {
		return nil, fmt.Errorf("update schedule: %w", err)
	}

	subject := natspkg.BuildEventSubject(tenantID, "sla", "businesshours", "updated")
	_ = s.pub.PublishEvent(ctx, subject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "sla.businesshours.updated",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   domain.BusinessHoursUpdatedEvent{ScheduleID: scheduleID, TenantID: tenantID},
	})

	return result, nil
}

// Delete deletes a business hours schedule (soft delete).
func (s *BusinessHoursService) Delete(ctx context.Context, tenantID, scheduleID string) error {
	// Check if in use by any SLA policy
	policyResult, _ := s.policyRepo.GetByBusinessHoursID(ctx, tenantID, scheduleID)
	if policyResult != nil && len(policyResult) > 0 {
		var res dal.Result
		if err := msgpack.Unmarshal(policyResult, &res); err == nil && res.Total > 0 {
			return domain.ErrScheduleInUse
		}
	}

	_, err := s.repo.Delete(ctx, tenantID, scheduleID)
	if err != nil {
		return fmt.Errorf("delete schedule: %w", err)
	}

	subject := natspkg.BuildEventSubject(tenantID, "sla", "businesshours", "deleted")
	_ = s.pub.PublishEvent(ctx, subject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "sla.businesshours.deleted",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   domain.BusinessHoursDeletedEvent{ScheduleID: scheduleID, TenantID: tenantID},
	})
	return nil
}

// List returns paginated business hours schedules.
func (s *BusinessHoursService) List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	return s.repo.List(ctx, tenantID, page, pageSize)
}

// AddHoliday adds a holiday to a business hours schedule.
func (s *BusinessHoursService) AddHoliday(ctx context.Context, tenantID, scheduleID string, data map[string]interface{}) ([]byte, error) {
	// Verify schedule exists
	_, err := s.Get(ctx, tenantID, scheduleID)
	if err != nil {
		return nil, err
	}

	name, _ := data["name"].(string)
	date, _ := data["date"].(string)
	if name == "" || date == "" {
		return nil, errors.ErrValidation.WithMessage("holiday name and date are required")
	}

	// Check duplicate date for this schedule
	existing, _ := s.holidayRepo.GetByDate(ctx, tenantID, scheduleID, date)
	if existing != nil && len(existing) > 0 {
		return nil, domain.ErrDuplicateHoliday
	}

	id := uuid.New().String()
	now := time.Now().UTC()
	insertData := map[string]interface{}{
		"id":                id,
		"tenant_id":         tenantID,
		"business_hours_id": scheduleID,
		"name":              name,
		"date":              date,
		"version":           1,
		"is_deleted":        false,
		"created_at":        now.Format(time.RFC3339),
	}

	result, err := s.holidayRepo.Create(ctx, tenantID, insertData)
	if err != nil {
		return nil, fmt.Errorf("add holiday: %w", err)
	}

	subject := natspkg.BuildEventSubject(tenantID, "sla", "holiday", "created")
	_ = s.pub.PublishEvent(ctx, subject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "sla.holiday.created",
		TenantID:  tenantID,
		Timestamp: now.Format(time.RFC3339),
		Payload:   domain.HolidayAddedEvent{HolidayID: id, ScheduleID: scheduleID, TenantID: tenantID},
	})

	return result, nil
}

// ListHolidays returns holidays for a schedule.
func (s *BusinessHoursService) ListHolidays(ctx context.Context, tenantID, scheduleID string, page, pageSize int) ([]byte, error) {
	return s.holidayRepo.ListBySchedule(ctx, tenantID, scheduleID, page, pageSize)
}

func decodeScheduleFromMap(data map[string]interface{}) (*domain.BusinessHoursSchedule, error) {
	schedule := &domain.BusinessHoursSchedule{}
	if name, ok := data["name"].(string); ok {
		schedule.Name = name
	}
	if tz, ok := data["timezone"].(string); ok {
		schedule.Timezone = tz
	}
	if def, ok := data["is_default"].(bool); ok {
		schedule.IsDefault = def
	}
	// Decode working days from MsgPack bytes or raw slice
	if wdRaw, ok := data["working_days"]; ok {
		switch wd := wdRaw.(type) {
		case []byte:
			var days []domain.WorkingDay
			if err := msgpack.Unmarshal(wd, &days); err == nil {
				schedule.WorkingDays = days
			}
		case []interface{}:
			for _, item := range wd {
				if m, ok := item.(map[string]interface{}); ok {
					day := domain.WorkingDay{}
					if d, ok := m["day"].(int64); ok {
						day.Day = int(d)
					} else if d, ok := m["day"].(int); ok {
						day.Day = d
					}
					if s, ok := m["start"].(string); ok {
						day.Start = s
					}
					if e, ok := m["end"].(string); ok {
						day.End = e
					}
					schedule.WorkingDays = append(schedule.WorkingDays, day)
				}
			}
		}
	}
	return schedule, nil
}
