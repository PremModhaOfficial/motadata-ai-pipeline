// Package application provides the FilterPresetService for saving, loading,
// and deleting named filter configurations.
// [traces-to: US-INC-01.3.06]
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

// FilterPresetService handles CRUD operations for filter presets.
type FilterPresetService struct {
	presetRepo ports.FilterPresetRepository
	pub        ports.EventPublisher
}

// NewFilterPresetService creates a new FilterPresetService.
func NewFilterPresetService(presetRepo ports.FilterPresetRepository, pub ports.EventPublisher) *FilterPresetService {
	return &FilterPresetService{presetRepo: presetRepo, pub: pub}
}

// Save creates a new filter preset for the current user.
func (s *FilterPresetService) Save(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	name, _ := data["name"].(string)
	if name == "" {
		return nil, domain.ErrPresetNameRequired
	}

	filters, _ := data["filters"].(string)
	if filters == "" {
		return nil, errors.ErrValidation.WithMessage("filters payload is required")
	}

	actorID := extractActorID(ctx)
	id := uuid.New().String()
	now := time.Now().UTC()

	data["id"] = id
	data["tenant_id"] = tenantID
	data["user_id"] = actorID
	data["is_deleted"] = false
	data["is_default"] = false
	data["created_at"] = now
	data["updated_at"] = now

	result, err := s.presetRepo.Create(ctx, tenantID, data)
	if err != nil {
		return nil, fmt.Errorf("save filter preset: %w", err)
	}

	// Publish preset.created event
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.preset.created",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.FilterPresetCreatedEvent{
			PresetID: id,
			TenantID: tenantID,
			UserID:   actorID,
			Name:     name,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "preset", "created")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return result, nil
}

// List returns all filter presets for the current user.
func (s *FilterPresetService) List(ctx context.Context, tenantID string) ([]byte, error) {
	actorID := extractActorID(ctx)
	return s.presetRepo.List(ctx, tenantID, actorID)
}

// Delete removes a filter preset.
func (s *FilterPresetService) Delete(ctx context.Context, tenantID, presetID string) ([]byte, error) {
	if presetID == "" {
		return nil, errors.ErrValidation.WithMessage("preset_id is required")
	}

	actorID := extractActorID(ctx)
	result, err := s.presetRepo.Delete(ctx, tenantID, presetID)
	if err != nil {
		return nil, fmt.Errorf("delete filter preset: %w", err)
	}

	// Publish preset.deleted event
	now := time.Now().UTC()
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.preset.deleted",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.FilterPresetDeletedEvent{
			PresetID: presetID,
			TenantID: tenantID,
			UserID:   actorID,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "preset", "deleted")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return result, nil
}
