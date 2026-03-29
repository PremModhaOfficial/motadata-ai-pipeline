// Package domain — mutation-kill tests for incident domain business rules.
// Targets surviving mutants in models.go state machine and validation logic.
// [traces-to: US-INC-01.1.01, US-INC-01.1.04, US-INC-01.1.05]
// [traces-to: US-INC-02.1.01, US-INC-02.2.01]
package domain

import (
	"testing"
)

// ---------------------------------------------------------------------------
// IsValidTransition — missing edge cases that produce surviving mutants
// ---------------------------------------------------------------------------

// TestIsValidTransition_MutationKill_UnknownFromStatus kills missing-check mutant.
// Kills: mutant that removes the "ok" check on validTransitions[from].
func TestIsValidTransition_MutationKill_UnknownFromStatus(t *testing.T) {
	t.Parallel()
	// A status that doesn't exist in the transition map
	result := IsValidTransition("nonexistent", StatusOpen)
	if result {
		t.Error("IsValidTransition from unknown status must return false (kills remove-ok-check mutant)")
	}
}

// TestIsValidTransition_MutationKill_EmptyStrings kills empty-string edge case.
func TestIsValidTransition_MutationKill_EmptyStrings(t *testing.T) {
	t.Parallel()
	if IsValidTransition("", "") {
		t.Error("IsValidTransition(\"\", \"\") must return false")
	}
	if IsValidTransition(StatusOpen, "") {
		t.Error("IsValidTransition(open, \"\") must return false")
	}
	if IsValidTransition("", StatusOpen) {
		t.Error("IsValidTransition(\"\", open) must return false")
	}
}

// TestIsValidTransition_MutationKill_ClosedRestrictionsExact kills boundary mutant
// on closed state — only reopen to open is allowed.
func TestIsValidTransition_MutationKill_ClosedRestrictionsExact(t *testing.T) {
	t.Parallel()
	// Only open is allowed from closed
	if !IsValidTransition(StatusClosed, StatusOpen) {
		t.Error("closed → open must be allowed")
	}
	// All other transitions from closed must be forbidden
	forbidden := []string{StatusInProgress, StatusOnHold, StatusResolved, StatusClosed}
	for _, target := range forbidden {
		if IsValidTransition(StatusClosed, target) {
			t.Errorf("closed → %s must be forbidden (kills overly-permissive closed mutant)", target)
		}
	}
}

// TestIsValidTransition_MutationKill_ResolvedNoOnHold kills resolved-state boundary mutant.
// resolved → on_hold is forbidden; other resolved transitions must work.
func TestIsValidTransition_MutationKill_ResolvedNoOnHold(t *testing.T) {
	t.Parallel()
	if IsValidTransition(StatusResolved, StatusOnHold) {
		t.Error("resolved → on_hold must be forbidden (kills resolved-permissive mutant)")
	}
	// Allowed from resolved
	allowed := []string{StatusOpen, StatusInProgress, StatusClosed}
	for _, target := range allowed {
		if !IsValidTransition(StatusResolved, target) {
			t.Errorf("resolved → %s must be allowed", target)
		}
	}
}

// TestIsValidTransition_MutationKill_SelfTransitionForbidden kills self-loop mutant.
func TestIsValidTransition_MutationKill_SelfTransitionForbidden(t *testing.T) {
	t.Parallel()
	statuses := []string{StatusOpen, StatusInProgress, StatusOnHold, StatusResolved, StatusClosed}
	for _, s := range statuses {
		if IsValidTransition(s, s) {
			t.Errorf("self-transition %s → %s must be forbidden", s, s)
		}
	}
}

// ---------------------------------------------------------------------------
// NewIncident — field initialization mutations
// ---------------------------------------------------------------------------

// TestNewIncident_MutationKill_DefaultStatus kills StatusOpen constant mutation.
// Kills: mutant that sets initial status to in_progress or resolved.
func TestNewIncident_MutationKill_DefaultStatus(t *testing.T) {
	t.Parallel()
	inc, err := NewIncident("id-1", "t-1", "Subject", "req-1")
	if err != nil {
		t.Fatalf("NewIncident error: %v", err)
	}
	if inc.Status != StatusOpen {
		t.Errorf("new incident status = %q, want %q (kills default-status mutant)",
			inc.Status, StatusOpen)
	}
	if inc.Status == StatusInProgress {
		t.Error("initial status must not be in_progress")
	}
}

