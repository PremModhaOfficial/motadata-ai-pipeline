// Package application tests for SLAPolicyService.
// [traces-to: US-INC-05.1.01/TS-02, US-INC-05.1.02/TS-02, US-INC-05.1.03/TS-02]
// [traces-to: US-INC-05.1.04/TS-02, US-INC-05.1.05/TS-02, US-INC-05.1.06/TS-02]
package application

import (
	"context"
	"errors"
	"testing"

	"github.com/motadata/platform/services/sla-service/internal/domain"
)

type mockTargetRepo struct {
	createFn       func(ctx context.Context, t string, d map[string]interface{}) ([]byte, error)
	getByIDFn      func(ctx context.Context, t, id string) ([]byte, error)
	updateFn       func(ctx context.Context, t, id string, d map[string]interface{}, v int) ([]byte, error)
	deleteFn       func(ctx context.Context, t, id string) ([]byte, error)
	listByPolFn    func(ctx context.Context, t, pid string) ([]byte, error)
	getByPPFn      func(ctx context.Context, t, pid, pri string) ([]byte, error)
}

func (m *mockTargetRepo) Create(ctx context.Context, t string, d map[string]interface{}) ([]byte, error) {
	if m.createFn != nil {
		return m.createFn(ctx, t, d)
	}
	return emptyResult()
}
func (m *mockTargetRepo) GetByID(ctx context.Context, t, id string) ([]byte, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, t, id)
	}
	return nil, nil
}
func (m *mockTargetRepo) Update(ctx context.Context, t, id string, d map[string]interface{}, v int) ([]byte, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, t, id, d, v)
	}
	return emptyResult()
}
func (m *mockTargetRepo) Delete(ctx context.Context, t, id string) ([]byte, error) {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, t, id)
	}
	return emptyResult()
}
func (m *mockTargetRepo) ListByPolicy(ctx context.Context, t, pid string) ([]byte, error) {
	if m.listByPolFn != nil {
		return m.listByPolFn(ctx, t, pid)
	}
	return emptyResult()
}
func (m *mockTargetRepo) GetByPolicyAndPriority(ctx context.Context, t, pid, pri string) ([]byte, error) {
	if m.getByPPFn != nil {
		return m.getByPPFn(ctx, t, pid, pri)
	}
	return nil, nil
}

func TestSLAPolicyService_CreatePolicy_Success(t *testing.T) {
	// [traces-to: US-INC-05.1.01/TS-02]
	pub := &mockPublisher{}
	svc := NewSLAPolicyService(&mockPolicyRepo{}, &mockTargetRepo{}, pub)

	data := map[string]interface{}{
		"name":          "Default SLA",
		"schedule_type": "24x7",
	}

	result, err := svc.CreatePolicy(context.Background(), "tenant-1", data)
	if err != nil {
		t.Fatalf("CreatePolicy() error: %v", err)
	}
	if result == nil {
		t.Fatal("CreatePolicy() returned nil")
	}
	if len(pub.events) != 1 {
		t.Errorf("expected 1 event, got %d", len(pub.events))
	}
}

func TestSLAPolicyService_CreatePolicy_ValidationError(t *testing.T) {
	// [traces-to: US-INC-05.1.01/TS-02]
	svc := NewSLAPolicyService(&mockPolicyRepo{}, &mockTargetRepo{}, &mockPublisher{})

	tests := []struct {
		name string
		data map[string]interface{}
	}{
		{"missing name", map[string]interface{}{"schedule_type": "24x7"}},
		{"invalid schedule type", map[string]interface{}{"name": "Test", "schedule_type": "invalid"}},
		{"bh without id", map[string]interface{}{"name": "Test", "schedule_type": "business_hours"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.CreatePolicy(context.Background(), "tenant-1", tt.data)
			if err == nil {
				t.Error("expected validation error")
			}
		})
	}
}

func TestSLAPolicyService_CreatePolicy_DuplicateName(t *testing.T) {
	// [traces-to: US-INC-05.1.01/TS-02]
	policyRepo := &mockPolicyRepo{
		getByNameFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return resultWithRow([]string{"id"}, []interface{}{"existing"})
		},
	}
	svc := NewSLAPolicyService(policyRepo, &mockTargetRepo{}, &mockPublisher{})

	data := map[string]interface{}{
		"name":          "Duplicate",
		"schedule_type": "24x7",
	}

	_, err := svc.CreatePolicy(context.Background(), "tenant-1", data)
	if !errors.Is(err, domain.ErrDuplicateName) {
		t.Errorf("CreatePolicy() error = %v, want ErrDuplicateName", err)
	}
}

