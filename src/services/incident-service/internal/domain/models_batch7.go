// Package domain provides domain types for Batch 7: Incident Views, Filtering & Presets.
// [traces-to: US-INC-01.3.01, US-INC-01.3.02, US-INC-01.3.03, US-INC-01.3.04]
// [traces-to: US-INC-01.3.05, US-INC-01.3.06, US-INC-01.3.07, US-INC-01.3.08]
package domain

import (
	"fmt"
	"time"
)

// ListFilters defines the criteria for filtering and paginating incidents.
type ListFilters struct {
	Statuses         []string               `msgpack:"statuses"`
	Priorities       []string               `msgpack:"priorities"`
	AssigneeID       string                 `msgpack:"assignee_id"`
	GroupID          string                 `msgpack:"group_id"`
	CategoryID       string                 `msgpack:"category_id"`
	RequesterID      string                 `msgpack:"requester_id"`
	DateFrom         *time.Time             `msgpack:"date_from"`
	DateTo           *time.Time             `msgpack:"date_to"`
	CustomFields     map[string]interface{} `msgpack:"custom_fields"`
	SortBy           string                 `msgpack:"sort_by"`
	SortDir          string                 `msgpack:"sort_dir"`
	PageSize         int                    `msgpack:"page_size"`
	PageOffset       int                    `msgpack:"page_offset"`
	SearchQuery      string                 `msgpack:"search_query"`
}

// DefaultPageSize is the default number of results per page.
const DefaultPageSize = 20

// MaxPageSize is the maximum allowed page size.
const MaxPageSize = 1000

// DefaultListPageSize is the enforced default when no page size is provided.
const DefaultListPageSize = 100

// ValidSortColumns lists columns that are valid for sorting.
var ValidSortColumns = map[string]bool{
	"created_at": true,
	"updated_at": true,
	"priority":   true,
	"status":     true,
	"subject":    true,
	"due_date":   true,
}

// ValidSortDirections lists valid sort directions.
var ValidSortDirections = map[string]bool{
	"asc":  true,
	"desc": true,
}

// Normalize sets defaults for ListFilters and enforces constraints.
func (f *ListFilters) Normalize() {
	if f.PageSize <= 0 {
		f.PageSize = DefaultListPageSize
	}
	if f.PageSize > MaxPageSize {
		f.PageSize = MaxPageSize
	}
	if f.PageOffset < 0 {
		f.PageOffset = 0
	}
	if f.SortBy == "" {
		f.SortBy = "created_at"
	}
	if !ValidSortColumns[f.SortBy] {
		f.SortBy = "created_at"
	}
	if f.SortDir == "" {
		f.SortDir = "desc"
	}
	if !ValidSortDirections[f.SortDir] {
		f.SortDir = "desc"
	}
}

// Validate checks filter values for correctness.
func (f *ListFilters) Validate() error {
	for _, s := range f.Statuses {
		if !IsValidStatus(s) {
			return fmt.Errorf("invalid filter status: %s", s)
		}
	}
	for _, p := range f.Priorities {
		if !IsValidPriority(p) {
			return fmt.Errorf("invalid filter priority: %s", p)
		}
	}
	if f.DateFrom != nil && f.DateTo != nil && f.DateFrom.After(*f.DateTo) {
		return fmt.Errorf("date_from cannot be after date_to")
	}
	return nil
}

// NewFilterPreset creates a new FilterPreset with validation.
func NewFilterPreset(id, tenantID, userID, name, filters string) (*FilterPreset, error) {
	if id == "" {
		return nil, fmt.Errorf("preset id is required")
	}
	if tenantID == "" {
		return nil, fmt.Errorf("tenant_id is required")
	}
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	if name == "" {
		return nil, fmt.Errorf("preset name is required")
	}
	now := time.Now().UTC()
	return &FilterPreset{
		ID:        id,
		TenantID:  tenantID,
		UserID:    userID,
		Name:      name,
		Filters:   filters,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// ExportFormat constants.
const (
	ExportFormatCSV = "csv"
)

// ExportRequest describes an export of filtered incidents.
type ExportRequest struct {
	Filters ListFilters `msgpack:"filters"`
	Format  string      `msgpack:"format"`
}

// KanbanColumn represents a column in the Kanban view.
type KanbanColumn struct {
	Status string `msgpack:"status"`
	Count  int    `msgpack:"count"`
}
