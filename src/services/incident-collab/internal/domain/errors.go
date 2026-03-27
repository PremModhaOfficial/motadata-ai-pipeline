// Package domain contains domain-specific error definitions for incident-collab-service.
// [traces-to: scaffold]
// [traces-to: US-INC-04.1.05]
// [traces-to: US-INC-04.1.06]
// [traces-to: US-INC-04.1.08]
// [traces-to: US-INC-04.4.02]
package domain

import (
	sdkerrors "github.com/motadata/platform/pkg/sdk/errors"
)

// Domain-specific sentinel errors.
var (
	ErrConversationNotFound  = sdkerrors.New("CONVERSATION_NOT_FOUND", "conversation entry not found", 404)
	ErrWorklogNotFound       = sdkerrors.New("WORKLOG_NOT_FOUND", "worklog entry not found", 404)
	ErrWatcherNotFound       = sdkerrors.New("WATCHER_NOT_FOUND", "watcher not found", 404)
	ErrDuplicateWatcher      = sdkerrors.New("DUPLICATE_WATCHER", "user is already watching this incident", 409)
	ErrTaskNotFound          = sdkerrors.New("TASK_NOT_FOUND", "task not found", 404)
	ErrInvalidTaskTransition = sdkerrors.New("INVALID_TASK_TRANSITION", "invalid task status transition", 400)
	ErrOptimisticLockConflict = sdkerrors.New("OPTIMISTIC_LOCK_CONFLICT", "resource was modified by another request", 409)
	ErrBodyRequired          = sdkerrors.New("BODY_REQUIRED", "conversation body is required", 400)
	ErrTitleRequired         = sdkerrors.New("TITLE_REQUIRED", "task title is required", 400)
	ErrInvalidTimeSpent      = sdkerrors.New("INVALID_TIME_SPENT", "time spent must be positive", 400)
	ErrNotImplemented        = sdkerrors.New("NOT_IMPLEMENTED", "not implemented", 501)
	ErrEditWindowExpired     = sdkerrors.New("EDIT_WINDOW_EXPIRED", "edit window of 15 minutes has expired", 403)
	ErrNotAuthor             = sdkerrors.New("NOT_AUTHOR", "only the author can perform this action", 403)
	ErrNotAuthorOrAdmin      = sdkerrors.New("NOT_AUTHOR_OR_ADMIN", "only the author or an admin can delete", 403)
	ErrInvalidVisibility     = sdkerrors.New("INVALID_VISIBILITY", "visibility must be public or internal", 400)
	ErrInvalidTaskStatus     = sdkerrors.New("INVALID_TASK_STATUS", "invalid task status value", 400)
	ErrInvalidDateRange      = sdkerrors.New("INVALID_DATE_RANGE", "from date must be before to date", 400)
)
