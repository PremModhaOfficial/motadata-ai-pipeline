// Package domain extended tests for incident-collab edge cases.
// [traces-to: US-INC-04.1.01, US-INC-04.2.01, US-INC-04.3.01, US-INC-04.4.01]
package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConversationEntry_Validate_AllMissingFields(t *testing.T) {
	tests := []struct {
		name    string
		entry   ConversationEntry
		wantField string
	}{
		{"missing tenant_id", ConversationEntry{IncidentID: "i1", Content: "hi", EntryType: EntryPublicReply}, "tenant_id"},
		{"missing incident_id", ConversationEntry{TenantID: "t1", Content: "hi", EntryType: EntryPublicReply}, "incident_id"},
		{"missing content", ConversationEntry{TenantID: "t1", IncidentID: "i1", EntryType: EntryPublicReply}, "content"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.entry.Validate()
			assert.Error(t, err)
			ve, ok := err.(*ValidationError)
			assert.True(t, ok)
			assert.Equal(t, tt.wantField, ve.Field)
		})
	}
}

func TestWorklogEntry_Validate_BoundaryValues(t *testing.T) {
	tests := []struct {
		name    string
		hours   int
		minutes int
		wantErr bool
	}{
		{"min valid", 0, 1, false},
		{"max minutes", 0, 59, false},
		{"minutes at 60", 0, 60, true},
		{"negative minutes", 0, -1, true},
		{"large hours", 100, 0, false},
		{"both zero", 0, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry := WorklogEntry{
				TenantID:   "t1",
				IncidentID: "i1",
				Hours:      tt.hours,
				Minutes:    tt.minutes,
			}
			err := entry.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestTask_Validate_AllMissingFields(t *testing.T) {
	tests := []struct {
		name      string
		task      Task
		wantField string
	}{
		{"missing tenant_id", Task{IncidentID: "i1", Title: "T"}, "tenant_id"},
		{"missing incident_id", Task{TenantID: "t1", Title: "T"}, "incident_id"},
		{"missing title", Task{TenantID: "t1", IncidentID: "i1"}, "title"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.task.Validate()
			assert.Error(t, err)
			ve, ok := err.(*ValidationError)
			assert.True(t, ok)
			assert.Equal(t, tt.wantField, ve.Field)
		})
	}
}

func TestTaskStatus_CanTransitionTo_AllTransitions(t *testing.T) {
	tests := []struct {
		from   TaskStatus
		to     TaskStatus
		expect bool
	}{
		{TaskOpen, TaskInProgress, true},
		{TaskOpen, TaskCompleted, true},
		{TaskInProgress, TaskCompleted, true},
		{TaskInProgress, TaskOpen, true},
		{TaskCompleted, TaskOpen, true},
		{TaskCompleted, TaskInProgress, false},
		{TaskOpen, TaskOpen, false},
		{TaskStatus("unknown"), TaskOpen, false},
	}
	for _, tt := range tests {
		t.Run(string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			assert.Equal(t, tt.expect, tt.from.CanTransitionTo(tt.to))
		})
	}
}

func TestConversationService_FilterByVisibility_AdminRole(t *testing.T) {
	svc := &ConversationService{}
	entries := []ConversationEntry{
		{ID: "1", EntryType: EntryPublicReply},
		{ID: "2", EntryType: EntryInternalNote},
	}

	filtered := svc.FilterByVisibility(entries, []string{"admin"})
	assert.Len(t, filtered, 2, "admin should see all entries")
}

func TestConversationService_FilterByVisibility_EmptyRoles(t *testing.T) {
	svc := &ConversationService{}
	entries := []ConversationEntry{
		{ID: "1", EntryType: EntryPublicReply},
		{ID: "2", EntryType: EntryInternalNote},
	}

	filtered := svc.FilterByVisibility(entries, nil)
	assert.Len(t, filtered, 1, "no roles should filter out internal notes")
}

func TestConversationService_FilterByVisibility_EmptyEntries(t *testing.T) {
	svc := &ConversationService{}
	filtered := svc.FilterByVisibility(nil, []string{"agent"})
	assert.Empty(t, filtered)
}

func TestWorklogService_CalculateTotal_EmptyList(t *testing.T) {
	svc := &WorklogService{}
	h, m := svc.CalculateTotal(nil)
	assert.Equal(t, 0, h)
	assert.Equal(t, 0, m)
}

func TestWorklogService_CalculateTotal_OverflowMinutes(t *testing.T) {
	svc := &WorklogService{}
	entries := []WorklogEntry{
		{Hours: 0, Minutes: 45},
		{Hours: 0, Minutes: 45},
		{Hours: 0, Minutes: 45},
	}
	h, m := svc.CalculateTotal(entries)
	assert.Equal(t, 2, h)
	assert.Equal(t, 15, m)
}

func TestTaskService_ValidateTransition_InvalidTransition(t *testing.T) {
	svc := &TaskService{}
	err := svc.ValidateTransition(TaskCompleted, TaskInProgress)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot transition")
}

func TestTaskService_ValidateTransition_ValidTransition(t *testing.T) {
	svc := &TaskService{}
	assert.NoError(t, svc.ValidateTransition(TaskOpen, TaskInProgress))
}

func TestEntryType_IsValid(t *testing.T) {
	assert.True(t, EntryPublicReply.IsValid())
	assert.True(t, EntryInternalNote.IsValid())
	assert.False(t, EntryType("other").IsValid())
	assert.False(t, EntryType("").IsValid())
}

func TestValidationError_Error(t *testing.T) {
	ve := &ValidationError{Field: "hours", Reason: "must be non-negative"}
	assert.Equal(t, "validation: hours must be non-negative", ve.Error())
}
