// Package ports defines the inbound and outbound port interfaces for incident-core-service.
// [traces-to: scaffold]
package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-core/internal/domain"
)

// IncidentStorer defines the repository interface for Incident persistence.
type IncidentStorer interface {
	// Create inserts a new incident within a tenant-scoped transaction.
	Create(ctx context.Context, tx pgx.Tx, inc *domain.Incident) error
	// GetByID retrieves a single incident by ID (non-deleted only).
	GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.Incident, error)
	// Update applies changes to an existing incident with optimistic locking.
	Update(ctx context.Context, tx pgx.Tx, inc *domain.Incident) error
	// SoftDelete marks an incident as deleted.
	SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error
	// List returns incidents matching query parameters as encoded bytes.
	List(ctx context.Context, tx pgx.Tx, queryJSON []byte) ([]byte, error)
	// NextIncidentNumber generates the next sequential incident number.
	NextIncidentNumber(ctx context.Context, tx pgx.Tx) (int64, error)
}

// AuditStorer defines the repository interface for AuditEntry persistence.
type AuditStorer interface {
	// Create inserts a new audit entry within a tenant-scoped transaction.
	Create(ctx context.Context, tx pgx.Tx, entry *domain.AuditEntry) error
	// ListByIncident returns audit entries for an incident as encoded bytes.
	ListByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error)
}

// LinkStorer defines the repository interface for IncidentLink persistence.
type LinkStorer interface {
	// Create inserts a new incident link.
	Create(ctx context.Context, tx pgx.Tx, link *domain.IncidentLink) error
	// SoftDelete marks a link as deleted.
	SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error
	// ListByIncident returns links for an incident as encoded bytes.
	ListByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error)
}

// FilterPresetStorer defines the repository interface for SavedFilterPreset persistence.
type FilterPresetStorer interface {
	// Create inserts a new filter preset.
	Create(ctx context.Context, tx pgx.Tx, preset *domain.SavedFilterPreset) error
	// SoftDelete marks a preset as deleted.
	SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error
	// ListByOwner returns presets for an owner as encoded bytes.
	ListByOwner(ctx context.Context, tx pgx.Tx, ownerID uuid.UUID, queryJSON []byte) ([]byte, error)
}
