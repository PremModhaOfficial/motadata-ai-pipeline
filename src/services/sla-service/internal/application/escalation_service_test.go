// Package application tests for EscalationService.
// [traces-to: US-INC-05.3.01/TS-02, US-INC-05.3.02/TS-02, US-INC-05.3.03/TS-02]
// [traces-to: US-INC-05.3.04/TS-02, US-INC-05.3.05/TS-02, US-INC-05.3.06/TS-02]
// [traces-to: US-INC-05.3.07/TS-02, US-INC-05.3.08/TS-02, US-INC-05.3.09/TS-02]
package application

import (
	"context"
	"errors"
	"testing"

	"github.com/motadata/platform/services/sla-service/internal/domain"
)

type mockEscRepo struct {
	createFn    func(ctx context.Context, t string, d map[string]interface{}) ([]byte, error)
	getByIDFn   func(ctx context.Context, t, id string) ([]byte, error)
	updateFn    func(ctx context.Context, t, id string, d map[string]interface{}, v int) ([]byte, error)
	deleteFn    func(ctx context.Context, t, id string) ([]byte, error)
	listByPolFn func(ctx context.Context, t, pid string, p, ps int) ([]byte, error)
	listByPriFn func(ctx context.Context, t, pri string, p, ps int) ([]byte, error)
}

func (m *mockEscRepo) Create(ctx context.Context, t string, d map[string]interface{}) ([]byte, error) {
	if m.createFn != nil {
		return m.createFn(ctx, t, d)
	}
	return emptyResult()
}
func (m *mockEscRepo) GetByID(ctx context.Context, t, id string) ([]byte, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, t, id)
	}
	return nil, nil
}
func (m *mockEscRepo) Update(ctx context.Context, t, id string, d map[string]interface{}, v int) ([]byte, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, t, id, d, v)
	}
	return emptyResult()
}
func (m *mockEscRepo) Delete(ctx context.Context, t, id string) ([]byte, error) {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, t, id)
	}
	return emptyResult()
}
func (m *mockEscRepo) ListByPolicy(ctx context.Context, t, pid string, p, ps int) ([]byte, error) {
	if m.listByPolFn != nil {
		return m.listByPolFn(ctx, t, pid, p, ps)
	}
	return emptyResult()
}
func (m *mockEscRepo) ListByPriority(ctx context.Context, t, pri string, p, ps int) ([]byte, error) {
	if m.listByPriFn != nil {
		return m.listByPriFn(ctx, t, pri, p, ps)
	}
	return emptyResult()
}

func TestEscalationService_Create_Success(t *testing.T) {
	// [traces-to: US-INC-05.3.01/TS-02]
	pub := &mockPublisher{}
	svc := NewEscalationService(&mockEscRepo{}, pub)

	data := map[string]interface{}{
		"name":      "P1 Response Escalation",
		"policy_id": "pol-1",
		"priority":  "P1",
		"levels": []interface{}{
			map[string]interface{}{
				"level_order":    1,
				"threshold_type": "percentage",
				"threshold_pct":  75,
				"action_type":    "notify",
				"recipient_ids":  []interface{}{"user-1"},
			},
		},
	}

	result, err := svc.Create(context.Background(), "tenant-1", data)
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if result == nil {
		t.Fatal("Create() returned nil")
	}
	if len(pub.events) != 1 {
		t.Errorf("expected 1 event, got %d", len(pub.events))
	}
}

func TestEscalationService_Create_ValidationError(t *testing.T) {
	// [traces-to: US-INC-05.3.01/TS-02]
	svc := NewEscalationService(&mockEscRepo{}, &mockPublisher{})

	tests := []struct {
		name string
		data map[string]interface{}
	}{
		{"missing name", map[string]interface{}{"policy_id": "pol-1", "priority": "P1", "levels": []interface{}{map[string]interface{}{"level_order": 1, "threshold_type": "percentage", "threshold_pct": 75, "action_type": "notify"}}}},
		{"missing policy", map[string]interface{}{"name": "Test", "priority": "P1", "levels": []interface{}{map[string]interface{}{"level_order": 1, "threshold_type": "percentage", "threshold_pct": 75, "action_type": "notify"}}}},
		{"no levels", map[string]interface{}{"name": "Test", "policy_id": "pol-1", "priority": "P1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), "tenant-1", tt.data)
			if err == nil {
				t.Error("expected validation error")
			}
		})
	}
}

