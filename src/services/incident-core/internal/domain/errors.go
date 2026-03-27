// Package domain contains domain-specific error definitions for incident-core-service.
// [traces-to: scaffold]
package domain

import (
	sdkerrors "github.com/motadata/platform/pkg/sdk/errors"
)

// Domain-specific sentinel errors for the incident-core service.
var (
	// ErrIncidentNotFound is returned when an incident cannot be found.
	ErrIncidentNotFound = sdkerrors.New("INCIDENT_NOT_FOUND", "incident not found", 404)

	// ErrInvalidStatusTransition is returned when a status transition is not allowed.
	ErrInvalidStatusTransition = sdkerrors.New("INVALID_STATUS_TRANSITION", "invalid status transition", 400)

	// ErrOptimisticLockConflict is returned when a version mismatch occurs during update.
	ErrOptimisticLockConflict = sdkerrors.New("OPTIMISTIC_LOCK_CONFLICT", "resource was modified by another request", 409)

	// ErrLinkNotFound is returned when an incident link cannot be found.
	ErrLinkNotFound = sdkerrors.New("LINK_NOT_FOUND", "incident link not found", 404)

	// ErrDuplicateLink is returned when a duplicate link is created.
	ErrDuplicateLink = sdkerrors.New("DUPLICATE_LINK", "link already exists", 409)

	// ErrPresetNotFound is returned when a saved filter preset cannot be found.
	ErrPresetNotFound = sdkerrors.New("PRESET_NOT_FOUND", "filter preset not found", 404)

	// ErrTitleRequired is returned when an incident title is empty.
	ErrTitleRequired = sdkerrors.New("TITLE_REQUIRED", "incident title is required", 400)

	// ErrInvalidPriority is returned when the priority value is not in [p1, p2, p3, p4].
	// [traces-to: US-INC-01.1.01]
	ErrInvalidPriority = sdkerrors.New("INVALID_PRIORITY", "priority must be one of: p1, p2, p3, p4", 400)

	// ErrInvalidSource is returned when the source value is not in [agent, portal, api].
	// [traces-to: US-INC-01.1.01]
	ErrInvalidSource = sdkerrors.New("INVALID_SOURCE", "source must be one of: agent, portal, api", 400)

	// ErrNotImplemented is returned by stub methods during scaffold phase.
	ErrNotImplemented = sdkerrors.New("NOT_IMPLEMENTED", "not implemented", 501)
)
