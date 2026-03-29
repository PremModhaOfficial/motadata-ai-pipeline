// Package application tests for BusinessHoursService.
// [traces-to: US-INC-05.0.01/TS-02, US-INC-05.0.02/TS-02, US-INC-05.0.03/TS-02]
// [traces-to: US-INC-05.0.04/TS-02, US-INC-05.0.05/TS-02, US-INC-05.0.06/TS-02]
package application

import (
	"context"
	"errors"
	"testing"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/sla-service/internal/domain"
)

// --- Mock implementations for testing ---

type mockBHRepo struct {
	createFn     func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	getByIDFn    func(ctx context.Context, tenantID, id string) ([]byte, error)
	updateFn     func(ctx context.Context, tenantID, id string, data map[string]interface{}, version int) ([]byte, error)
	deleteFn     func(ctx context.Context, tenantID, id string) ([]byte, error)
	listFn       func(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
	getByNameFn  func(ctx context.Context, tenantID, name string) ([]byte, error)
}

func (m *mockBHRepo) Create(ctx context.Context, t string, d map[string]interface{}) ([]byte, error) {
	if m.createFn != nil {
		return m.createFn(ctx, t, d)
	}
	return emptyResult()
}
func (m *mockBHRepo) GetByID(ctx context.Context, t, id string) ([]byte, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, t, id)
	}
	return nil, nil
}
func (m *mockBHRepo) Update(ctx context.Context, t, id string, d map[string]interface{}, v int) ([]byte, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, t, id, d, v)
	}
	return emptyResult()
}
func (m *mockBHRepo) Delete(ctx context.Context, t, id string) ([]byte, error) {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, t, id)
	}
	return emptyResult()
}
func (m *mockBHRepo) List(ctx context.Context, t string, p, ps int) ([]byte, error) {
	if m.listFn != nil {
		return m.listFn(ctx, t, p, ps)
	}
	return emptyResult()
}
func (m *mockBHRepo) GetByName(ctx context.Context, t, n string) ([]byte, error) {
	if m.getByNameFn != nil {
		return m.getByNameFn(ctx, t, n)
	}
	return nil, nil
}

type mockHolidayRepo struct {
	createFn       func(ctx context.Context, t string, d map[string]interface{}) ([]byte, error)
	getByIDFn      func(ctx context.Context, t, id string) ([]byte, error)
	deleteFn       func(ctx context.Context, t, id string) ([]byte, error)
	listBySchedFn  func(ctx context.Context, t, sid string, p, ps int) ([]byte, error)
	getByDateFn    func(ctx context.Context, t, sid, date string) ([]byte, error)
}

func (m *mockHolidayRepo) Create(ctx context.Context, t string, d map[string]interface{}) ([]byte, error) {
	if m.createFn != nil {
		return m.createFn(ctx, t, d)
	}
	return emptyResult()
}
func (m *mockHolidayRepo) GetByID(ctx context.Context, t, id string) ([]byte, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, t, id)
	}
	return nil, nil
}
func (m *mockHolidayRepo) Delete(ctx context.Context, t, id string) ([]byte, error) {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, t, id)
	}
	return emptyResult()
}
func (m *mockHolidayRepo) ListBySchedule(ctx context.Context, t, sid string, p, ps int) ([]byte, error) {
	if m.listBySchedFn != nil {
		return m.listBySchedFn(ctx, t, sid, p, ps)
	}
	return emptyResult()
}
func (m *mockHolidayRepo) GetByDate(ctx context.Context, t, sid, date string) ([]byte, error) {
	if m.getByDateFn != nil {
		return m.getByDateFn(ctx, t, sid, date)
	}
	return nil, nil
}

type mockPolicyRepo struct {
	createFn       func(ctx context.Context, t string, d map[string]interface{}) ([]byte, error)
	getByIDFn      func(ctx context.Context, t, id string) ([]byte, error)
	updateFn       func(ctx context.Context, t, id string, d map[string]interface{}, v int) ([]byte, error)
	deleteFn       func(ctx context.Context, t, id string) ([]byte, error)
	listFn         func(ctx context.Context, t string, p, ps int) ([]byte, error)
	getDefaultFn   func(ctx context.Context, t string) ([]byte, error)
	getByNameFn    func(ctx context.Context, t, n string) ([]byte, error)
	getByBHIDFn    func(ctx context.Context, t, bhID string) ([]byte, error)
}

