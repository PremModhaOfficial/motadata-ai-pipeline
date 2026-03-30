// Package application tests for CategoryService.
// [traces-to: US-INC-02.1.01, US-INC-02.1.02, US-INC-02.1.03, US-INC-02.1.04, US-INC-02.1.05]
package application

import (
	"context"
	"errors"
	"testing"

	"github.com/motadata/platform/services/incident-service/internal/domain"
)

// mockCategoryRepo is a test double for ports.CategoryRepository.
type mockCategoryRepo struct {
	createFn       func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	getByIDFn      func(ctx context.Context, tenantID, id string) ([]byte, error)
	updateFn       func(ctx context.Context, tenantID, id string, data map[string]interface{}, version int) ([]byte, error)
	deleteFn       func(ctx context.Context, tenantID, id string) ([]byte, error)
	listFn         func(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
	treeFn         func(ctx context.Context, tenantID string) ([]byte, error)
	countChildFn   func(ctx context.Context, tenantID, categoryID string) (int, error)
	getDefaultFn   func(ctx context.Context, tenantID string) ([]byte, error)
}

func (m *mockCategoryRepo) Create(ctx context.Context, tid string, data map[string]interface{}) ([]byte, error) {
	if m.createFn != nil { return m.createFn(ctx, tid, data) }
	return encodeResult(data), nil
}
func (m *mockCategoryRepo) GetByID(ctx context.Context, tid, id string) ([]byte, error) {
	if m.getByIDFn != nil { return m.getByIDFn(ctx, tid, id) }
	return encodeResult(nil), nil
}
func (m *mockCategoryRepo) Update(ctx context.Context, tid, id string, data map[string]interface{}, v int) ([]byte, error) {
	if m.updateFn != nil { return m.updateFn(ctx, tid, id, data, v) }
	return encodeResult(data), nil
}
func (m *mockCategoryRepo) Delete(ctx context.Context, tid, id string) ([]byte, error) {
	if m.deleteFn != nil { return m.deleteFn(ctx, tid, id) }
	return encodeResult(nil), nil
}
func (m *mockCategoryRepo) List(ctx context.Context, tid string, p, ps int) ([]byte, error) {
	if m.listFn != nil { return m.listFn(ctx, tid, p, ps) }
	return encodeResult(nil), nil
}
func (m *mockCategoryRepo) Tree(ctx context.Context, tid string) ([]byte, error) {
	if m.treeFn != nil { return m.treeFn(ctx, tid) }
	return encodeResult(nil), nil
}
func (m *mockCategoryRepo) CountChildren(ctx context.Context, tid, cid string) (int, error) {
	if m.countChildFn != nil { return m.countChildFn(ctx, tid, cid) }
	return 0, nil
}
func (m *mockCategoryRepo) GetDefault(ctx context.Context, tid string) ([]byte, error) {
	if m.getDefaultFn != nil { return m.getDefaultFn(ctx, tid) }
	return encodeResult(nil), nil
}

// [traces-to: US-INC-02.1.01/TS-03] Create category with valid data.
func TestCategoryService_Create_Success(t *testing.T) {
	catRepo := &mockCategoryRepo{}
	incRepo := &mockIncidentRepo{}
	pub := &mockPublisher{}
	svc := NewCategoryService(catRepo, incRepo, pub)

	data := map[string]interface{}{
		"name":        "Network",
		"description": "Network issues",
	}

	result, err := svc.Create(ctxWithTenant(), "tenant-1", data)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if result == nil {
		t.Fatal("Create() returned nil result")
	}

	// Should publish event
	if len(pub.events) == 0 {
		t.Fatal("expected category.created event to be published")
	}
	if pub.events[0].event.EventType != "incident.category.created" {
		t.Errorf("event type = %q, want %q", pub.events[0].event.EventType, "incident.category.created")
	}
}

// [traces-to: US-INC-02.1.01/TS-04] Create category with missing name fails.
func TestCategoryService_Create_MissingName(t *testing.T) {
	svc := NewCategoryService(&mockCategoryRepo{}, &mockIncidentRepo{}, &mockPublisher{})
	_, err := svc.Create(ctxWithTenant(), "tenant-1", map[string]interface{}{})
	if err == nil {
		t.Error("Create() should fail without name")
	}
}

// [traces-to: US-INC-02.1.01/TS-05] Create category with parent validates parent exists.
func TestCategoryService_Create_WithParent_Valid(t *testing.T) {
	catRepo := &mockCategoryRepo{
		getByIDFn: func(_ context.Context, _, id string) ([]byte, error) {
			if id == "parent-1" {
				return encodeResult(map[string]interface{}{"id": "parent-1"}), nil
			}
			return nil, nil
		},
	}
	svc := NewCategoryService(catRepo, &mockIncidentRepo{}, &mockPublisher{})

	data := map[string]interface{}{
		"name":      "Sub-Network",
		"parent_id": "parent-1",
	}
	_, err := svc.Create(ctxWithTenant(), "tenant-1", data)
	if err != nil {
		t.Fatalf("Create() with valid parent error = %v", err)
	}
}

// [traces-to: US-INC-02.1.01/TS-06] Create category with non-existent parent fails.
func TestCategoryService_Create_WithParent_NotFound(t *testing.T) {
	catRepo := &mockCategoryRepo{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return nil, errors.New("not found")
		},
	}
	svc := NewCategoryService(catRepo, &mockIncidentRepo{}, &mockPublisher{})

	data := map[string]interface{}{
		"name":      "Sub-Network",
		"parent_id": "nonexistent",
	}
	_, err := svc.Create(ctxWithTenant(), "tenant-1", data)
	if err == nil {
		t.Error("Create() should fail with non-existent parent")
	}
}

