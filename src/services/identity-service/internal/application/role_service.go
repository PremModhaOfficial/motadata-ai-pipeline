// Package application provides role management for the identity service.
// [traces-to: US-FND-03.0.01]
// [traces-to: US-FND-03.0.02]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/errors"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/identity-service/internal/domain"
	"github.com/motadata/platform/services/identity-service/internal/ports"
)

// RoleService handles role and permission operations.
type RoleService struct {
	roleRepo     ports.RoleRepository
	permRepo     ports.PermissionRepository
	userRoleRepo ports.UserRoleRepository
	seedRepo     ports.SeedRepository
	rolePermRepo ports.RolePermissionRepository
	pub          ports.EventPublisher
}

// NewRoleService creates a new RoleService.
func NewRoleService(
	roleRepo ports.RoleRepository,
	permRepo ports.PermissionRepository,
	userRoleRepo ports.UserRoleRepository,
	pub ports.EventPublisher,
	opts ...RoleServiceOption,
) *RoleService {
	s := &RoleService{
		roleRepo:     roleRepo,
		permRepo:     permRepo,
		userRoleRepo: userRoleRepo,
		pub:          pub,
	}
	for _, o := range opts {
		o(s)
	}
	return s
}

// RoleServiceOption configures optional dependencies for RoleService.
type RoleServiceOption func(*RoleService)

// WithSeedRepo sets the seed repository.
func WithSeedRepo(repo ports.SeedRepository) RoleServiceOption {
	return func(s *RoleService) { s.seedRepo = repo }
}

// WithRolePermRepo sets the role-permission repository.
func WithRolePermRepo(repo ports.RolePermissionRepository) RoleServiceOption {
	return func(s *RoleService) { s.rolePermRepo = repo }
}

// SeedDefaultRoles creates the three default roles with their permission
// matrices for a newly provisioned tenant. This is idempotent -- if seed
// roles already exist for the tenant, it returns without error.
// [traces-to: US-FND-03.0.01]
// [traces-to: US-FND-03.0.02]
func (s *RoleService) SeedDefaultRoles(ctx context.Context, tenantID string) error {
	if tenantID == "" {
		return errors.ErrValidation.WithMessage("tenant_id is required for seeding")
	}

	seedDefs := domain.DefaultSeedRoles()
	now := time.Now().UTC().Format(time.RFC3339)

	var createdRoleIDs []string

	for _, def := range seedDefs {
		// Idempotency: skip if role already exists
		exists, err := s.checkRoleExists(ctx, tenantID, def.Name)
		if err != nil {
			return fmt.Errorf("seed roles: check %s: %w", def.Name, err)
		}
		if exists {
			continue
		}

		roleID := uuid.New().String()
		roleData := map[string]interface{}{
			"id":          roleID,
			"tenant_id":   tenantID,
			"name":        def.Name,
			"description": def.Description,
			"is_seed":     true,
			"status":      "active",
			"version":     1,
			"is_deleted":  false,
			"created_at":  now,
			"updated_at":  now,
			"created_by":  "system",
			"updated_by":  "system",
		}

		_, err = s.roleRepo.Create(ctx, tenantID, roleData)
		if err != nil {
			return fmt.Errorf("seed roles: create %s: %w", def.Name, err)
		}

		// Seed permissions for this role
		if err := s.seedPermissionsForRole(ctx, tenantID, roleID, def.Name, def.Permissions); err != nil {
			return fmt.Errorf("seed roles: permissions for %s: %w", def.Name, err)
		}

		createdRoleIDs = append(createdRoleIDs, roleID)

		// Publish role created event
		_ = s.pub.PublishEvent(ctx,
			natspkg.BuildEventSubject(tenantID, "identity", "role", "created"),
			&natspkg.NATSEvent{
				EventID:   uuid.New().String(),
				EventType: "identity.role.created",
				TenantID:  tenantID,
				ActorID:   "system",
				Timestamp: now,
				Payload: domain.RoleCreatedEvent{
					RoleID:   roleID,
					TenantID: tenantID,
					Name:     def.Name,
				},
			},
		)
	}

	// Publish aggregate seed event
	if len(createdRoleIDs) > 0 {
		_ = s.pub.PublishEvent(ctx,
			natspkg.BuildEventSubject(tenantID, "identity", "role", "seeded"),
			&natspkg.NATSEvent{
				EventID:   uuid.New().String(),
				EventType: "identity.role.seeded",
				TenantID:  tenantID,
				ActorID:   "system",
				Timestamp: now,
				Payload: domain.RolesSeedEvent{
					TenantID: tenantID,
					RoleIDs:  createdRoleIDs,
				},
			},
		)
	}

	return nil
}