// TestNewIncident_MutationKill_DefaultPriority kills PriorityMedium constant mutation.
func TestNewIncident_MutationKill_DefaultPriority(t *testing.T) {
	t.Parallel()
	inc, err := NewIncident("id-1", "t-1", "Subject", "req-1")
	if err != nil {
		t.Fatalf("NewIncident error: %v", err)
	}
	if inc.Priority != PriorityMedium {
		t.Errorf("new incident priority = %q, want %q (kills default-priority mutant)",
			inc.Priority, PriorityMedium)
	}
}

// TestNewIncident_MutationKill_DefaultVersion kills version initialization mutant.
// Kills: mutant setting Version=0 instead of Version=1.
func TestNewIncident_MutationKill_DefaultVersion(t *testing.T) {
	t.Parallel()
	inc, err := NewIncident("id-1", "t-1", "Subject", "req-1")
	if err != nil {
		t.Fatalf("NewIncident error: %v", err)
	}
	if inc.Version != 1 {
		t.Errorf("new incident version = %d, want 1 (kills version=0 mutant)", inc.Version)
	}
}

// TestNewIncident_MutationKill_CreatedBySetToRequester kills CreatedBy assignment mutant.
func TestNewIncident_MutationKill_CreatedBySetToRequester(t *testing.T) {
	t.Parallel()
	inc, err := NewIncident("id-1", "t-1", "Subject", "req-99")
	if err != nil {
		t.Fatalf("NewIncident error: %v", err)
	}
	if inc.CreatedBy != "req-99" {
		t.Errorf("CreatedBy = %q, want requester ID %q", inc.CreatedBy, "req-99")
	}
}

// TestNewIncident_MutationKill_TimestampsNotZero kills CreatedAt initialization mutant.
func TestNewIncident_MutationKill_TimestampsNotZero(t *testing.T) {
	t.Parallel()
	inc, err := NewIncident("id-1", "t-1", "Subject", "req-1")
	if err != nil {
		t.Fatalf("NewIncident error: %v", err)
	}
	if inc.CreatedAt.IsZero() {
		t.Error("CreatedAt must not be zero")
	}
	if inc.UpdatedAt.IsZero() {
		t.Error("UpdatedAt must not be zero")
	}
}

// ---------------------------------------------------------------------------
// IsValidPriority — boundary mutations
// ---------------------------------------------------------------------------

// TestIsValidPriority_MutationKill_AllFourLevels kills map-value mutant.
// Kills: mutant that removes one priority from the map.
func TestIsValidPriority_MutationKill_AllFourLevels(t *testing.T) {
	t.Parallel()
	levels := []string{PriorityCritical, PriorityHigh, PriorityMedium, PriorityLow}
	for _, p := range levels {
		if !IsValidPriority(p) {
			t.Errorf("IsValidPriority(%q) = false, want true (kills missing-priority mutant)", p)
		}
	}
}

// TestIsValidPriority_MutationKill_CaseSensitive kills EqualFold mutant.
func TestIsValidPriority_MutationKill_CaseSensitive(t *testing.T) {
	t.Parallel()
	// Map lookup is exact: uppercase versions should NOT match
	notValid := []string{"Critical", "HIGH", "Medium", "LOW", "CRITICAL", "High"}
	for _, p := range notValid {
		if IsValidPriority(p) {
			t.Errorf("IsValidPriority(%q) = true, want false (map lookup must be case-sensitive)", p)
		}
	}
}

// ---------------------------------------------------------------------------
// IsValidStatus — boundary mutations
// ---------------------------------------------------------------------------

// TestIsValidStatus_MutationKill_AllFiveStatuses kills missing-status map mutant.
func TestIsValidStatus_MutationKill_AllFiveStatuses(t *testing.T) {
	t.Parallel()
	all := []string{StatusOpen, StatusInProgress, StatusOnHold, StatusResolved, StatusClosed}
	for _, s := range all {
		if !IsValidStatus(s) {
			t.Errorf("IsValidStatus(%q) = false, want true", s)
		}
	}
}

// TestIsValidStatus_MutationKill_InvalidStatusesRejected kills always-true mutant.
func TestIsValidStatus_MutationKill_InvalidStatusesRejected(t *testing.T) {
	t.Parallel()
	invalid := []string{"pending", "cancelled", "", "Open", "CLOSED"}
	for _, s := range invalid {
		if IsValidStatus(s) {
			t.Errorf("IsValidStatus(%q) = true, want false", s)
		}
	}
}

