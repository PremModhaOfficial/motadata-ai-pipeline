// Package application tests for FilterPresetService.
// [traces-to: US-INC-01.3.06]
package application

import (
	"context"
	"testing"
)

// presetRepoMock is a test double for ports.FilterPresetRepository.
type presetRepoMock struct {
	createFn func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	deleteFn func(ctx context.Context, tenantID, presetID string) ([]byte, error)
	listFn   func(ctx context.Context, tenantID, userID string) ([]byte, error)
}

func (m *presetRepoMock) Create(ctx context.Context, tid string, data map[string]interface{}) ([]byte, error) {
	if m.createFn != nil {
		return m.createFn(ctx, tid, data)
	}
	return encodeResult(data), nil
}

func (m *presetRepoMock) Delete(ctx context.Context, tid, pid string) ([]byte, error) {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, tid, pid)
	}
	return encodeResult(nil), nil
}

func (m *presetRepoMock) List(ctx context.Context, tid, uid string) ([]byte, error) {
	if m.listFn != nil {
		return m.listFn(ctx, tid, uid)
	}
	return encodeResult(nil), nil
}

// [traces-to: US-INC-01.3.06/TS-03] Save filter preset with valid data.
func TestFilterPresetService_Save_Success(t *testing.T) {
	repo := &presetRepoMock{}
	pub := &mockPublisher{}
	svc := NewFilterPresetService(repo, pub)

	ctx := ctxWithTenant()
	data := map[string]interface{}{
		"name":    "Open Critical",
		"filters": `{"statuses":["open"],"priorities":["critical"]}`,
	}

	result, err := svc.Save(ctx, "tenant-1", data)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if result == nil {
		t.Fatal("Save() returned nil")
	}

	// Verify event published
	if len(pub.events) == 0 {
		t.Fatal("expected preset.created event to be published")
	}
	if pub.events[0].event.EventType != "incident.preset.created" {
		t.Errorf("event type = %q, want %q", pub.events[0].event.EventType, "incident.preset.created")
	}
}

// [traces-to: US-INC-01.3.06/TS-04] Save rejects missing name.
func TestFilterPresetService_Save_MissingName(t *testing.T) {
	svc := NewFilterPresetService(&presetRepoMock{}, &mockPublisher{})
	data := map[string]interface{}{
		"filters": `{"statuses":["open"]}`,
	}
	_, err := svc.Save(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("Save() should fail without name")
	}
}

// [traces-to: US-INC-01.3.06/TS-05] Save rejects missing filters payload.
func TestFilterPresetService_Save_MissingFilters(t *testing.T) {
	svc := NewFilterPresetService(&presetRepoMock{}, &mockPublisher{})
	data := map[string]interface{}{
		"name": "My Filter",
	}
	_, err := svc.Save(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("Save() should fail without filters")
	}
}

// [traces-to: US-INC-01.3.06/TS-06] List returns presets for current user.
func TestFilterPresetService_List(t *testing.T) {
	repo := &presetRepoMock{
		listFn: func(_ context.Context, _, uid string) ([]byte, error) {
			if uid != "user-1" {
				t.Errorf("List called with uid=%q, want %q", uid, "user-1")
			}
			return encodeResult(map[string]interface{}{"id": "p1", "name": "Test"}), nil
		},
	}
	svc := NewFilterPresetService(repo, &mockPublisher{})

	result, err := svc.List(ctxWithTenant(), "tenant-1")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if result == nil {
		t.Fatal("List() returned nil")
	}
}

// [traces-to: US-INC-01.3.06/TS-07] Delete publishes preset.deleted event.
func TestFilterPresetService_Delete(t *testing.T) {
	pub := &mockPublisher{}
	svc := NewFilterPresetService(&presetRepoMock{}, pub)

	_, err := svc.Delete(ctxWithTenant(), "tenant-1", "preset-1")
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if len(pub.events) == 0 {
		t.Fatal("expected preset.deleted event")
	}
	if pub.events[0].event.EventType != "incident.preset.deleted" {
		t.Errorf("event type = %q, want %q", pub.events[0].event.EventType, "incident.preset.deleted")
	}
}

// [traces-to: US-INC-01.3.06/TS-08] Delete rejects empty preset_id.
func TestFilterPresetService_Delete_EmptyID(t *testing.T) {
	svc := NewFilterPresetService(&presetRepoMock{}, &mockPublisher{})
	_, err := svc.Delete(ctxWithTenant(), "tenant-1", "")
	if err == nil {
		t.Error("Delete() should fail with empty preset_id")
	}
}
