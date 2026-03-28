// Package domain tests for incident-core.
// [traces-to: US-INC-01.1.01/TS-01]
package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIncidentStatus_CanTransitionTo(t *testing.T) {
	// [traces-to: US-INC-01.1.04/TS-01]
	tests := []struct {
		from   IncidentStatus
		to     IncidentStatus
		expect bool
	}{
		{StatusOpen, StatusInProgress, true},
		{StatusOpen, StatusPending, true},
		{StatusOpen, StatusResolved, true},
		{StatusOpen, StatusClosed, true},
		{StatusInProgress, StatusPending, true},
		{StatusInProgress, StatusResolved, true},
		{StatusInProgress, StatusOpen, false},
		{StatusPending, StatusInProgress, true},
		{StatusResolved, StatusClosed, true},
		{StatusResolved, StatusOpen, true},
		{StatusClosed, StatusOpen, true},
		{StatusClosed, StatusInProgress, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			assert.Equal(t, tt.expect, tt.from.CanTransitionTo(tt.to))
		})
	}
}

func TestIncident_Validate(t *testing.T) {
	// [traces-to: US-INC-01.1.01/TS-02]
	t.Run("valid incident", func(t *testing.T) {
		inc := &Incident{
			Title:      "Test incident",
			TenantID:   "t-123",
			ReporterID: "u-456",
		}
		assert.NoError(t, inc.Validate())
	})

	t.Run("missing title", func(t *testing.T) {
		inc := &Incident{
			TenantID:   "t-123",
			ReporterID: "u-456",
		}
		assert.Error(t, inc.Validate())
	})

	t.Run("missing tenant_id", func(t *testing.T) {
		inc := &Incident{
			Title:      "Test",
			ReporterID: "u-456",
		}
		assert.Error(t, inc.Validate())
	})

	t.Run("missing reporter_id", func(t *testing.T) {
		inc := &Incident{
			Title:    "Test",
			TenantID: "t-123",
		}
		assert.Error(t, inc.Validate())
	})
}

func TestValidStatusTransitions_Completeness(t *testing.T) {
	// [traces-to: US-INC-01.1.04/TS-03]
	// Verify all statuses have defined transitions
	statuses := []IncidentStatus{StatusOpen, StatusInProgress, StatusPending, StatusResolved, StatusClosed}
	for _, s := range statuses {
		_, ok := ValidStatusTransitions[s]
		assert.True(t, ok, "missing transitions for status %s", s)
	}
}