func (m *mockPolicyRepo) Create(ctx context.Context, t string, d map[string]interface{}) ([]byte, error) {
	if m.createFn != nil {
		return m.createFn(ctx, t, d)
	}
	return emptyResult()
}
func (m *mockPolicyRepo) GetByID(ctx context.Context, t, id string) ([]byte, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, t, id)
	}
	return nil, nil
}
func (m *mockPolicyRepo) Update(ctx context.Context, t, id string, d map[string]interface{}, v int) ([]byte, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, t, id, d, v)
	}
	return emptyResult()
}
func (m *mockPolicyRepo) Delete(ctx context.Context, t, id string) ([]byte, error) {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, t, id)
	}
	return emptyResult()
}
func (m *mockPolicyRepo) List(ctx context.Context, t string, p, ps int) ([]byte, error) {
	if m.listFn != nil {
		return m.listFn(ctx, t, p, ps)
	}
	return emptyResult()
}
func (m *mockPolicyRepo) GetDefault(ctx context.Context, t string) ([]byte, error) {
	if m.getDefaultFn != nil {
		return m.getDefaultFn(ctx, t)
	}
	return nil, nil
}
func (m *mockPolicyRepo) GetByName(ctx context.Context, t, n string) ([]byte, error) {
	if m.getByNameFn != nil {
		return m.getByNameFn(ctx, t, n)
	}
	return nil, nil
}
func (m *mockPolicyRepo) GetByBusinessHoursID(ctx context.Context, t, bhID string) ([]byte, error) {
	if m.getByBHIDFn != nil {
		return m.getByBHIDFn(ctx, t, bhID)
	}
	return nil, nil
}

type mockPublisher struct {
	events []string
}

func (m *mockPublisher) PublishEvent(_ context.Context, subject string, _ *natspkg.NATSEvent) error {
	m.events = append(m.events, subject)
	return nil
}

func emptyResult() ([]byte, error) {
	r := dal.Result{Columns: []string{}, Rows: [][]interface{}{}, Total: 0}
	data, _ := msgpack.Marshal(r)
	return data, nil
}

func resultWithRow(columns []string, row []interface{}) ([]byte, error) {
	r := dal.Result{Columns: columns, Rows: [][]interface{}{row}, Total: 1}
	data, _ := msgpack.Marshal(r)
	return data, nil
}

// --- Tests ---

func TestBusinessHoursService_Create_Success(t *testing.T) {
	// [traces-to: US-INC-05.0.01/TS-02]
	pub := &mockPublisher{}
	svc := NewBusinessHoursService(&mockBHRepo{}, &mockHolidayRepo{}, &mockPolicyRepo{}, pub)

	data := map[string]interface{}{
		"name":         "Standard Hours",
		"timezone":     "UTC",
		"working_days": []interface{}{
			map[string]interface{}{"day": 1, "start": "09:00", "end": "17:00"},
		},
	}

	result, err := svc.Create(context.Background(), "tenant-1", data)
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if result == nil {
		t.Fatal("Create() returned nil result")
	}
	if len(pub.events) != 1 {
		t.Errorf("expected 1 event, got %d", len(pub.events))
	}
}

func TestBusinessHoursService_Create_InvalidName(t *testing.T) {
	// [traces-to: US-INC-05.0.01/TS-02]
	svc := NewBusinessHoursService(&mockBHRepo{}, &mockHolidayRepo{}, &mockPolicyRepo{}, &mockPublisher{})

	data := map[string]interface{}{
		"timezone": "UTC",
	}

	_, err := svc.Create(context.Background(), "tenant-1", data)
	if err == nil {
		t.Fatal("Create() expected error for missing name")
	}
}

