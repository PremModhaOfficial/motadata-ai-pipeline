// Package application tests for IncidentViewService — advanced list, kanban, search, export.
// [traces-to: US-INC-01.3.01, US-INC-01.3.02, US-INC-01.3.03, US-INC-01.3.04]
// [traces-to: US-INC-01.3.05, US-INC-01.3.07, US-INC-01.3.08]
package application

import (
	"context"
	"strings"
	"testing"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-service/internal/domain"
)

// mockListProvider is a test double for ports.IncidentListProvider.
type mockListProvider struct {
	listAdvancedFn  func(ctx context.Context, tenantID string, filters domain.ListFilters) ([]byte, error)
	countByStatusFn func(ctx context.Context, tenantID string) ([]byte, error)
}

func (m *mockListProvider) ListAdvanced(ctx context.Context, tid string, f domain.ListFilters) ([]byte, error) {
	if m.listAdvancedFn != nil {
		return m.listAdvancedFn(ctx, tid, f)
	}
	return encodeColumnar([]string{"id", "subject", "status"}, nil), nil
}

func (m *mockListProvider) CountByStatus(ctx context.Context, tid string) ([]byte, error) {
	if m.countByStatusFn != nil {
		return m.countByStatusFn(ctx, tid)
	}
	return encodeColumnar([]string{"status", "count"}, nil), nil
}

func encodeColumnar(cols []string, rows [][]interface{}) []byte {
	r := dal.Result{Columns: cols, Rows: rows, Total: len(rows)}
	b, _ := msgpack.Marshal(r)
	return b
}

func viewCtx() context.Context {
	return tenant.WithTenant(context.Background(), &tenant.TenantContext{
		TenantID: "tenant-1",
		ActorID:  "user-1",
	})
}

// [traces-to: US-INC-01.3.01/TS-03] ListAdvanced returns paginated results with default sort.
func TestViewService_ListAdvanced_DefaultSort(t *testing.T) {
	var capturedFilters domain.ListFilters
	provider := &mockListProvider{
		listAdvancedFn: func(_ context.Context, _ string, f domain.ListFilters) ([]byte, error) {
			capturedFilters = f
			return encodeColumnar([]string{"id"}, [][]interface{}{{"inc-1"}}), nil
		},
	}
	pub := &mockPublisher{}
	svc := NewIncidentViewService(provider, pub)

	result, err := svc.ListAdvanced(viewCtx(), "tenant-1", domain.ListFilters{})
	if err != nil {
		t.Fatalf("ListAdvanced() error = %v", err)
	}
	if result == nil {
		t.Fatal("ListAdvanced() returned nil")
	}
	if capturedFilters.SortBy != "created_at" {
		t.Errorf("SortBy = %q, want %q", capturedFilters.SortBy, "created_at")
	}
	if capturedFilters.SortDir != "desc" {
		t.Errorf("SortDir = %q, want %q", capturedFilters.SortDir, "desc")
	}
	if capturedFilters.PageSize != domain.DefaultListPageSize {
		t.Errorf("PageSize = %d, want %d", capturedFilters.PageSize, domain.DefaultListPageSize)
	}
}

// [traces-to: US-INC-01.3.03/TS-05] ListAdvanced rejects invalid status filter.
func TestViewService_ListAdvanced_InvalidStatusFilter(t *testing.T) {
	provider := &mockListProvider{}
	svc := NewIncidentViewService(provider, &mockPublisher{})

	filters := domain.ListFilters{Statuses: []string{"bogus"}}
	_, err := svc.ListAdvanced(viewCtx(), "tenant-1", filters)
	if err == nil {
		t.Error("ListAdvanced() should fail with invalid status")
	}
}

// [traces-to: US-INC-01.3.05/TS-02] ListAdvanced applies sort_by and sort_dir.
func TestViewService_ListAdvanced_CustomSort(t *testing.T) {
	var capturedFilters domain.ListFilters
	provider := &mockListProvider{
		listAdvancedFn: func(_ context.Context, _ string, f domain.ListFilters) ([]byte, error) {
			capturedFilters = f
			return encodeColumnar([]string{"id"}, nil), nil
		},
	}
	svc := NewIncidentViewService(provider, &mockPublisher{})

	filters := domain.ListFilters{SortBy: "priority", SortDir: "asc"}
	_, err := svc.ListAdvanced(viewCtx(), "tenant-1", filters)
	if err != nil {
		t.Fatalf("ListAdvanced() error = %v", err)
	}
	if capturedFilters.SortBy != "priority" {
		t.Errorf("SortBy = %q, want %q", capturedFilters.SortBy, "priority")
	}
	if capturedFilters.SortDir != "asc" {
		t.Errorf("SortDir = %q, want %q", capturedFilters.SortDir, "asc")
	}
}

// [traces-to: US-INC-01.3.02/TS-01] KanbanByStatus returns status counts.
func TestViewService_KanbanByStatus(t *testing.T) {
	provider := &mockListProvider{
		countByStatusFn: func(_ context.Context, _ string) ([]byte, error) {
			return encodeColumnar(
				[]string{"status", "count"},
				[][]interface{}{{"open", 5}, {"in_progress", 3}},
			), nil
		},
	}
	svc := NewIncidentViewService(provider, &mockPublisher{})

	result, err := svc.KanbanByStatus(viewCtx(), "tenant-1")
	if err != nil {
		t.Fatalf("KanbanByStatus() error = %v", err)
	}
	if result == nil {
		t.Fatal("KanbanByStatus() returned nil")
	}

	// Decode and verify rows
	var r dal.Result
	if err := msgpack.Unmarshal(result, &r); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if len(r.Rows) != 2 {
		t.Errorf("expected 2 status rows, got %d", len(r.Rows))
	}
}