func TestEscalationService_Create_MultipleLevels(t *testing.T) {
	// [traces-to: US-INC-05.3.06/TS-02]
	pub := &mockPublisher{}
	svc := NewEscalationService(&mockEscRepo{}, pub)

	data := map[string]interface{}{
		"name":      "Multi-level",
		"policy_id": "pol-1",
		"priority":  "P1",
		"levels": []interface{}{
			map[string]interface{}{"level_order": 1, "threshold_type": "percentage", "threshold_pct": 50, "action_type": "notify"},
			map[string]interface{}{"level_order": 2, "threshold_type": "percentage", "threshold_pct": 75, "action_type": "reassign"},
			map[string]interface{}{"level_order": 3, "threshold_type": "on_breach", "action_type": "notify_manager"},
		},
	}

	result, err := svc.Create(context.Background(), "tenant-1", data)
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if result == nil {
		t.Fatal("Create() returned nil")
	}
}

func TestEscalationService_Get_NotFound(t *testing.T) {
	// [traces-to: US-INC-05.3.07/TS-02]
	svc := NewEscalationService(&mockEscRepo{}, &mockPublisher{})

	_, err := svc.Get(context.Background(), "tenant-1", "non-existent")
	if !errors.Is(err, domain.ErrEscalationNotFound) {
		t.Errorf("Get() error = %v, want ErrEscalationNotFound", err)
	}
}

func TestEscalationService_Update_Success(t *testing.T) {
	// [traces-to: US-INC-05.3.07/TS-02]
	escRepo := &mockEscRepo{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return resultWithRow([]string{"id", "name"}, []interface{}{"rule-1", "Existing"})
		},
	}
	pub := &mockPublisher{}
	svc := NewEscalationService(escRepo, pub)

	data := map[string]interface{}{
		"name": "Updated Rule",
	}

	result, err := svc.Update(context.Background(), "tenant-1", "rule-1", data, 1)
	if err != nil {
		t.Fatalf("Update() error: %v", err)
	}
	if result == nil {
		t.Fatal("Update() returned nil")
	}
	if len(pub.events) != 1 {
		t.Errorf("expected 1 event, got %d", len(pub.events))
	}
}

func TestEscalationService_Delete_Success(t *testing.T) {
	// [traces-to: US-INC-05.3.08/TS-02]
	escRepo := &mockEscRepo{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return resultWithRow([]string{"id"}, []interface{}{"rule-1"})
		},
	}
	pub := &mockPublisher{}
	svc := NewEscalationService(escRepo, pub)

	err := svc.Delete(context.Background(), "tenant-1", "rule-1")
	if err != nil {
		t.Fatalf("Delete() error: %v", err)
	}
	if len(pub.events) != 1 {
		t.Errorf("expected 1 event, got %d", len(pub.events))
	}
}

func TestEscalationService_Activate(t *testing.T) {
	// [traces-to: US-INC-05.3.08/TS-02]
	escRepo := &mockEscRepo{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return resultWithRow([]string{"id"}, []interface{}{"rule-1"})
		},
	}
	svc := NewEscalationService(escRepo, &mockPublisher{})

	result, err := svc.Activate(context.Background(), "tenant-1", "rule-1", 1)
	if err != nil {
		t.Fatalf("Activate() error: %v", err)
	}
	if result == nil {
		t.Fatal("Activate() returned nil")
	}
}

func TestEscalationService_Deactivate(t *testing.T) {
	// [traces-to: US-INC-05.3.08/TS-02]
	escRepo := &mockEscRepo{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return resultWithRow([]string{"id"}, []interface{}{"rule-1"})
		},
	}
	svc := NewEscalationService(escRepo, &mockPublisher{})

	result, err := svc.Deactivate(context.Background(), "tenant-1", "rule-1", 1)
	if err != nil {
		t.Fatalf("Deactivate() error: %v", err)
	}
	if result == nil {
		t.Fatal("Deactivate() returned nil")
	}
}

func TestEscalationService_Reorder(t *testing.T) {
	// [traces-to: US-INC-05.3.06/TS-02]
	svc := NewEscalationService(&mockEscRepo{}, &mockPublisher{})

	orders := map[string]int{
		"rule-1": 2,
		"rule-2": 1,
	}

	err := svc.Reorder(context.Background(), "tenant-1", orders)
	if err != nil {
		t.Fatalf("Reorder() error: %v", err)
	}
}

func TestEscalationService_ListByPolicy(t *testing.T) {
	// [traces-to: US-INC-05.3.09/TS-02]
	svc := NewEscalationService(&mockEscRepo{}, &mockPublisher{})

	result, err := svc.ListByPolicy(context.Background(), "tenant-1", "pol-1", 1, 20)
	if err != nil {
		t.Fatalf("ListByPolicy() error: %v", err)
	}
	if result == nil {
		t.Fatal("returned nil")
	}
}

func TestEscalationService_ListByPriority(t *testing.T) {
	// [traces-to: US-INC-05.3.09/TS-02]
	svc := NewEscalationService(&mockEscRepo{}, &mockPublisher{})

	result, err := svc.ListByPriority(context.Background(), "tenant-1", "P1", 1, 20)
	if err != nil {
		t.Fatalf("ListByPriority() error: %v", err)
	}
	if result == nil {
		t.Fatal("returned nil")
	}
}
