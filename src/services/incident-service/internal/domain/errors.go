// Package domain provides domain-specific error types for the incident service.
// [traces-to: US-INC-01.1.01, US-INC-01.1.04, US-INC-02.1.03, US-INC-02.2.04]
package domain

import "github.com/motadata/platform/pkg/errors"

// Domain-specific sentinel errors for incident operations.
var (
	ErrIncidentNotFound        = errors.New("INCIDENT_NOT_FOUND", "incident not found")
	ErrInvalidStatusTransition = errors.New("INVALID_STATUS_TRANSITION", "status transition not allowed")
	ErrInvalidPriority         = errors.New("INVALID_PRIORITY", "invalid priority level")
	ErrCategoryNotFound        = errors.New("CATEGORY_NOT_FOUND", "category not found")
	ErrCategoryHasChildren     = errors.New("CATEGORY_HAS_CHILDREN", "category has child categories")
	ErrCategoryHasIncidents    = errors.New("CATEGORY_HAS_INCIDENTS", "category has linked incidents")
	ErrCategoryInactive        = errors.New("CATEGORY_INACTIVE", "category is inactive")
	ErrCustomFieldNotFound     = errors.New("CUSTOM_FIELD_NOT_FOUND", "custom field not found")
	ErrInvalidFieldType        = errors.New("INVALID_FIELD_TYPE", "invalid custom field type")
	ErrFieldValidationFailed   = errors.New("FIELD_VALIDATION_FAILED", "custom field validation failed")
	ErrConversationNotFound    = errors.New("CONVERSATION_NOT_FOUND", "conversation entry not found")
	ErrWorklogNotFound         = errors.New("WORKLOG_NOT_FOUND", "worklog entry not found")
	ErrTaskNotFound            = errors.New("TASK_NOT_FOUND", "task not found")
	ErrLinkNotFound            = errors.New("LINK_NOT_FOUND", "entity link not found")
	ErrPresetNotFound          = errors.New("PRESET_NOT_FOUND", "filter preset not found")
	ErrAlreadyWatching         = errors.New("ALREADY_WATCHING", "user is already watching this incident")
	ErrSubjectRequired         = errors.New("SUBJECT_REQUIRED", "incident subject is required")
	ErrNameRequired            = errors.New("NAME_REQUIRED", "name is required")
)