// [traces-to: US-INC-02.1.03/TS-01] Delete category with no children and no incidents succeeds.
func TestCategoryService_Delete_Success(t *testing.T) {
	catRepo := &mockCategoryRepo{
		countChildFn: func(_ context.Context, _, _ string) (int, error) { return 0, nil },
	}
	incRepo := &mockIncidentRepo{
		countByCategoryFn: func(_ context.Context, _, _ string) (int, error) { return 0, nil },
	}
	pub := &mockPublisher{}
	svc := NewCategoryService(catRepo, incRepo, pub)

	err := svc.Delete(ctxWithTenant(), "tenant-1", "cat-1")
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Should publish deleted event
	if len(pub.events) == 0 {
		t.Fatal("expected category.deleted event")
	}
}

// [traces-to: US-INC-02.1.03/TS-02] Delete category with children fails.
func TestCategoryService_Delete_HasChildren(t *testing.T) {
	catRepo := &mockCategoryRepo{
		countChildFn: func(_ context.Context, _, _ string) (int, error) { return 2, nil },
	}
	svc := NewCategoryService(catRepo, &mockIncidentRepo{}, &mockPublisher{})

	err := svc.Delete(ctxWithTenant(), "tenant-1", "cat-1")
	if err == nil {
		t.Error("Delete() should fail when category has children")
	}
	if !errors.Is(err, domain.ErrCategoryHasChildren) {
		t.Errorf("Delete() error = %v, want ErrCategoryHasChildren", err)
	}
}

// [traces-to: US-INC-02.1.03/TS-03] Delete category with linked incidents fails.
func TestCategoryService_Delete_HasIncidents(t *testing.T) {
	catRepo := &mockCategoryRepo{
		countChildFn: func(_ context.Context, _, _ string) (int, error) { return 0, nil },
	}
	incRepo := &mockIncidentRepo{
		countByCategoryFn: func(_ context.Context, _, _ string) (int, error) { return 5, nil },
	}
	svc := NewCategoryService(catRepo, incRepo, &mockPublisher{})

	err := svc.Delete(ctxWithTenant(), "tenant-1", "cat-1")
	if err == nil {
		t.Error("Delete() should fail when category has incidents")
	}
	if !errors.Is(err, domain.ErrCategoryHasIncidents) {
		t.Errorf("Delete() error = %v, want ErrCategoryHasIncidents", err)
	}
}

// [traces-to: US-INC-02.1.04/TS-01] Tree retrieves all active categories.
func TestCategoryService_Tree(t *testing.T) {
	catRepo := &mockCategoryRepo{
		treeFn: func(_ context.Context, _ string) ([]byte, error) {
			return encodeResult(map[string]interface{}{"id": "cat-1", "name": "Root"}), nil
		},
	}
	svc := NewCategoryService(catRepo, &mockIncidentRepo{}, &mockPublisher{})

	result, err := svc.Tree(ctxWithTenant(), "tenant-1")
	if err != nil {
		t.Fatalf("Tree() error = %v", err)
	}
	if result == nil {
		t.Fatal("Tree() returned nil result")
	}
}
