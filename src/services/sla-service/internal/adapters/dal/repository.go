// Package dal provides DAL client adapter implementations for the SLA service.
// All data access goes through pkg/dal QueryStruct sent via NATS to DAL service.
// [traces-to: US-INC-05.0.01, US-INC-05.0.02, US-INC-05.0.03, US-INC-05.0.04]
// [traces-to: US-INC-05.0.05, US-INC-05.0.06]
package dal

import (
	"context"
	"fmt"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/cache"
	"github.com/motadata/platform/pkg/dal"
)

const (
	tableBusinessHours = "business_hours_schedules"
	tableHolidays      = "holidays"
)

// BusinessHoursDALRepo implements ports.BusinessHoursRepository.
type BusinessHoursDALRepo struct {
	client *dal.Client
	l1     *cache.Cache
}

// NewBusinessHoursDALRepo creates a new BusinessHoursDALRepo.
func NewBusinessHoursDALRepo(client *dal.Client, l1 *cache.Cache) *BusinessHoursDALRepo {
	return &BusinessHoursDALRepo{client: client, l1: l1}
}

// Create creates a schedule.
func (r *BusinessHoursDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert(tableBusinessHours, data).WithReturning("id", "name", "timezone", "is_default", "version", "created_at")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create schedule: %w", err)
	}
	return marshalResult(result)
}

// GetByID retrieves a schedule with L1 cache check.
func (r *BusinessHoursDALRepo) GetByID(ctx context.Context, tenantID, scheduleID string) ([]byte, error) {
	if r.l1 != nil {
		if cached, ok := r.l1.Get(tenantID, tableBusinessHours, scheduleID); ok {
			return cached, nil
		}
	}
	qs := dal.NewSelect(tableBusinessHours, "id", "name", "timezone", "working_days", "is_default", "version", "is_deleted", "created_at", "updated_at").
		Where("id", "eq", scheduleID).
		Where("is_deleted", "eq", false).
		WithLimit(1)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get schedule: %w", err)
	}
	data, err := marshalResult(result)
	if err != nil {
		return nil, err
	}
	if r.l1 != nil && result.Total > 0 {
		_ = r.l1.Set(tenantID, tableBusinessHours, scheduleID, data, cache.DefaultTTL)
	}
	return data, nil
}

// Update modifies a schedule.
func (r *BusinessHoursDALRepo) Update(ctx context.Context, tenantID, scheduleID string, data map[string]interface{}, version int) ([]byte, error) {
	qs := dal.NewUpdate(tableBusinessHours, data).
		Where("id", "eq", scheduleID).
		Where("is_deleted", "eq", false)
	if version > 0 {
		qs = qs.Where("version", "eq", version)
		data["version"] = version + 1
	}
	qs.WithReturning("id", "name", "timezone", "is_default", "version", "updated_at")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal update schedule: %w", err)
	}
	if r.l1 != nil {
		r.l1.Delete(tenantID, tableBusinessHours, scheduleID)
	}
	return marshalResult(result)
}

// Delete soft-deletes a schedule.
func (r *BusinessHoursDALRepo) Delete(ctx context.Context, tenantID, scheduleID string) ([]byte, error) {
	qs := dal.NewSoftDelete(tableBusinessHours).
		Where("id", "eq", scheduleID)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal delete schedule: %w", err)
	}
	if r.l1 != nil {
		r.l1.Delete(tenantID, tableBusinessHours, scheduleID)
	}
	return marshalResult(result)
}

// List returns paginated schedules.
func (r *BusinessHoursDALRepo) List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	qs := dal.NewSelect(tableBusinessHours, "id", "name", "timezone", "is_default", "version", "created_at", "updated_at").
		Where("is_deleted", "eq", false).
		OrderByDesc("created_at").
		Page(page, pageSize)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list schedules: %w", err)
	}
	return marshalResult(result)
}

// GetByName retrieves a schedule by name.
func (r *BusinessHoursDALRepo) GetByName(ctx context.Context, tenantID, name string) ([]byte, error) {
	qs := dal.NewSelect(tableBusinessHours, "id").
		Where("name", "eq", name).
		Where("is_deleted", "eq", false).
		WithLimit(1)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get schedule by name: %w", err)
	}
	return marshalResult(result)
}

// HolidayDALRepo implements ports.HolidayRepository.
type HolidayDALRepo struct {
	client *dal.Client
}

// NewHolidayDALRepo creates a new HolidayDALRepo.
func NewHolidayDALRepo(client *dal.Client) *HolidayDALRepo {
	return &HolidayDALRepo{client: client}
}

// Create creates a holiday.
func (r *HolidayDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert(tableHolidays, data).WithReturning("id", "name", "date", "business_hours_id")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create holiday: %w", err)
	}
	return marshalResult(result)
}

// GetByID retrieves a holiday.
func (r *HolidayDALRepo) GetByID(ctx context.Context, tenantID, holidayID string) ([]byte, error) {
	qs := dal.NewSelect(tableHolidays, "id", "name", "date", "business_hours_id").
		Where("id", "eq", holidayID).
		Where("is_deleted", "eq", false).
		WithLimit(1)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get holiday: %w", err)
	}
	return marshalResult(result)
}

// Delete soft-deletes a holiday.
func (r *HolidayDALRepo) Delete(ctx context.Context, tenantID, holidayID string) ([]byte, error) {
	qs := dal.NewSoftDelete(tableHolidays).Where("id", "eq", holidayID)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal delete holiday: %w", err)
	}
	return marshalResult(result)
}

// ListBySchedule returns holidays for a schedule.
func (r *HolidayDALRepo) ListBySchedule(ctx context.Context, tenantID, scheduleID string, page, pageSize int) ([]byte, error) {
	qs := dal.NewSelect(tableHolidays, "id", "name", "date", "business_hours_id").
		Where("business_hours_id", "eq", scheduleID).
		Where("is_deleted", "eq", false).
		OrderByAsc("date").
		Page(page, pageSize)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list holidays: %w", err)
	}
	return marshalResult(result)
}

// GetByDate retrieves a holiday by schedule and date.
func (r *HolidayDALRepo) GetByDate(ctx context.Context, tenantID, scheduleID, date string) ([]byte, error) {
	qs := dal.NewSelect(tableHolidays, "id").
		Where("business_hours_id", "eq", scheduleID).
		Where("date", "eq", date).
		Where("is_deleted", "eq", false).
		WithLimit(1)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get holiday by date: %w", err)
	}
	return marshalResult(result)
}

func marshalResult(result *dal.Result) ([]byte, error) {
	if result == nil {
		return nil, nil
	}
	data, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("marshal result: %w", err)
	}
	return data, nil
}