// [traces-to: US-INC-01.3.07/TS-01] Search delegates to ListAdvanced with search_query.
func TestViewService_Search_DelegatesToListAdvanced(t *testing.T) {
	var capturedFilters domain.ListFilters
	provider := &mockListProvider{
		listAdvancedFn: func(_ context.Context, _ string, f domain.ListFilters) ([]byte, error) {
			capturedFilters = f
			return encodeColumnar([]string{"id"}, [][]interface{}{{"inc-1"}}), nil
		},
	}
	svc := NewIncidentViewService(provider, &mockPublisher{})

	_, err := svc.Search(viewCtx(), "tenant-1", "server down", 20, 0)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if capturedFilters.SearchQuery != "server down" {
		t.Errorf("SearchQuery = %q, want %q", capturedFilters.SearchQuery, "server down")
	}
}

// [traces-to: US-INC-01.3.07/TS-02] Search rejects query that is too long.
func TestViewService_Search_TooLong(t *testing.T) {
	svc := NewIncidentViewService(&mockListProvider{}, &mockPublisher{})
	longQuery := strings.Repeat("a", 501)
	_, err := svc.Search(viewCtx(), "tenant-1", longQuery, 20, 0)
	if err == nil {
		t.Error("Search() should fail with query > 500 chars")
	}
}

// [traces-to: US-INC-01.3.08/TS-01] ExportCSV produces valid CSV bytes.
func TestViewService_ExportCSV_ProducesCSV(t *testing.T) {
	provider := &mockListProvider{
		listAdvancedFn: func(_ context.Context, _ string, _ domain.ListFilters) ([]byte, error) {
			return encodeColumnar(
				[]string{"id", "subject", "status"},
				[][]interface{}{
					{"inc-1", "Server down", "open"},
					{"inc-2", "Disk full", "in_progress"},
				},
			), nil
		},
	}
	pub := &mockPublisher{}
	svc := NewIncidentViewService(provider, pub)

	csvBytes, err := svc.ExportCSV(viewCtx(), "tenant-1", domain.ListFilters{})
	if err != nil {
		t.Fatalf("ExportCSV() error = %v", err)
	}
	csv := string(csvBytes)
	if !strings.Contains(csv, "id,subject,status") {
		t.Error("CSV missing header row")
	}
	if !strings.Contains(csv, "inc-1") {
		t.Error("CSV missing row data")
	}
	if !strings.Contains(csv, "Server down") {
		t.Error("CSV missing subject data")
	}

	// Verify export event was published
	if len(pub.events) == 0 {
		t.Fatal("expected export event to be published")
	}
	if pub.events[0].event.EventType != "incident.incident.exported" {
		t.Errorf("event type = %q, want %q", pub.events[0].event.EventType, "incident.incident.exported")
	}
}

// [traces-to: US-INC-01.3.08/TS-02] ExportCSV sets page_size to MaxPageSize.
func TestViewService_ExportCSV_MaxPageSize(t *testing.T) {
	var capturedFilters domain.ListFilters
	provider := &mockListProvider{
		listAdvancedFn: func(_ context.Context, _ string, f domain.ListFilters) ([]byte, error) {
			capturedFilters = f
			return encodeColumnar([]string{"id"}, nil), nil
		},
	}
	svc := NewIncidentViewService(provider, &mockPublisher{})

	_, err := svc.ExportCSV(viewCtx(), "tenant-1", domain.ListFilters{PageSize: 10})
	if err != nil {
		t.Fatalf("ExportCSV() error = %v", err)
	}
	if capturedFilters.PageSize != domain.MaxPageSize {
		t.Errorf("PageSize = %d, want %d", capturedFilters.PageSize, domain.MaxPageSize)
	}
}

// [traces-to: US-INC-01.3.08/TS-03] ExportCSV rejects invalid filters.
func TestViewService_ExportCSV_InvalidFilters(t *testing.T) {
	svc := NewIncidentViewService(&mockListProvider{}, &mockPublisher{})
	_, err := svc.ExportCSV(viewCtx(), "tenant-1", domain.ListFilters{Statuses: []string{"bogus"}})
	if err == nil {
		t.Error("ExportCSV() should fail with invalid status filter")
	}
}

// [traces-to: US-INC-01.3.08/TS-04] ExportCSV handles empty results gracefully.
func TestViewService_ExportCSV_EmptyResult(t *testing.T) {
	provider := &mockListProvider{
		listAdvancedFn: func(_ context.Context, _ string, _ domain.ListFilters) ([]byte, error) {
			return encodeColumnar([]string{"id", "subject"}, nil), nil
		},
	}
	svc := NewIncidentViewService(provider, &mockPublisher{})

	csvBytes, err := svc.ExportCSV(viewCtx(), "tenant-1", domain.ListFilters{})
	if err != nil {
		t.Fatalf("ExportCSV() error = %v", err)
	}
	csv := string(csvBytes)
	if !strings.Contains(csv, "id,subject") {
		t.Error("CSV should have header even with empty results")
	}
}
