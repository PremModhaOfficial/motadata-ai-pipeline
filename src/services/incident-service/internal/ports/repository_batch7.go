// Package ports provides extended repository interfaces for Batch 7 stories.
// [traces-to: US-INC-01.3.01, US-INC-01.3.03, US-INC-01.3.04, US-INC-01.3.05]
// [traces-to: US-INC-01.3.06, US-INC-01.3.07, US-INC-01.3.08]
package ports

import (
	"context"

	"github.com/motadata/platform/services/incident-service/internal/domain"
)

// IncidentListProvider extends IncidentRepository with advanced listing.
type IncidentListProvider interface {
	ListAdvanced(ctx context.Context, tenantID string, filters domain.ListFilters) ([]byte, error)
	CountByStatus(ctx context.Context, tenantID string) ([]byte, error)
}

// FilterPresetGetByID extends FilterPresetRepository with get-by-ID.
type FilterPresetGetByID interface {
	GetByID(ctx context.Context, tenantID, presetID string) ([]byte, error)
}

// FilterPresetUpdater extends FilterPresetRepository with update.
type FilterPresetUpdater interface {
	Update(ctx context.Context, tenantID, presetID string, data map[string]interface{}) ([]byte, error)
}
