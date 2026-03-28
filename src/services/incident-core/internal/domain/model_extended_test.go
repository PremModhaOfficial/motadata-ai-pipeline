// Package domain tests - extended coverage for edge cases and error paths.
// [traces-to: US-INC-01.1.01, US-INC-01.1.04, US-INC-01.5.01, US-INC-01.3.08]
package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIncidentStatus_CanTransitionTo_InvalidStatus_ReturnsFalse(t *testing.T) {
	tests := []struct {
		name   string
		from   IncidentStatus
		to     IncidentStatus
	}{
		{"unknown from status", IncidentStatus("unknown"), StatusOpen},
		{"empty from status", IncidentStatus(""), StatusOpen},
		{"same status open->open", StatusOpen, StatusOpen},
		{"same status closed->closed", StatusClosed, StatusClosed},
		{"in_progress cannot go to open", StatusInProgress, StatusOpen},
		{"pending cannot go to open", StatusPending, StatusOpen},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.False(t, tt.from.CanTransitionTo(tt.to))
		})
	}
}

func TestIncident_Validate_AllFieldsMissing_ReturnsFirstError(t *testing.T) {
	inc := &Incident{}
	err := inc.Validate()
	assert.Error(t, err)
	ve, ok := err.(*ValidationError)
	assert.True(t, ok, "should be ValidationError")
	assert.Equal(t, "title", ve.Field)
}

func TestValidationError_Error_FormatsCorrectly(t *testing.T) {
	ve := &ValidationError{Field: "title", Reason: "is required"}
	assert.Equal(t, "validation: title is required", ve.Error())
}

func TestIncident_Validate_EmptyTitle_ReturnsError(t *testing.T) {
	inc := &Incident{Title: "", TenantID: "t-123", ReporterID: "u-1"}
	err := inc.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "title")
}

func TestIncident_Validate_WhitespaceTitle_Passes(t *testing.T) {
	// Note: current implementation does not trim whitespace
	inc := &Incident{Title: "  ", TenantID: "t-123", ReporterID: "u-1"}
	assert.NoError(t, inc.Validate())
}

func TestValidStatusTransitions_AllStatesHaveEntries(t *testing.T) {
	allStatuses := []IncidentStatus{
		StatusOpen, StatusInProgress, StatusPending, StatusResolved, StatusClosed,
	}
	for _, s := range allStatuses {
		transitions, ok := ValidStatusTransitions[s]
		assert.True(t, ok, "status %s should have transitions defined", s)
		assert.NotEmpty(t, transitions, "status %s should have at least one valid transition", s)
	}
}

func TestValidStatusTransitions_NoSelfTransitions(t *testing.T) {
	for status, targets := range ValidStatusTransitions {
		for _, target := range targets {
			assert.NotEqual(t, status, target, "status %s should not transition to itself", status)
		}
	}
}

func TestIncident_DefaultValues_AreZero(t *testing.T) {
	inc := &Incident{}
	assert.Empty(t, inc.ID)
	assert.Empty(t, inc.TenantID)
	assert.Empty(t, inc.Title)
	assert.Equal(t, IncidentStatus(""), inc.Status)
	assert.Equal(t, IncidentPriority(""), inc.Priority)
	assert.Zero(t, inc.Version)
	assert.Nil(t, inc.DueDate)
	assert.Nil(t, inc.ResolvedAt)
	assert.Nil(t, inc.ClosedAt)
	assert.Nil(t, inc.DeletedAt)
	assert.Nil(t, inc.CustomFields)
	assert.Nil(t, inc.Tags)
}
