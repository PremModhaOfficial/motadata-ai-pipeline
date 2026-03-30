// Package compiler — tests for cross-join column splitting.
// [traces-to: ALL]
package compiler

import (
	"sort"
	"testing"
)

func TestSplitColumns_NoCrossJoin(t *testing.T) {
	cols := []string{"id", "status", "title"}
	sqlCols, specs := splitColumns(cols, nil)
	if len(specs) != 0 {
		t.Fatalf("expected 0 specs, got %d", len(specs))
	}
	if len(sqlCols) != 3 {
		t.Fatalf("expected 3 sqlCols, got %d", len(sqlCols))
	}
}

func TestSplitColumns_WithDottedColumns(t *testing.T) {
	cols := []string{"id", "status", "assignee.user_name", "assignee.email"}
	entities := []string{"assignee"}

	sqlCols, specs := splitColumns(cols, entities)

	// SQL columns: id, status, assignee_id (auto-added FK)
	sort.Strings(sqlCols)
	expected := []string{"assignee_id", "id", "status"}
	if len(sqlCols) != len(expected) {
		t.Fatalf("expected sqlCols %v, got %v", expected, sqlCols)
	}
	for i, col := range expected {
		if sqlCols[i] != col {
			t.Errorf("sqlCols[%d] = %q, want %q", i, sqlCols[i], col)
		}
	}

	// Should have exactly one CrossJoinSpec
	if len(specs) != 1 {
		t.Fatalf("expected 1 spec, got %d", len(specs))
	}
	spec := specs[0]
	if spec.Entity != "assignee" {
		t.Errorf("spec.Entity = %q, want %q", spec.Entity, "assignee")
	}
	if spec.FKField != "assignee_id" {
		t.Errorf("spec.FKField = %q, want %q", spec.FKField, "assignee_id")
	}
	if spec.Table != "users" {
		t.Errorf("spec.Table = %q, want %q", spec.Table, "users")
	}
	sort.Strings(spec.Columns)
	if len(spec.Columns) != 2 || spec.Columns[0] != "email" || spec.Columns[1] != "user_name" {
		t.Errorf("spec.Columns = %v, want [email user_name]", spec.Columns)
	}
}

func TestSplitColumns_FKAlreadyPresent(t *testing.T) {
	cols := []string{"id", "assignee_id", "assignee.user_name"}
	entities := []string{"assignee"}

	sqlCols, specs := splitColumns(cols, entities)

	// assignee_id should NOT be duplicated
	count := 0
	for _, c := range sqlCols {
		if c == "assignee_id" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("assignee_id appeared %d times, want 1", count)
	}
	if len(specs) != 1 {
		t.Fatalf("expected 1 spec, got %d", len(specs))
	}
}

func TestSplitColumns_UnknownEntityFallback(t *testing.T) {
	cols := []string{"id", "vendor.name"}
	entities := []string{"vendor"}

	sqlCols, specs := splitColumns(cols, entities)

	if len(specs) != 1 {
		t.Fatalf("expected 1 spec, got %d", len(specs))
	}
	// vendor is not in entityTableMap, so fallback to "vendors"
	if specs[0].Table != "vendors" {
		t.Errorf("spec.Table = %q, want %q", specs[0].Table, "vendors")
	}
	// FK should be auto-added
	found := false
	for _, c := range sqlCols {
		if c == "vendor_id" {
			found = true
		}
	}
	if !found {
		t.Errorf("vendor_id not added to sqlCols: %v", sqlCols)
	}
}

func TestSplitColumns_MultipleEntities(t *testing.T) {
	cols := []string{"id", "assignee.user_name", "category.name", "status"}
	entities := []string{"assignee", "category"}

	sqlCols, specs := splitColumns(cols, entities)

	// SQL columns: id, status, assignee_id, category_id
	sort.Strings(sqlCols)
	expected := []string{"assignee_id", "category_id", "id", "status"}
	if len(sqlCols) != len(expected) {
		t.Fatalf("expected sqlCols %v, got %v", expected, sqlCols)
	}
	for i, col := range expected {
		if sqlCols[i] != col {
			t.Errorf("sqlCols[%d] = %q, want %q", i, sqlCols[i], col)
		}
	}

	if len(specs) != 2 {
		t.Fatalf("expected 2 specs, got %d", len(specs))
	}
}

func TestSplitColumns_DottedNotInCrossJoin(t *testing.T) {
	// A dotted column whose entity is NOT in the cross_join list should stay in SQL columns
	cols := []string{"id", "meta.info"}
	entities := []string{"assignee"}

	sqlCols, specs := splitColumns(cols, entities)

	if len(specs) != 0 {
		t.Fatalf("expected 0 specs, got %d", len(specs))
	}
	if len(sqlCols) != 2 {
		t.Fatalf("expected 2 sqlCols, got %v", sqlCols)
	}
}