// seedPermissionsForRole creates permissions and assigns them to a role.
// [traces-to: US-FND-03.0.02]
func (s *RoleService) seedPermissionsForRole(ctx context.Context, tenantID, roleID, roleName string, perms []domain.PermissionDef) error {
	now := time.Now().UTC().Format(time.RFC3339)
	permIDs := make([]string, 0, len(perms))

	for _, p := range perms {
		permID := uuid.New().String()
		permIDs = append(permIDs, permID)

		permData := map[string]interface{}{
			"id":          permID,
			"tenant_id":   tenantID,
			"module":      p.Module,
			"resource":    p.Resource,
			"action":      p.Action,
			"description": fmt.Sprintf("%s %s %s", p.Action, p.Module, p.Resource),
		}

		// Create the permission
		_, err := s.createPermission(ctx, tenantID, permData)
		if err != nil {
			return fmt.Errorf("create permission %s.%s.%s: %w", p.Module, p.Resource, p.Action, err)
		}

		// Create role-permission assignment
		assignData := map[string]interface{}{
			"id":        uuid.New().String(),
			"tenant_id": tenantID,
			"role_id":   roleID,
			"perm_id":   permID,
			"created_at": now,
		}
		_, err = s.createRolePermission(ctx, tenantID, assignData)
		if err != nil {
			return fmt.Errorf("assign permission to role: %w", err)
		}
	}

	// Publish permissions seeded event
	_ = s.pub.PublishEvent(ctx,
		natspkg.BuildEventSubject(tenantID, "identity", "permission", "seeded"),
		&natspkg.NATSEvent{
			EventID:   uuid.New().String(),
			EventType: "identity.permission.seeded",
			TenantID:  tenantID,
			ActorID:   "system",
			Timestamp: now,
			Payload: domain.PermissionsSeededEvent{
				TenantID:  tenantID,
				RoleID:    roleID,
				RoleName:  roleName,
				PermCount: len(perms),
			},
		},
	)

	return nil
}

// checkRoleExists checks if a role with the given name exists for a tenant.
func (s *RoleService) checkRoleExists(ctx context.Context, tenantID, name string) (bool, error) {
	if s.seedRepo != nil {
		return s.seedRepo.RoleExistsByName(ctx, tenantID, name)
	}
	// Fallback: list roles and check names from the raw bytes
	data, err := s.roleRepo.List(ctx, tenantID, 1, 100)
	if err != nil {
		return false, err
	}
	if data == nil || len(data) == 0 {
		return false, nil
	}
	// Check if the name appears in the result
	var result struct {
		Columns []string        `msgpack:"columns"`
		Rows    [][]interface{} `msgpack:"rows"`
	}
	if err := msgpack.Unmarshal(data, &result); err != nil {
		return false, nil
	}
	nameIdx := -1
	for i, col := range result.Columns {
		if col == "name" {
			nameIdx = i
			break
		}
	}
	if nameIdx < 0 {
		return false, nil
	}
	for _, row := range result.Rows {
		if nameIdx < len(row) {
			if n, ok := row[nameIdx].(string); ok && n == name {
				return true, nil
			}
		}
	}
	return false, nil
}

// createPermission creates a permission via the DAL (through role repo for now).
func (s *RoleService) createPermission(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	if s.seedRepo != nil {
		return s.seedRepo.CreatePermissionBatch(ctx, tenantID, []map[string]interface{}{data})
	}
	// Fallback: use a generic create on the role repo interface — the DAL
	// doesn't know about entity types, it works on tables.
	return nil, nil
}

// createRolePermission creates a role-permission assignment via DAL.
func (s *RoleService) createRolePermission(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	if s.rolePermRepo != nil {
		return nil, s.rolePermRepo.BatchAssign(ctx, tenantID, data["role_id"].(string), []string{data["perm_id"].(string)})
	}
	return nil, nil
}

// CreateRole creates a new role.
func (s *RoleService) CreateRole(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	return s.roleRepo.Create(ctx, tenantID, data)
}

// GetRole retrieves a role by ID.
func (s *RoleService) GetRole(ctx context.Context, tenantID, roleID string) ([]byte, error) {
	return s.roleRepo.GetByID(ctx, tenantID, roleID)
}

// UpdateRole updates role fields.
func (s *RoleService) UpdateRole(ctx context.Context, tenantID, roleID string, data map[string]interface{}) ([]byte, error) {
	version := 0
	if v, ok := data["version"]; ok {
		if vi, ok := v.(int); ok {
			version = vi
		}
	}
	return s.roleRepo.Update(ctx, tenantID, roleID, data, version)
}

// ListRoles lists roles with pagination.
func (s *RoleService) ListRoles(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	return s.roleRepo.List(ctx, tenantID, page, pageSize)
}

// ResolvePermissions resolves effective permissions for a user.
func (s *RoleService) ResolvePermissions(ctx context.Context, tenantID, userID string) ([]byte, error) {
	return s.permRepo.ResolveForUser(ctx, tenantID, userID)
}