func TestSLAPolicyService_CreatePolicy_BusinessHoursLink(t *testing.T) {
	// [traces-to: US-INC-05.1.04/TS-02]
	pub := &mockPublisher{}
	svc := NewSLAPolicyService(&mockPolicyRepo{}, &mockTargetRepo{}, pub)

	data := map[string]interface{}{
		"name":              "BH Policy",
		"schedule_type":     "business_hours",
		"business_hours_id": "bh-123",
	}

	result, err := svc.CreatePolicy(context.Background(), "tenant-1", data)
	if err != nil {
		t.Fatalf("CreatePolicy() error: %v", err)
	}
	if result == nil {
		t.Fatal("returned nil")
	}
}

func TestSLAPolicyService_GetPolicy_NotFound(t *testing.T) {
	// [traces-to: US-INC-05.1.01/TS-02]
	svc := NewSLAPolicyService(&mockPolicyRepo{}, &mockTargetRepo{}, &mockPublisher{})

	_, err := svc.GetPolicy(context.Background(), "tenant-1", "non-existent")
	if !errors.Is(err, domain.ErrPolicyNotFound) {
		t.Errorf("GetPolicy() error = %v, want ErrPolicyNotFound", err)
	}
}

func TestSLAPolicyService_SetTarget_Success(t *testing.T) {
	// [traces-to: US-INC-05.1.01/TS-02, US-INC-05.1.02/TS-02]
	pub := &mockPublisher{}
	svc := NewSLAPolicyService(&mockPolicyRepo{}, &mockTargetRepo{}, pub)

	data := map[string]interface{}{
		"policy_id":              "pol-1",
		"priority":               "P1",
		"response_time_minutes":  30,
		"resolution_time_minutes": 240,
		"warning_threshold_pct":  80,
		"critical_threshold_pct": 90,
	}

	result, err := svc.SetTarget(context.Background(), "tenant-1", data)
	if err != nil {
		t.Fatalf("SetTarget() error: %v", err)
	}
	if result == nil {
		t.Fatal("SetTarget() returned nil")
	}
	if len(pub.events) != 1 {
		t.Errorf("expected 1 event, got %d", len(pub.events))
	}
}

func TestSLAPolicyService_SetTarget_DefaultThresholds(t *testing.T) {
	// [traces-to: US-INC-05.1.03/TS-02]
	svc := NewSLAPolicyService(&mockPolicyRepo{}, &mockTargetRepo{}, &mockPublisher{})

	// Omit threshold values -> should use defaults (80/90)
	data := map[string]interface{}{
		"policy_id":               "pol-1",
		"priority":                "P2",
		"response_time_minutes":   60,
		"resolution_time_minutes": 480,
	}

	result, err := svc.SetTarget(context.Background(), "tenant-1", data)
	if err != nil {
		t.Fatalf("SetTarget() error: %v", err)
	}
	if result == nil {
		t.Fatal("SetTarget() returned nil")
	}
}

func TestSLAPolicyService_SetTarget_ValidationError(t *testing.T) {
	// [traces-to: US-INC-05.1.01/TS-02]
	svc := NewSLAPolicyService(&mockPolicyRepo{}, &mockTargetRepo{}, &mockPublisher{})

	data := map[string]interface{}{
		"policy_id":               "pol-1",
		"priority":                "P5", // invalid
		"response_time_minutes":   30,
		"resolution_time_minutes": 240,
	}

	_, err := svc.SetTarget(context.Background(), "tenant-1", data)
	if err == nil {
		t.Error("expected validation error for invalid priority")
	}
}

func TestSLAPolicyService_SetTarget_Upsert(t *testing.T) {
	// [traces-to: US-INC-05.1.02/TS-02]
	updated := false
	targetRepo := &mockTargetRepo{
		getByPPFn: func(_ context.Context, _, _, _ string) ([]byte, error) {
			return resultWithRow([]string{"id", "version"}, []interface{}{"target-1", 1})
		},
		updateFn: func(_ context.Context, _, _ string, _ map[string]interface{}, _ int) ([]byte, error) {
			updated = true
			return emptyResult()
		},
	}
	svc := NewSLAPolicyService(&mockPolicyRepo{}, targetRepo, &mockPublisher{})

	data := map[string]interface{}{
		"policy_id":               "pol-1",
		"priority":                "P1",
		"response_time_minutes":   15,
		"resolution_time_minutes": 120,
		"warning_threshold_pct":   80,
		"critical_threshold_pct":  90,
	}

	_, err := svc.SetTarget(context.Background(), "tenant-1", data)
	if err != nil {
		t.Fatalf("SetTarget() error: %v", err)
	}
	if !updated {
		t.Error("expected update to be called for existing target")
	}
}

func TestSLAPolicyService_GetTargetsSummary(t *testing.T) {
	// [traces-to: US-INC-05.1.05/TS-02]
	svc := NewSLAPolicyService(&mockPolicyRepo{}, &mockTargetRepo{}, &mockPublisher{})

	result, err := svc.GetTargetsSummary(context.Background(), "tenant-1", "pol-1")
	if err != nil {
		t.Fatalf("GetTargetsSummary() error: %v", err)
	}
	if result == nil {
		t.Fatal("GetTargetsSummary() returned nil")
	}
}