func TestBusinessHoursService_Create_DuplicateName(t *testing.T) {
	// [traces-to: US-INC-05.0.01/TS-02]
	bhRepo := &mockBHRepo{
		getByNameFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return resultWithRow([]string{"id"}, []interface{}{"existing-id"})
		},
	}
	svc := NewBusinessHoursService(bhRepo, &mockHolidayRepo{}, &mockPolicyRepo{}, &mockPublisher{})

	data := map[string]interface{}{
		"name":     "Existing",
		"timezone": "UTC",
		"working_days": []interface{}{
			map[string]interface{}{"day": 1, "start": "09:00", "end": "17:00"},
		},
	}

	_, err := svc.Create(context.Background(), "tenant-1", data)
	if !errors.Is(err, domain.ErrDuplicateName) {
		t.Errorf("Create() error = %v, want ErrDuplicateName", err)
	}
}

func TestBusinessHoursService_Get_NotFound(t *testing.T) {
	// [traces-to: US-INC-05.0.04/TS-02]
	svc := NewBusinessHoursService(&mockBHRepo{}, &mockHolidayRepo{}, &mockPolicyRepo{}, &mockPublisher{})

	_, err := svc.Get(context.Background(), "tenant-1", "non-existent")
	if !errors.Is(err, domain.ErrBusinessHoursNotFound) {
		t.Errorf("Get() error = %v, want ErrBusinessHoursNotFound", err)
	}
}

func TestBusinessHoursService_Delete_InUse(t *testing.T) {
	// [traces-to: US-INC-05.0.05/TS-02]
	policyRepo := &mockPolicyRepo{
		getByBHIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return resultWithRow([]string{"id"}, []interface{}{"policy-1"})
		},
	}
	svc := NewBusinessHoursService(&mockBHRepo{}, &mockHolidayRepo{}, policyRepo, &mockPublisher{})

	err := svc.Delete(context.Background(), "tenant-1", "bh-1")
	if !errors.Is(err, domain.ErrScheduleInUse) {
		t.Errorf("Delete() error = %v, want ErrScheduleInUse", err)
	}
}

func TestBusinessHoursService_AddHoliday_DuplicateDate(t *testing.T) {
	// [traces-to: US-INC-05.0.03/TS-02]
	bhRepo := &mockBHRepo{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return resultWithRow([]string{"id"}, []interface{}{"bh-1"})
		},
	}
	holidayRepo := &mockHolidayRepo{
		getByDateFn: func(_ context.Context, _, _, _ string) ([]byte, error) {
			return resultWithRow([]string{"id"}, []interface{}{"existing-holiday"})
		},
	}
	svc := NewBusinessHoursService(bhRepo, holidayRepo, &mockPolicyRepo{}, &mockPublisher{})

	data := map[string]interface{}{
		"name": "Duplicate",
		"date": "2026-01-01",
	}

	_, err := svc.AddHoliday(context.Background(), "tenant-1", "bh-1", data)
	if !errors.Is(err, domain.ErrDuplicateHoliday) {
		t.Errorf("AddHoliday() error = %v, want ErrDuplicateHoliday", err)
	}
}

func TestBusinessHoursService_AddHoliday_Success(t *testing.T) {
	// [traces-to: US-INC-05.0.03/TS-02]
	bhRepo := &mockBHRepo{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return resultWithRow([]string{"id"}, []interface{}{"bh-1"})
		},
	}
	pub := &mockPublisher{}
	svc := NewBusinessHoursService(bhRepo, &mockHolidayRepo{}, &mockPolicyRepo{}, pub)

	data := map[string]interface{}{
		"name": "New Year",
		"date": "2026-01-01",
	}

	result, err := svc.AddHoliday(context.Background(), "tenant-1", "bh-1", data)
	if err != nil {
		t.Fatalf("AddHoliday() error: %v", err)
	}
	if result == nil {
		t.Fatal("AddHoliday() returned nil result")
	}
}

func TestBusinessHoursService_List(t *testing.T) {
	// [traces-to: US-INC-05.0.06/TS-02]
	svc := NewBusinessHoursService(&mockBHRepo{}, &mockHolidayRepo{}, &mockPolicyRepo{}, &mockPublisher{})

	result, err := svc.List(context.Background(), "tenant-1", 1, 20)
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if result == nil {
		t.Fatal("List() returned nil")
	}
}
