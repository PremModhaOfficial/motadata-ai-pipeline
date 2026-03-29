// Package domain tests for Batch 4 domain models and validation.
// [traces-to: US-INC-04.1.01, US-INC-04.2.01, US-INC-04.4.01, US-INC-04.4.04]
// [traces-to: US-INC-01.5.01, US-INC-01.5.04, US-INC-01.2.01]
// [traces-to: US-INC-03.2.01, US-INC-03.3.01]
package domain

import (
	"testing"
)

// --- Task Status State Machine ---

// [traces-to: US-INC-04.4.04/TS-05] Task status transitions: valid ones.
func TestIsValidTaskTransition_Allowed(t *testing.T) {
	tests := []struct {
		from string
		to   string
	}{
		{TaskStatusOpen, TaskStatusInProgress},
		{TaskStatusOpen, TaskStatusCompleted},
		{TaskStatusInProgress, TaskStatusOpen},
		{TaskStatusInProgress, TaskStatusCompleted},
		{TaskStatusCompleted, TaskStatusOpen},
		{TaskStatusCompleted, TaskStatusInProgress},
	}
	for _, tt := range tests {
		t.Run(tt.from+"->"+tt.to, func(t *testing.T) {
			if !IsValidTaskTransition(tt.from, tt.to) {
				t.Errorf("IsValidTaskTransition(%s, %s) = false, want true", tt.from, tt.to)
			}
		})
	}
}

// [traces-to: US-INC-04.4.04/TS-06] Task self-transitions are disallowed.
func TestIsValidTaskTransition_SelfTransition(t *testing.T) {
	for _, s := range []string{TaskStatusOpen, TaskStatusInProgress, TaskStatusCompleted} {
		t.Run(s+"->"+s, func(t *testing.T) {
			if IsValidTaskTransition(s, s) {
				t.Errorf("IsValidTaskTransition(%s, %s) = true, want false", s, s)
			}
		})
	}
}

// [traces-to: US-INC-04.4.04/TS-07] Task status validation.
func TestIsValidTaskStatus(t *testing.T) {
	tests := []struct {
		status string
		want   bool
	}{
		{TaskStatusOpen, true},
		{TaskStatusInProgress, true},
		{TaskStatusCompleted, true},
		{"invalid", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			if got := IsValidTaskStatus(tt.status); got != tt.want {
				t.Errorf("IsValidTaskStatus(%q) = %v, want %v", tt.status, got, tt.want)
			}
		})
	}
}

// --- Constructors ---

// [traces-to: US-INC-04.1.01/TS-04] NewConversationEntry with valid data.
func TestNewConversationEntry_Valid(t *testing.T) {
	entry, err := NewConversationEntry("c-1", "t-1", "inc-1", "user-1", "Hello", false)
	if err != nil {
		t.Fatalf("NewConversationEntry() error = %v", err)
	}
	if entry.ID != "c-1" {
		t.Errorf("ID = %q, want c-1", entry.ID)
	}
	if entry.Body != "Hello" {
		t.Errorf("Body = %q, want Hello", entry.Body)
	}
	if entry.IsPrivate {
		t.Error("IsPrivate should be false")
	}
}

// [traces-to: US-INC-04.1.01/TS-05] NewConversationEntry rejects empty body.
func TestNewConversationEntry_EmptyBody(t *testing.T) {
	_, err := NewConversationEntry("c-1", "t-1", "inc-1", "user-1", "", false)
	if err == nil {
		t.Error("NewConversationEntry() should reject empty body")
	}
}

// [traces-to: US-INC-04.1.01/TS-06] NewConversationEntry rejects missing fields.
func TestNewConversationEntry_MissingFields(t *testing.T) {
	tests := []struct {
		name string
		id, tid, iid, uid, body string
	}{
		{"no id", "", "t", "i", "u", "body"},
		{"no tenant", "c", "", "i", "u", "body"},
		{"no incident", "c", "t", "", "u", "body"},
		{"no author", "c", "t", "i", "", "body"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewConversationEntry(tt.id, tt.tid, tt.iid, tt.uid, tt.body, false)
			if err == nil {
				t.Error("NewConversationEntry() should reject missing fields")
			}
		})
	}
}

