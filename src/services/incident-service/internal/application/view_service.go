// Package application provides the IncidentViewService for advanced listing,
// search, Kanban aggregation, and CSV export of incidents.
// [traces-to: US-INC-01.3.01, US-INC-01.3.02, US-INC-01.3.03, US-INC-01.3.04]
// [traces-to: US-INC-01.3.05, US-INC-01.3.07, US-INC-01.3.08]
package application

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vmihailenco/msgpack/v5"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/incident-service/internal/domain"
	"github.com/motadata/platform/services/incident-service/internal/ports"
)

// IncidentViewService handles advanced listing, kanban, search, and export.
type IncidentViewService struct {
	listProvider ports.IncidentListProvider
	pub          ports.EventPublisher
}

// NewIncidentViewService creates a new IncidentViewService.
func NewIncidentViewService(listProvider ports.IncidentListProvider, pub ports.EventPublisher) *IncidentViewService {
	return &IncidentViewService{listProvider: listProvider, pub: pub}
}

// ListAdvanced returns a paginated, filtered, sorted list of incidents.
func (s *IncidentViewService) ListAdvanced(ctx context.Context, tenantID string, filters domain.ListFilters) ([]byte, error) {
	filters.Normalize()
	if err := filters.Validate(); err != nil {
		return nil, fmt.Errorf("list advanced validation: %w", err)
	}
	return s.listProvider.ListAdvanced(ctx, tenantID, filters)
}

// KanbanByStatus returns incident counts grouped by status.
func (s *IncidentViewService) KanbanByStatus(ctx context.Context, tenantID string) ([]byte, error) {
	return s.listProvider.CountByStatus(ctx, tenantID)
}

// Search returns incidents matching a text query across subject and description.
func (s *IncidentViewService) Search(ctx context.Context, tenantID, query string, pageSize, pageOffset int) ([]byte, error) {
	if len(query) > 500 {
		return nil, domain.ErrSearchQueryTooLong
	}

	filters := domain.ListFilters{
		SearchQuery: query,
		PageSize:    pageSize,
		PageOffset:  pageOffset,
		SortBy:      "created_at",
		SortDir:     "desc",
	}
	filters.Normalize()

	return s.listProvider.ListAdvanced(ctx, tenantID, filters)
}

// ExportCSV exports filtered incidents as CSV bytes.
func (s *IncidentViewService) ExportCSV(ctx context.Context, tenantID string, filters domain.ListFilters) ([]byte, error) {
	// Override pagination to export up to MaxPageSize
	filters.PageSize = domain.MaxPageSize
	filters.PageOffset = 0
	filters.Normalize()

	if err := filters.Validate(); err != nil {
		return nil, fmt.Errorf("export validation: %w", err)
	}

	data, err := s.listProvider.ListAdvanced(ctx, tenantID, filters)
	if err != nil {
		return nil, fmt.Errorf("export query: %w", err)
	}

	// Decode the columnar result
	var result struct {
		Columns []string        `msgpack:"columns"`
		Rows    [][]interface{} `msgpack:"rows"`
		Total   int             `msgpack:"total"`
	}
	if err := msgpack.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("export decode: %w", err)
	}

	// Generate CSV
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	// Header row
	if err := w.Write(result.Columns); err != nil {
		return nil, fmt.Errorf("export csv header: %w", err)
	}

	// Data rows
	for _, row := range result.Rows {
		record := make([]string, len(row))
		for i, v := range row {
			record[i] = fmt.Sprintf("%v", v)
		}
		if err := w.Write(record); err != nil {
			return nil, fmt.Errorf("export csv row: %w", err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("export csv flush: %w", err)
	}

	csvBytes := buf.Bytes()

	// Publish export event
	actorID := extractActorID(ctx)
	now := time.Now().UTC()
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.incident.exported",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.IncidentExportedEvent{
			TenantID: tenantID,
			UserID:   actorID,
			Format:   domain.ExportFormatCSV,
			Count:    len(result.Rows),
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "incident", "exported")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return csvBytes, nil
}
