// [traces-to: US-INC-04.1.01, US-INC-04.2.01, US-INC-04.4.01]
package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConversationEntry_Validate(t *testing.T) {
	tests := []struct {
		name    string
		entry   ConversationEntry
		wantErr bool
	}{
		{name: "valid", entry: ConversationEntry{TenantID: "t1", IncidentID: "i1", Content: "hello", EntryType: EntryPublicReply}, wantErr: false},
		{name: "empty content", entry: ConversationEntry{TenantID: "t1", IncidentID: "i1", EntryType: EntryPublicReply}, wantErr: true},
		{name: "invalid type", entry: ConversationEntry{TenantID: "t1", IncidentID: "i1", Content: "hi", EntryType: "Bad"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.entry.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestWorklogEntry_Validate(t *testing.T) {
	tests := []struct {
		name    string
		entry   WorklogEntry
		wantErr bool
	}{
		{name: "valid", entry: WorklogEntry{TenantID: "t1", IncidentID: "i1", Hours: 1, Minutes: 30}, wantErr: false},
		{name: "zero time", entry: WorklogEntry{TenantID: "t1", IncidentID: "i1"}, wantErr: true},
		{name: "negative hours", entry: WorklogEntry{TenantID: "t1", IncidentID: "i1", Hours: -1}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.entry.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestTaskStatus_CanTransitionTo(t *testing.T) {
	assert.True(t, TaskOpen.CanTransitionTo(TaskInProgress))
	assert.True(t, TaskOpen.CanTransitionTo(TaskCompleted))
	assert.True(t, TaskInProgress.CanTransitionTo(TaskCompleted))
	assert.True(t, TaskCompleted.CanTransitionTo(TaskOpen))
	assert.False(t, TaskCompleted.CanTransitionTo(TaskInProgress))
}

func TestConversationService_FilterByVisibility(t *testing.T) {
	svc := &ConversationService{}
	entries := []ConversationEntry{
		{ID: "1", EntryType: EntryPublicReply},
		{ID: "2", EntryType: EntryInternalNote},
		{ID: "3", EntryType: EntryPublicReply},
	}

	agentFiltered := svc.FilterByVisibility(entries, []string{"agent"})
	assert.Len(t, agentFiltered, 3)

	userFiltered := svc.FilterByVisibility(entries, []string{"end_user"})
	assert.Len(t, userFiltered, 2)
}

func TestWorklogService_CalculateTotal(t *testing.T) {
	svc := &WorklogService{}
	entries := []WorklogEntry{
		{Hours: 1, Minutes: 45},
		{Hours: 2, Minutes: 30},
	}
	h, m := svc.CalculateTotal(entries)
	assert.Equal(t, 4, h)
	assert.Equal(t, 15, m)
}
