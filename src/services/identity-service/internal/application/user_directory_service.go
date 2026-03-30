// Package application provides user directory listing and export for the identity service.
// [traces-to: US-FND-02.3.01, US-FND-02.3.02, US-FND-02.3.03]
package application

import (
	"context"
	"fmt"

	"github.com/motadata/platform/services/identity-service/internal/ports"
)

// UserDirectoryService handles user directory listing, filtering, and export.
type UserDirectoryService struct {
	userRepo      ports.UserRepository
	directoryRepo ports.UserDirectoryRepository
}

// NewUserDirectoryService creates a new UserDirectoryService.
func NewUserDirectoryService(
	userRepo ports.UserRepository,
	directoryRepo ports.UserDirectoryRepository,
) *UserDirectoryService {
	return &UserDirectoryService{
		userRepo:      userRepo,
		directoryRepo: directoryRepo,
	}
}

// ListUsersWithFilters lists users with advanced filtering and search.
// Supports filters: status, role, department, location, and free-text search.
// [traces-to: US-FND-02.3.01, US-FND-02.3.02]
func (s *UserDirectoryService) ListUsersWithFilters(ctx context.Context, tenantID string, filters map[string]interface{}, page, pageSize int) ([]byte, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	if s.directoryRepo != nil {
		result, err := s.directoryRepo.ListWithFilters(ctx, tenantID, filters, page, pageSize)
		if err != nil {
			return nil, fmt.Errorf("list users with filters: %w", err)
		}
		return result, nil
	}

	// Fallback to basic search if directory repo not available
	query := ""
	if q, ok := filters["query"].(string); ok {
		query = q
	}
	if query != "" {
		return s.userRepo.Search(ctx, tenantID, query, page, pageSize)
	}
	return s.userRepo.List(ctx, tenantID, page, pageSize)
}

// ExportUsers exports all users matching the given filters.
// [traces-to: US-FND-02.3.03]
func (s *UserDirectoryService) ExportUsers(ctx context.Context, tenantID string, filters map[string]interface{}) ([]byte, error) {
	if s.directoryRepo != nil {
		result, err := s.directoryRepo.Export(ctx, tenantID, filters)
		if err != nil {
			return nil, fmt.Errorf("export users: %w", err)
		}
		return result, nil
	}

	// Fallback: export all users up to 1000
	return s.userRepo.List(ctx, tenantID, 1, 1000)
}
