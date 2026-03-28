// Package ports defines the interfaces (ports) for incident-core adapters.
// [traces-to: US-INC-01.1.01]
package ports

import (
	"context"

	"github.com/motadata/platform/services/incident-core/internal/domain"
)

// IncidentRepository defines data access operations for incidents.
type IncidentRepository interface {
	Create(ctx context.Context, incident *domain.Incident) error
	GetByID(ctx context.Context, id string) (*domain.Incident, error)
	Update(ctx context.Context, incident *domain.Incident) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filters ListFilters) ([]*domain.Incident, int64, error)
}

// AuditRepository defines data access operations for audit entries.
type AuditRepository interface {
	Create(ctx context.Context, entry *domain.AuditEntry) error
	ListByIncident(ctx context.Context, incidentID string, limit, offset int) ([]*domain.AuditEntry, int64, error)
}

// LinkRepository defines data access operations for incident links.
type LinkRepository interface {
	Create(ctx context.Context, link *domain.Link) error
	Delete(ctx context.Context, id string) error
	ListByIncident(ctx context.Context, incidentID string) ([]*domain.Link, error)
}

// PresetRepository defines data access operations for saved filter presets.
type PresetRepository interface {
	Create(ctx context.Context, preset *domain.Preset) error
	Delete(ctx context.Context, id string) error
	ListByOwner(ctx context.Context, ownerID string) ([]*domain.Preset, error)
}

// ListFilters holds filter criteria for listing incidents.
type ListFilters struct {
	Status    string `json:"status,omitempty"`
	Priority  string `json:"priority,omitempty"`
	Assignee  string `json:"assignee,omitempty"`
	Category  string `json:"category,omitempty"`
	Search    string `json:"search,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	Offset    int    `json:"offset,omitempty"`
	SortField string `json:"sort_field,omitempty"`
	SortDesc  bool   `json:"sort_desc,omitempty"`
}
