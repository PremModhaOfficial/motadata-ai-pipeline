// Package domain tests for domain validation service.
// [traces-to: US-INC-05.0.01]
// [traces-to: US-INC-05.0.02]
// [traces-to: US-INC-05.0.03]
// [traces-to: US-INC-05.3.01]
package domain

import (
	"encoding/json"
	"testing"
)

func TestValidatePriority(t *testing.T) {
	svc := NewService()
	tests := []struct {
		input string
		valid bool
	}{
		{"p1", true},
		{"p2", true},
		{"p3", true},
		{"p4", true},
		{"p5", false},
		{"", false},
		{"high", false},
	}
	for _, tt := range tests {
		if got := svc.ValidatePriority(tt.input); got != tt.valid {
			t.Errorf("ValidatePriority(%q) = %v, want %v", tt.input, got, tt.valid)
		}
	}
}

func TestValidateSLAType(t *testing.T) {
	svc := NewService()
	tests := []struct {
		input string
		valid bool
	}{
		{"response", true},
		{"resolution", true},
		{"unknown", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := svc.ValidateSLAType(tt.input); got != tt.valid {
			t.Errorf("ValidateSLAType(%q) = %v, want %v", tt.input, got, tt.valid)
		}
	}
}

func TestValidateTimezone(t *testing.T) {
	svc := NewService()
	tests := []struct {
		input string
		valid bool
	}{
		{"UTC", true},
		{"America/New_York", true},
		{"Asia/Kolkata", true},
		{"Invalid/Zone", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := svc.ValidateTimezone(tt.input); got != tt.valid {
			t.Errorf("ValidateTimezone(%q) = %v, want %v", tt.input, got, tt.valid)
		}
	}
}

func TestValidateThresholdType(t *testing.T) {
	svc := NewService()
	tests := []struct {
		input string
		valid bool
	}{
		{"percent_elapsed", true},
		{"minutes_after_breach", true},
		{"unknown", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := svc.ValidateThresholdType(tt.input); got != tt.valid {
			t.Errorf("ValidateThresholdType(%q) = %v, want %v", tt.input, got, tt.valid)
		}
	}
}

func TestValidateActionType(t *testing.T) {
	svc := NewService()
	validTypes := []string{
		ActionNotifyUser, ActionNotifyGroup,
		ActionReassignAgent, ActionReassignGroup,
		ActionChangeField, ActionChangeStatus,
	}
	for _, at := range validTypes {
		if !svc.ValidateActionType(at) {
			t.Errorf("ValidateActionType(%q) should be true", at)
		}
	}
	if svc.ValidateActionType("invalid") {
		t.Error("ValidateActionType('invalid') should be false")
	}
}

func TestValidateWorkingHours_ValidJSON(t *testing.T) {
	svc := NewService()
	raw := json.RawMessage(`[{"day":1,"start":"09:00","end":"17:00"},{"day":5,"start":"08:00","end":"16:00"}]`)
	entries, err := svc.ValidateWorkingHours(raw)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(entries) != 2 {
		t.Errorf("expected 2 entries, got %d", len(entries))
	}
}

func TestValidateWorkingHours_InvalidDay(t *testing.T) {
	svc := NewService()
	raw := json.RawMessage(`[{"day":7,"start":"09:00","end":"17:00"}]`)
	_, err := svc.ValidateWorkingHours(raw)
	if err == nil {
		t.Error("expected error for invalid day 7")
	}
}

func TestValidateWorkingHours_InvalidTimeFormat(t *testing.T) {
	svc := NewService()
	raw := json.RawMessage(`[{"day":1,"start":"9:00","end":"17:00"}]`)
	_, err := svc.ValidateWorkingHours(raw)
	if err == nil {
		t.Error("expected error for invalid time format")
	}
}

func TestValidateWorkingHours_EmptyAndNull(t *testing.T) {
	svc := NewService()

	entries, err := svc.ValidateWorkingHours(nil)
	if err != nil {
		t.Errorf("unexpected error for nil: %v", err)
	}
	if entries != nil {
		t.Error("expected nil entries for nil input")
	}

	entries, err = svc.ValidateWorkingHours(json.RawMessage("null"))
	if err != nil {
		t.Errorf("unexpected error for null: %v", err)
	}
	if entries != nil {
		t.Error("expected nil entries for null input")
	}
}

func TestNewBusinessHours(t *testing.T) {
	// [traces-to: US-INC-05.0.01]
	bh := NewBusinessHours("Office Hours", "America/New_York", [16]byte{1, 2, 3, 4})
	if bh.Name != "Office Hours" {
		t.Errorf("expected name 'Office Hours', got %q", bh.Name)
	}
	if bh.Timezone != "America/New_York" {
		t.Errorf("expected timezone 'America/New_York', got %q", bh.Timezone)
	}
	if bh.Version != 1 {
		t.Errorf("expected version 1, got %d", bh.Version)
	}
}

func TestNewSLATarget(t *testing.T) {
	// [traces-to: US-INC-05.0.03]
	target := NewSLATarget("p1", "response", 3600, [16]byte{1, 2, 3, 4})
	if target.Priority != "p1" {
		t.Errorf("expected priority p1, got %q", target.Priority)
	}
	if target.TargetSeconds != 3600 {
		t.Errorf("expected target_seconds 3600, got %d", target.TargetSeconds)
	}
	if !target.IsActive {
		t.Error("expected is_active true")
	}
}

func TestNewEscalationRule(t *testing.T) {
	// [traces-to: US-INC-05.3.01]
	rule := NewEscalationRule("P1 Response", "p1", "response", [16]byte{1, 2, 3, 4})
	if rule.Name != "P1 Response" {
		t.Errorf("expected name 'P1 Response', got %q", rule.Name)
	}
	if !rule.IsActive {
		t.Error("expected is_active true")
	}
}
