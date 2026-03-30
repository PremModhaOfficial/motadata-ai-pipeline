// Package domain provides Batch 7 error types for views, filtering, and presets.
// [traces-to: US-INC-01.3.01, US-INC-01.3.03, US-INC-01.3.06, US-INC-01.3.08]
package domain

import "github.com/motadata/platform/pkg/errors"

// Batch 7 domain-specific sentinel errors.
var (
	ErrInvalidSortColumn  = errors.New("INVALID_SORT_COLUMN", "invalid sort column")
	ErrInvalidFilterValue = errors.New("INVALID_FILTER_VALUE", "invalid filter value")
	ErrPresetNameRequired = errors.New("PRESET_NAME_REQUIRED", "filter preset name is required")
	ErrExportFailed       = errors.New("EXPORT_FAILED", "incident export failed")
	ErrSearchQueryTooLong = errors.New("SEARCH_QUERY_TOO_LONG", "search query exceeds maximum length")
)
