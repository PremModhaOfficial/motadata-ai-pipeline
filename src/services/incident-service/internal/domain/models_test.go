// Package domain tests for domain models and business rules.
// [traces-to: US-INC-01.1.01, US-INC-01.1.04, US-INC-01.1.05]
// [traces-to: US-INC-02.1.01, US-INC-02.2.01, US-INC-02.2.04]
package domain

import (
	"testing"
)

// [traces-to: US-INC-01.1.04/TS-01] Test valid status transitions through the state machine.
func TestIsValidTransition_AllowedTransitions(t *testing.T) {
	tests := []struct {
		from string
		to   string
		want bool
	}{
		// From Open
		{StatusOpen, StatusInProgress, true},
		{StatusOpen, StatusOnHold, true},
		{StatusOpen, StatusResolved, true},
		{StatusOpen, StatusClosed, true},
		// From InProgress
		{StatusInProgress, StatusOpen, true},
		{StatusInProgress, StatusOnHold, true},
		{StatusInProgress, StatusResolved, true},
		{StatusInProgress, StatusClosed, true},
		// From OnHold
		{StatusOnHold, StatusOpen, true},
		{StatusOnHold, StatusInProgress, true},
		{StatusOnHold, StatusResolved, true},
		{StatusOnHold, StatusClosed, true},
		// From Resolved
		{StatusResolved, StatusOpen, true},
		{StatusResolved, StatusInProgress, true},
		{StatusResolved, StatusClosed, true},
		// From Closed - only reopen
		{StatusClosed, StatusOpen, true},
	}
	for _, tt := range tests {
		t.Run(tt.from+"->"+tt.to, func(t *testing.T) {
			got := IsValidTransition(tt.from, tt.to)
			if got != tt.want {
				t.Errorf("IsValidTransition(%s, %s) = %v, want %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

// [traces-to: US-INC-01.1.04/TS-02] Test invalid status transitions are rejected.
func TestIsValidTransition_DisallowedTransitions(t *testing.T) {
	tests := []struct {
		from string
		to   string
	}{
		{StatusResolved, StatusOnHold},
		{StatusClosed, StatusInProgress},
		{StatusClosed, StatusOnHold},
		{StatusClosed, StatusResolved},
		{StatusOpen, StatusOpen},       // self-transition
		{StatusClosed, StatusClosed},   // self-transition
	}
	for _, tt := range tests {
		t.Run(tt.from+"->"+tt.to, func(t *testing.T) {
			if IsValidTransition(tt.from, tt.to) {
				t.Errorf("IsValidTransition(%s, %s) = true, want false", tt.from, tt.to)
			}
		})
	}
}

// [traces-to: US-INC-01.1.05/TS-01] Test priority validation.
func TestIsValidPriority(t *testing.T) {
	tests := []struct {
		priority string
		want     bool
	}{
		{PriorityCritical, true},
		{PriorityHigh, true},
		{PriorityMedium, true},
		{PriorityLow, true},
		{"urgent", false},
		{"", false},
		{"CRITICAL", false}, // case sensitive
	}
	for _, tt := range tests {
		t.Run(tt.priority, func(t *testing.T) {
			if got := IsValidPriority(tt.priority); got != tt.want {
				t.Errorf("IsValidPriority(%q) = %v, want %v", tt.priority, got, tt.want)
			}
		})
	}
}

// [traces-to: US-INC-01.1.01/TS-01] Test NewIncident constructor with valid inputs.
func TestNewIncident_Valid(t *testing.T) {
	inc, err := NewIncident("id-1", "tenant-1", "Server down", "user-1")
	if err != nil {
		t.Fatalf("NewIncident() error = %v", err)
	}
	if inc.ID != "id-1" {
		t.Errorf("ID = %q, want %q", inc.ID, "id-1")
	}
	if inc.TenantID != "tenant-1" {
		t.Errorf("TenantID = %q, want %q", inc.TenantID, "tenant-1")
	}
	if inc.Status != StatusOpen {
		t.Errorf("Status = %q, want %q", inc.Status, StatusOpen)
	}
	if inc.Priority != PriorityMedium {
		t.Errorf("Priority = %q, want %q", inc.Priority, PriorityMedium)
	}
	if inc.Version != 1 {
		t.Errorf("Version = %d, want 1", inc.Version)
	}
	if inc.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}
}

// [traces-to: US-INC-01.1.01/TS-02] Test NewIncident rejects missing required fields.
func TestNewIncident_MissingFields(t *testing.T) {
	tests := []struct {
		name      string
		id, tid   string
		subject   string
		requester string
	}{
		{"no id", "", "t", "sub", "u"},
		{"no tenant", "i", "", "sub", "u"},
		{"no subject", "i", "t", "", "u"},
		{"no requester", "i", "t", "sub", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewIncident(tt.id, tt.tid, tt.subject, tt.requester)
			if err == nil {
				t.Error("NewIncident() should return error for missing fields")
			}
		})
	}
}

// [traces-to: US-INC-01.1.04/TS-03] Test Incident.ValidateTransition.
func TestIncident_ValidateTransition(t *testing.T) {
	inc := &Incident{Status: StatusOpen}
	if err := inc.ValidateTransition(StatusInProgress); err != nil {
		t.Errorf("ValidateTransition(in_progress) should be allowed: %v", err)
	}
	if err := inc.ValidateTransition("invalid"); err == nil {
		t.Error("ValidateTransition(invalid) should return error")
	}
}

// [traces-to: US-INC-02.1.01/TS-01] Test NewCategory constructor.
func TestNewCategory_Valid(t *testing.T) {
	cat, err := NewCategory("cat-1", "tenant-1", "Network")
	if err != nil {
		t.Fatalf("NewCategory() error = %v", err)
	}
	if cat.Name != "Network" {
		t.Errorf("Name = %q, want %q", cat.Name, "Network")
	}
	if !cat.IsActive {
		t.Error("IsActive should be true")
	}
	if cat.Version != 1 {
		t.Errorf("Version = %d, want 1", cat.Version)
	}
}

// [traces-to: US-INC-02.1.01/TS-02] Test NewCategory rejects missing fields.
func TestNewCategory_MissingFields(t *testing.T) {
	tests := []struct {
		name    string
		id, tid string
		catName string
	}{
		{"no id", "", "t", "cat"},
		{"no tenant", "i", "", "cat"},
		{"no name", "i", "t", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewCategory(tt.id, tt.tid, tt.catName)
			if err == nil {
				t.Error("NewCategory() should return error for missing fields")
			}
		})
	}
}

// [traces-to: US-INC-02.2.01/TS-01] Test NewCustomFieldDefinition constructor.
func TestNewCustomFieldDefinition_Valid(t *testing.T) {
	for _, ft := range []string{FieldTypeText, FieldTypeNumber, FieldTypeDropdown, FieldTypeDate, FieldTypeCheckbox} {
		t.Run(ft, func(t *testing.T) {
			fd, err := NewCustomFieldDefinition("f-1", "t-1", "My Field", ft)
			if err != nil {
				t.Fatalf("NewCustomFieldDefinition(%s) error = %v", ft, err)
			}
			if fd.FieldType != ft {
				t.Errorf("FieldType = %q, want %q", fd.FieldType, ft)
			}
		})
	}
}

// [traces-to: US-INC-02.2.01/TS-02] Test NewCustomFieldDefinition rejects invalid types.
func TestNewCustomFieldDefinition_InvalidType(t *testing.T) {
	_, err := NewCustomFieldDefinition("f-1", "t-1", "My Field", "invalid")
	if err == nil {
		t.Error("NewCustomFieldDefinition() should reject invalid field type")
	}
}

// [traces-to: US-INC-03.1.06/TS-01] Test NewAuditEntry constructor.
func TestNewAuditEntry(t *testing.T) {
	entry := NewAuditEntry("a-1", "t-1", "inc-1", "user-1", AuditActionStatusChanged, "status", "open", "in_progress")
	if entry.Action != AuditActionStatusChanged {
		t.Errorf("Action = %q, want %q", entry.Action, AuditActionStatusChanged)
	}
	if entry.FieldName != "status" {
		t.Errorf("FieldName = %q, want %q", entry.FieldName, "status")
	}
	if entry.OldValue != "open" {
		t.Errorf("OldValue = %q, want %q", entry.OldValue, "open")
	}
	if entry.NewValue != "in_progress" {
		t.Errorf("NewValue = %q, want %q", entry.NewValue, "in_progress")
	}
	if entry.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}
}
