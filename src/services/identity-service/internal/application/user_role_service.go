// Package application provides user-role assignment management for the identity service.
// [traces-to: US-FND-02.2.01, US-FND-02.2.02]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/identity-service/internal/domain"
	"github.com/motadata/platform/services/identity-service/internal/ports"
)

// UserRoleService handles user-role assignment operations.
type UserRoleService struct {
	userRoleRepo    ports.UserRoleRepository
	extUserRoleRepo ports.UserRoleExtendedRepository
	roleRepo        ports.RoleRepository
	pub             ports.EventPublisher
}

// NewUserRoleService creates a new UserRoleService.
func NewUserRoleService(
	userRoleRepo ports.UserRoleRepository,
	roleRepo ports.RoleRepository,
	pub ports.EventPublisher,
) *UserRoleService {
	return &UserRoleService{
		userRoleRepo: userRoleRepo,
		roleRepo:     roleRepo,
		pub:          pub,
	}
}

// SetExtUserRoleRepo sets the extended user-role repository for duplicate checking.
func (s *UserRoleService) SetExtUserRoleRepo(repo ports.UserRoleExtendedRepository) {
	s.extUserRoleRepo = repo
}

// AssignRoles assigns one or more roles to a user.
// [traces-to: US-FND-02.2.01]
func (s *UserRoleService) AssignRoles(ctx context.Context, tenantID, userID string, roleIDs []string) error {
	if userID == "" || len(roleIDs) == 0 {
		return domain.ErrMissingRequiredField
	}

	now := time.Now().UTC().Format(time.RFC3339)
	assignedIDs := make([]string, 0, len(roleIDs))

	for _, roleID := range roleIDs {
		// Verify role exists
		if _, err := s.roleRepo.GetByID(ctx, tenantID, roleID); err != nil {
			return domain.ErrRoleNotFound
		}

		// Check for duplicate assignment
		if s.extUserRoleRepo != nil {
			exists, err := s.extUserRoleRepo.Exists(ctx, tenantID, userID, roleID)
			if err == nil && exists {
				continue // Skip already assigned
			}
		}

		data := map[string]interface{}{
			"id":         uuid.New().String(),
			"tenant_id":  tenantID,
			"user_id":    userID,
			"role_id":    roleID,
			"created_at": now,
		}

		if _, err := s.userRoleRepo.Assign(ctx, tenantID, data); err != nil {
			return fmt.Errorf("assign role %s: %w", roleID, err)
		}
		assignedIDs = append(assignedIDs, roleID)
	}

	if len(assignedIDs) > 0 {
		eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "user", "roles_assigned")
		_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
			EventID:   uuid.New().String(),
			EventType: "identity.user.roles_assigned",
			TenantID:  tenantID,
			Timestamp: now,
			Payload: domain.UserRoleAssignedEvent{
				UserID:   userID,
				TenantID: tenantID,
				RoleIDs:  assignedIDs,
			},
		})
	}

	return nil
}

// RemoveRoles removes one or more roles from a user.
// [traces-to: US-FND-02.2.02]
func (s *UserRoleService) RemoveRoles(ctx context.Context, tenantID, userID string, roleIDs []string) error {
	if userID == "" || len(roleIDs) == 0 {
		return domain.ErrMissingRequiredField
	}

	removedIDs := make([]string, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		if _, err := s.userRoleRepo.Remove(ctx, tenantID, userID, roleID); err != nil {
			continue // Skip not-found silently
		}
		removedIDs = append(removedIDs, roleID)
	}

	if len(removedIDs) > 0 {
		eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "user", "roles_removed")
		_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
			EventID:   uuid.New().String(),
			EventType: "identity.user.roles_removed",
			TenantID:  tenantID,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Payload: domain.UserRoleRemovedEvent{
				UserID:   userID,
				TenantID: tenantID,
				RoleIDs:  removedIDs,
			},
		})
	}

	return nil
}

// ListUserRoles lists roles assigned to a user.
// [traces-to: US-FND-02.2.01]
func (s *UserRoleService) ListUserRoles(ctx context.Context, tenantID, userID string) ([]byte, error) {
	return s.userRoleRepo.ListByUser(ctx, tenantID, userID)
}