// ---------------------------------------------------------------------------
// ValidateTransition error messages — mutation of error path
// ---------------------------------------------------------------------------

// TestIncident_ValidateTransition_MutationKill_InvalidStatusDetected verifies
// invalid-status check occurs before transition check.
// Kills: mutant that only checks IsValidTransition without IsValidStatus first.
func TestIncident_ValidateTransition_MutationKill_InvalidStatusDetected(t *testing.T) {
	t.Parallel()
	inc := &Incident{Status: StatusOpen}
	err := inc.ValidateTransition("garbage_status")
	if err == nil {
		t.Error("ValidateTransition with invalid target status must return error")
	}
}

// ---------------------------------------------------------------------------
// NewCategory — field initialization mutations
// ---------------------------------------------------------------------------

// TestNewCategory_MutationKill_IsActiveTrue kills IsActive=false mutant.
func TestNewCategory_MutationKill_IsActiveTrue(t *testing.T) {
	t.Parallel()
	cat, err := NewCategory("c-1", "t-1", "Hardware")
	if err != nil {
		t.Fatalf("NewCategory error: %v", err)
	}
	if !cat.IsActive {
		t.Error("new category IsActive must be true (kills IsActive=false mutant)")
	}
}

// TestNewCategory_MutationKill_VersionOne kills Version=0 mutant.
func TestNewCategory_MutationKill_VersionOne(t *testing.T) {
	t.Parallel()
	cat, err := NewCategory("c-1", "t-1", "Network")
	if err != nil {
		t.Fatalf("NewCategory error: %v", err)
	}
	if cat.Version != 1 {
		t.Errorf("new category version = %d, want 1", cat.Version)
	}
}

// ---------------------------------------------------------------------------
// NewCustomFieldDefinition — field type validation mutations
// ---------------------------------------------------------------------------

// TestNewCustomFieldDefinition_MutationKill_InvalidTypeMapLookup kills negation mutant.
// Kills: mutant changing !ValidFieldTypes[fieldType] to ValidFieldTypes[fieldType].
func TestNewCustomFieldDefinition_MutationKill_InvalidTypeMapLookup(t *testing.T) {
	t.Parallel()
	// Valid types must succeed
	valid := []string{FieldTypeText, FieldTypeNumber, FieldTypeDropdown, FieldTypeDate, FieldTypeCheckbox}
	for _, ft := range valid {
		ft := ft
		t.Run("valid:"+ft, func(t *testing.T) {
			t.Parallel()
			_, err := NewCustomFieldDefinition("f", "t", "name", ft)
			if err != nil {
				t.Errorf("NewCustomFieldDefinition(%q) must succeed, got %v", ft, err)
			}
		})
	}
	// Invalid types must fail
	invalid := []string{"json", "array", "blob", "", "TEXT"}
	for _, ft := range invalid {
		ft := ft
		t.Run("invalid:"+ft, func(t *testing.T) {
			t.Parallel()
			_, err := NewCustomFieldDefinition("f", "t", "name", ft)
			if err == nil {
				t.Errorf("NewCustomFieldDefinition(%q) must fail for invalid type", ft)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// NewAuditEntry — timestamp mutation
// ---------------------------------------------------------------------------

// TestNewAuditEntry_MutationKill_CreatedAtNonZero kills CreatedAt zero-time mutant.
func TestNewAuditEntry_MutationKill_CreatedAtNonZero(t *testing.T) {
	t.Parallel()
	entry := NewAuditEntry("a-1", "t-1", "inc-1", "actor-1",
		AuditActionStatusChanged, "status", "open", "closed")
	if entry.CreatedAt.IsZero() {
		t.Error("AuditEntry.CreatedAt must not be zero (kills time.Now() removal mutant)")
	}
}

// TestNewAuditEntry_MutationKill_ChangeTypeEqualsAction kills ChangeType assignment mutant.
func TestNewAuditEntry_MutationKill_ChangeTypeEqualsAction(t *testing.T) {
	t.Parallel()
	entry := NewAuditEntry("a-1", "t-1", "inc-1", "actor-1",
		AuditActionAssigned, "assignee", "", "user-5")
	if entry.ChangeType != AuditActionAssigned {
		t.Errorf("ChangeType = %q, want %q (kills ChangeType assignment mutant)",
			entry.ChangeType, AuditActionAssigned)
	}
}
