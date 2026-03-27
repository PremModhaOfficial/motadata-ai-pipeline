// Package application provides link use case orchestration for incident-core-service.
// [traces-to: US-INC-01.5.01]
// [traces-to: US-INC-01.5.02]
// [traces-to: US-INC-01.5.03]
// [traces-to: US-INC-01.5.04]
// [traces-to: US-INC-01.5.05]
// [traces-to: US-INC-01.5.06]
package application

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	sdkdb "github.com/motadata/platform/pkg/sdk/database"
	"github.com/motadata/platform/services/incident-core/internal/domain"
	"github.com/motadata/platform/services/incident-core/internal/ports"
)

// CreateLinkRequest is the inbound DTO for creating an incident link.
// [traces-to: US-INC-01.5.01]
type CreateLinkRequest struct {
	SourceID   uuid.UUID `json:"source_id"`
	TargetID   uuid.UUID `json:"target_id"`
	TargetType string    `json:"target_type"` // "incident", "problem", "change"
	LinkType   string    `json:"link_type"`   // "related", "caused_by", "duplicate"
	UserID     uuid.UUID `json:"user_id"`
}

// DeleteLinkRequest is the inbound DTO for deleting a link.
// [traces-to: US-INC-01.5.03]
type DeleteLinkRequest struct {
	ID      uuid.UUID `json:"id"`
	Version int       `json:"version"`
}

// LinkAppService orchestrates incident link use cases.
type LinkAppService struct {
	pool  *pgxpool.Pool
	links ports.LinkStorer
}

// NewLinkAppService creates a new LinkAppService.
func NewLinkAppService(pool *pgxpool.Pool, links ports.LinkStorer) *LinkAppService {
	return &LinkAppService{pool: pool, links: links}
}

// CreateLink creates a new incident link. For incident-to-incident links,
// it creates a bidirectional pair (two rows with source/target swapped).
// [traces-to: US-INC-01.5.01]
// [traces-to: US-INC-01.5.04]
// [traces-to: US-INC-01.5.05]
func (s *LinkAppService) CreateLink(ctx context.Context, schemaName, tenantID string, req json.RawMessage) (json.RawMessage, error) {
	var createReq CreateLinkRequest
	if err := json.Unmarshal(req, &createReq); err != nil {
		return nil, fmt.Errorf("unmarshal create link request: %w", err)
	}

	link := domain.NewIncidentLink(
		createReq.SourceID,
		createReq.TargetID,
		createReq.UserID,
		createReq.LinkType,
		createReq.TargetType,
	)

	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		// Create the forward link.
		if err := s.links.Create(ctx, tx, link); err != nil {
			return fmt.Errorf("create link: %w", err)
		}

		// For incident-to-incident links, create the reverse link (bidirectional).
		if createReq.TargetType == "incident" {
			reverseLink := domain.NewIncidentLink(
				createReq.TargetID,
				createReq.SourceID,
				createReq.UserID,
				createReq.LinkType,
				"incident",
			)
			if err := s.links.Create(ctx, tx, reverseLink); err != nil {
				return fmt.Errorf("create reverse link: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	result, err := json.Marshal(link)
	if err != nil {
		return nil, fmt.Errorf("marshal link response: %w", err)
	}
	return result, nil
}

// DeleteLink soft-deletes an incident link.
// [traces-to: US-INC-01.5.03]
func (s *LinkAppService) DeleteLink(ctx context.Context, schemaName string, id uuid.UUID, version int) error {
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.links.SoftDelete(ctx, tx, id, version); err != nil {
			return fmt.Errorf("delete link: %w", err)
		}
		return nil
	})
	return err
}

// ListByIncident returns links for a given incident.
// [traces-to: US-INC-01.5.02]
// [traces-to: US-INC-01.5.06]
func (s *LinkAppService) ListByIncident(ctx context.Context, schemaName string, incidentID uuid.UUID, queryJSON []byte) ([]byte, error) {
	var result []byte
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		result, err = s.links.ListByIncident(ctx, tx, incidentID, queryJSON)
		if err != nil {
			return fmt.Errorf("list links: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