// [traces-to: US-INC-04.2.01/TS-04] NewWorklogEntry with valid data.
func TestNewWorklogEntry_Valid(t *testing.T) {
	entry, err := NewWorklogEntry("w-1", "t-1", "inc-1", "tech-1", "Fixed issue", 30)
	if err != nil {
		t.Fatalf("NewWorklogEntry() error = %v", err)
	}
	if entry.TimeSpent != 30 {
		t.Errorf("TimeSpent = %d, want 30", entry.TimeSpent)
	}
}

// [traces-to: US-INC-04.2.01/TS-05] NewWorklogEntry rejects zero time.
func TestNewWorklogEntry_ZeroTime(t *testing.T) {
	_, err := NewWorklogEntry("w-1", "t-1", "inc-1", "tech-1", "desc", 0)
	if err == nil {
		t.Error("NewWorklogEntry() should reject zero time_spent")
	}
}

// [traces-to: US-INC-04.2.01/TS-06] NewWorklogEntry rejects negative time.
func TestNewWorklogEntry_NegativeTime(t *testing.T) {
	_, err := NewWorklogEntry("w-1", "t-1", "inc-1", "tech-1", "desc", -5)
	if err == nil {
		t.Error("NewWorklogEntry() should reject negative time_spent")
	}
}

// [traces-to: US-INC-04.4.01/TS-04] NewTask with valid data.
func TestNewTask_Valid(t *testing.T) {
	task, err := NewTask("t-1", "ten-1", "inc-1", "Review logs")
	if err != nil {
		t.Fatalf("NewTask() error = %v", err)
	}
	if task.Status != TaskStatusOpen {
		t.Errorf("Status = %q, want %q", task.Status, TaskStatusOpen)
	}
	if task.Title != "Review logs" {
		t.Errorf("Title = %q, want %q", task.Title, "Review logs")
	}
}

// [traces-to: US-INC-04.4.01/TS-05] NewTask rejects empty title.
func TestNewTask_EmptyTitle(t *testing.T) {
	_, err := NewTask("t-1", "ten-1", "inc-1", "")
	if err == nil {
		t.Error("NewTask() should reject empty title")
	}
}

// [traces-to: US-INC-01.5.01/TS-07] NewEntityLink with valid data.
func TestNewEntityLink_Valid(t *testing.T) {
	link, err := NewEntityLink("l-1", "t-1", "inc-1", "inc-2", LinkTypeRelated, "user-1")
	if err != nil {
		t.Fatalf("NewEntityLink() error = %v", err)
	}
	if link.LinkType != LinkTypeRelated {
		t.Errorf("LinkType = %q, want %q", link.LinkType, LinkTypeRelated)
	}
}

// [traces-to: US-INC-01.5.01/TS-08] NewEntityLink rejects self-link.
func TestNewEntityLink_SelfLink(t *testing.T) {
	_, err := NewEntityLink("l-1", "t-1", "inc-1", "inc-1", LinkTypeRelated, "user-1")
	if err == nil {
		t.Error("NewEntityLink() should reject self-link")
	}
}

// [traces-to: US-INC-01.5.01/TS-09] NewEntityLink rejects invalid link type.
func TestNewEntityLink_InvalidType(t *testing.T) {
	_, err := NewEntityLink("l-1", "t-1", "inc-1", "inc-2", "invalid", "user-1")
	if err == nil {
		t.Error("NewEntityLink() should reject invalid link type")
	}
}

// --- Link Type Validation ---

// [traces-to: US-INC-01.5.04/TS-02] Valid link types.
func TestIsValidLinkType(t *testing.T) {
	tests := []struct {
		lt   string
		want bool
	}{
		{LinkTypeRelated, true},
		{LinkTypeDuplicate, true},
		{LinkTypeParentChild, true},
		{"blocks", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.lt, func(t *testing.T) {
			if got := IsValidLinkType(tt.lt); got != tt.want {
				t.Errorf("IsValidLinkType(%q) = %v, want %v", tt.lt, got, tt.want)
			}
		})
	}
}

// --- Assignee Type Validation ---

// [traces-to: US-INC-01.2.01/TS-01] Valid assignee types.
func TestIsValidAssigneeType(t *testing.T) {
	tests := []struct {
		at   string
		want bool
	}{
		{AssigneeTypeUser, true},
		{AssigneeTypeGroup, true},
		{"role", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.at, func(t *testing.T) {
			if got := IsValidAssigneeType(tt.at); got != tt.want {
				t.Errorf("IsValidAssigneeType(%q) = %v, want %v", tt.at, got, tt.want)
			}
		})
	}
}
