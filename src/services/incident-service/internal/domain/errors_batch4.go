// Package domain provides extended error types for Batch 4 stories.
// [traces-to: US-INC-04.1.03, US-INC-04.2.03, US-INC-04.3.02, US-INC-04.4.03]
// [traces-to: US-INC-04.4.04, US-INC-01.5.04, US-INC-01.2.01]
package domain

import "github.com/motadata/platform/pkg/errors"

// Batch 4 domain-specific sentinel errors.
var (
	ErrInvalidTaskTransition = errors.New("INVALID_TASK_TRANSITION", "task status transition not allowed")
	ErrInvalidLinkType       = errors.New("INVALID_LINK_TYPE", "invalid entity link type")
	ErrSelfLink              = errors.New("SELF_LINK", "cannot link an entity to itself")
	ErrNotWatching           = errors.New("NOT_WATCHING", "user is not watching this incident")
	ErrConversationBodyEmpty = errors.New("CONVERSATION_BODY_EMPTY", "conversation body is required")
	ErrTimeSpentInvalid      = errors.New("TIME_SPENT_INVALID", "time_spent must be positive")
	ErrTaskTitleRequired     = errors.New("TASK_TITLE_REQUIRED", "task title is required")
	ErrInvalidAssigneeType   = errors.New("INVALID_ASSIGNEE_TYPE", "assignee_type must be user or group")
)
