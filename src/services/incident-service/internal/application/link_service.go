// Package application provides entity link management for the incident service.
// [traces-to: US-INC-01.5.01, US-INC-01.5.02, US-INC-01.5.03, US-INC-01.5.04]
// [traces-to: US-INC-01.5.05, US-INC-01.5.06]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/motadata/platform/pkg/errors"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/incident-service/internal/domain"
	"github.com/motadata/platform/services/incident-service/internal/ports"
)

// LinkService handles entity link CRUD operations.
type LinkService struct {
	linkRepo  ports.LinkRepository
	auditRepo ports.AuditRepository
	pub       ports.EventPublisher
}

// NewLinkService creates a new LinkService.
func NewLinkService(linkRepo ports.LinkRepository, auditRepo ports.AuditRepository, pub ports.EventPublisher) *LinkService {
	return &LinkService{linkRepo: linkRepo, auditRepo: auditRepo, pub: pub}
}

// AddLink creates a link between two entities.
func (s *LinkService) AddLink(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	sourceID, _ := data["source_id"].(string)
	if sourceID == "" {
		return nil, errors.ErrValidation.WithMessage("source_id is required")
	}
	targetID, _ := data["target_id"].(string)
	if targetID == "" {
		return nil, errors.ErrValidation.WithMessage("target_id is required")
	}
	if sourceID == targetID {
		return nil, domain.ErrSelfLink
	}

	linkType, _ := data["link_type"].(string)
	if linkType == "" {
		linkType = domain.LinkTypeRelated
	}
	if !domain.IsValidLinkType(linkType) {
		return nil, domain.ErrInvalidLinkType.WithMessage(
			fmt.Sprintf("invalid link type: %s", linkType))
	}

	actorID := extractActorID(ctx)
	id := uuid.New().String()
	now := time.Now().UTC()

	data["id"] = id
	data["link_type"] = linkType
	data["created_by"] = actorID
	data["created_at"] = now

	result, err := s.linkRepo.Add(ctx, tenantID, data)
	if err != nil {
		return nil, fmt.Errorf("add link: %w", err)
	}

	// Record audit entry for the source incident
	auditData := map[string]interface{}{
		"id":          uuid.New().String(),
		"tenant_id":   tenantID,
		"incident_id": sourceID,
		"actor_id":    actorID,
		"action":      domain.AuditActionLinkAdded,
		"field_name":  "link",
		"old_value":   "",
		"new_value":   fmt.Sprintf("%s:%s:%s", linkType, sourceID, targetID),
		"change_type": domain.AuditActionLinkAdded,
		"created_at":  now,
	}
	_, _ = s.auditRepo.Create(ctx, tenantID, auditData)

	// Publish link.added event
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.link.added",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.LinkAddedEvent{
			LinkID:   id,
			SourceID: sourceID,
			TargetID: targetID,
			LinkType: linkType,
			TenantID: tenantID,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "link", "added")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return result, nil
}

// RemoveLink removes an entity link.
func (s *LinkService) RemoveLink(ctx context.Context, tenantID, linkID string) error {
	if linkID == "" {
		return errors.ErrValidation.WithMessage("link_id is required")
	}

	_, err := s.linkRepo.Remove(ctx, tenantID, linkID)
	if err != nil {
		return fmt.Errorf("remove link: %w", err)
	}

	// Publish link.removed event
	actorID := extractActorID(ctx)
	now := time.Now().UTC()
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.link.removed",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.LinkRemovedEvent{
			LinkID:   linkID,
			TenantID: tenantID,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "link", "removed")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return nil
}

// ListLinks lists links for an incident.
func (s *LinkService) ListLinks(ctx context.Context, tenantID, incidentID string) ([]byte, error) {
	if incidentID == "" {
		return nil, errors.ErrValidation.WithMessage("incident_id is required")
	}
	return s.linkRepo.List(ctx, tenantID, incidentID)
}
