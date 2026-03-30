// Package application provides location management for the identity service.
// [traces-to: US-FND-02.4.01, US-FND-02.4.02, US-FND-02.4.03, US-FND-02.4.04, US-FND-02.4.05]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/motadata/platform/services/identity-service/internal/ports"
)

// LocationService handles location hierarchy operations.
type LocationService struct {
	locationRepo ports.LocationRepository
}

// NewLocationService creates a new LocationService.
func NewLocationService(locationRepo ports.LocationRepository) *LocationService {
	return &LocationService{locationRepo: locationRepo}
}

// CreateLocation creates a new location.
func (s *LocationService) CreateLocation(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	if _, ok := data["id"]; !ok {
		data["id"] = uuid.New().String()
	}
	data["tenant_id"] = tenantID
	data["created_at"] = now
	data["updated_at"] = now
	data["version"] = 1

	result, err := s.locationRepo.Create(ctx, tenantID, data)
	if err != nil {
		return nil, fmt.Errorf("create location: %w", err)
	}
	return result, nil
}

// GetLocation retrieves a location by ID.
func (s *LocationService) GetLocation(ctx context.Context, tenantID, locationID string) ([]byte, error) {
	result, err := s.locationRepo.GetByID(ctx, tenantID, locationID)
	if err != nil {
		return nil, fmt.Errorf("get location: %w", err)
	}
	return result, nil
}

// UpdateLocation updates location fields.
func (s *LocationService) UpdateLocation(ctx context.Context, tenantID, locationID string, data map[string]interface{}) ([]byte, error) {
	data["updated_at"] = time.Now().UTC().Format(time.RFC3339)
	version := 0
	if v, ok := data["version"]; ok {
		if vi, ok2 := v.(int); ok2 {
			version = vi
		}
		delete(data, "version")
	}
	result, err := s.locationRepo.Update(ctx, tenantID, locationID, data, version)
	if err != nil {
		return nil, fmt.Errorf("update location: %w", err)
	}
	return result, nil
}

// DeleteLocation soft-deletes a location.
func (s *LocationService) DeleteLocation(ctx context.Context, tenantID, locationID string) error {
	_, err := s.locationRepo.Delete(ctx, tenantID, locationID)
	if err != nil {
		return fmt.Errorf("delete location: %w", err)
	}
	return nil
}

// Tree retrieves the location hierarchy tree.
func (s *LocationService) Tree(ctx context.Context, tenantID string) ([]byte, error) {
	result, err := s.locationRepo.Tree(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("location tree: %w", err)
	}
	return result, nil
}
