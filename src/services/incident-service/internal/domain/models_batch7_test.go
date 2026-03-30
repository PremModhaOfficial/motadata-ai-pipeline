// Package domain tests for Batch 7 domain models: ListFilters, FilterPreset.
// [traces-to: US-INC-01.3.01, US-INC-01.3.03, US-INC-01.3.05, US-INC-01.3.06]
package domain

import (
	"testing"
	"time"
)

// [traces-to: US-INC-01.3.01/TS-01] Normalize sets defaults for empty ListFilters.
func TestListFilters_Normalize_Defaults(t *testing.T) {
	f := &ListFilters{}
	f.Normalize()

	if f.PageSize != DefaultListPageSize {
		t.Errorf("PageSize = %d, want %d", f.PageSize, DefaultListPageSize)
	}
	if f.SortBy != "created_at" {
		t.Errorf("SortBy = %q, want %q", f.SortBy, "created_at")
	}
	if f.SortDir != "desc" {
		t.Errorf("SortDir = %q, want %q", f.SortDir, "desc")
	}
}

// [traces-to: US-INC-01.3.01/TS-02] Normalize caps PageSize at MaxPageSize.
func TestListFilters_Normalize_CapsPageSize(t *testing.T) {
	f := &ListFilters{PageSize: 5000}
	f.Normalize()

	if f.PageSize != MaxPageSize {
		t.Errorf("PageSize = %d, want %d", f.PageSize, MaxPageSize)
	}
}

// [traces-to: US-INC-01.3.05/TS-01] Normalize rejects invalid sort column.
func TestListFilters_Normalize_InvalidSortColumn(t *testing.T) {
	f := &ListFilters{SortBy: "invalid_col"}
	f.Normalize()

	if f.SortBy != "created_at" {
		t.Errorf("SortBy = %q, want %q after invalid input", f.SortBy, "created_at")
	}
}

// [traces-to: US-INC-01.3.03/TS-01] Validate rejects invalid status filter.
func TestListFilters_Validate_InvalidStatus(t *testing.T) {
	f := &ListFilters{Statuses: []string{"open", "bogus"}}
	err := f.Validate()
	if err == nil {
		t.Error("Validate() should fail with invalid status")
	}
}

// [traces-to: US-INC-01.3.03/TS-02] Validate rejects invalid priority filter.
func TestListFilters_Validate_InvalidPriority(t *testing.T) {
	f := &ListFilters{Priorities: []string{"urgent"}}
	err := f.Validate()
	if err == nil {
		t.Error("Validate() should fail with invalid priority")
	}
}

// [traces-to: US-INC-01.3.03/TS-03] Validate rejects date_from after date_to.
func TestListFilters_Validate_DateRangeInvalid(t *testing.T) {
	from := time.Now().UTC()
	to := from.Add(-24 * time.Hour)
	f := &ListFilters{DateFrom: &from, DateTo: &to}
	err := f.Validate()
	if err == nil {
		t.Error("Validate() should fail when date_from > date_to")
	}
}

// [traces-to: US-INC-01.3.03/TS-04] Validate succeeds with valid multi-criteria filters.
func TestListFilters_Validate_ValidFilters(t *testing.T) {
	from := time.Now().UTC().Add(-48 * time.Hour)
	to := time.Now().UTC()
	f := &ListFilters{
		Statuses:   []string{"open", "in_progress"},
		Priorities: []string{"high", "critical"},
		DateFrom:   &from,
		DateTo:     &to,
	}
	err := f.Validate()
	if err != nil {
		t.Errorf("Validate() unexpected error: %v", err)
	}
}

// [traces-to: US-INC-01.3.06/TS-01] NewFilterPreset validates required fields.
func TestNewFilterPreset_MissingFields(t *testing.T) {
	tests := []struct {
		name string
		id   string
		tid  string
		uid  string
		pn   string
		fil  string
	}{
		{"missing_id", "", "t1", "u1", "My Filter", "{}"},
		{"missing_tenant", "p1", "", "u1", "My Filter", "{}"},
		{"missing_user", "p1", "t1", "", "My Filter", "{}"},
		{"missing_name", "p1", "t1", "u1", "", "{}"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewFilterPreset(tc.id, tc.tid, tc.uid, tc.pn, tc.fil)
			if err == nil {
				t.Error("NewFilterPreset should fail with missing required field")
			}
		})
	}
}

// [traces-to: US-INC-01.3.06/TS-02] NewFilterPreset creates valid preset.
func TestNewFilterPreset_Success(t *testing.T) {
	p, err := NewFilterPreset("p1", "t1", "u1", "Open Issues", "{}")
	if err != nil {
		t.Fatalf("NewFilterPreset() error = %v", err)
	}
	if p.Name != "Open Issues" {
		t.Errorf("Name = %q, want %q", p.Name, "Open Issues")
	}
	if p.UserID != "u1" {
		t.Errorf("UserID = %q, want %q", p.UserID, "u1")
	}
}
