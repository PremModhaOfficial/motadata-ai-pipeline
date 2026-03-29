// Package application provides group management for the identity service.
// [traces-to: US-FND-02.2.01, US-FND-02.2.02, US-FND-02.2.03, US-FND-02.2.04]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vmihailenco/msgpack/v5"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/identity-service/internal/domain"
	"github.com/motadata/platform/services/identity-service/internal/ports"
)

// GroupService handles group and membership operations.
type GroupService struct {
	groupRepo      ports.GroupRepository
	membershipRepo ports.GroupMembershipRepository
	groupRoleRepo  ports.GroupRoleRepository
	extMemberRepo  ports.GroupMembershipExtendedRepository
	pub            ports.EventPublisher
}

// NewGroupService creates a new GroupService.
func NewGroupService(
	groupRepo ports.GroupRepository,
	membershipRepo ports.GroupMembershipRepository,
	groupRoleRepo ports.GroupRoleRepository,
	pub ports.EventPublisher,
) *GroupService {
	return &GroupService{
		groupRepo:      groupRepo,
		membershipRepo: membershipRepo,
		groupRoleRepo:  groupRoleRepo,
		pub:            pub,
	}
}

// GroupServiceOption is a functional option for GroupService.
type GroupServiceOption func(*GroupService)

// WithExtMemberRepo sets the extended membership repository.
func WithExtMemberRepo(repo ports.GroupMembershipExtendedRepository) GroupServiceOption {
	return func(s *GroupService) { s.extMemberRepo = repo }
}

// NewGroupServiceWithOptions creates a GroupService with functional options.
func NewGroupServiceWithOptions(
	groupRepo ports.GroupRepository,
	membershipRepo ports.GroupMembershipRepository,
	groupRoleRepo ports.GroupRoleRepository,
	pub ports.EventPublisher,
	opts ...GroupServiceOption,
) *GroupService {
	s := NewGroupService(groupRepo, membershipRepo, groupRoleRepo, pub)
	for _, o := range opts {
		o(s)
	}
	return s
}

// CreateGroup creates a new group with validation.
// [traces-to: US-FND-02.2.03]
func (s *GroupService) CreateGroup(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	name, _ := data["name"].(string)
	if err := domain.ValidateGroupName(name); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	group := domain.NewGroup(uuid.New().String(), tenantID, name)
	if desc, ok := data["description"].(string); ok {
		group.Description = desc
	}
	if createdBy, ok := data["created_by"].(string); ok {
		group.CreatedBy = createdBy
		group.UpdatedBy = createdBy
	}

	result, err := s.groupRepo.Create(ctx, tenantID, domain.GroupToMap(group))
	if err != nil {
		return nil, fmt.Errorf("create group: %w", err)
	}

	// Assign roles if provided
	if roleIDs, ok := data["role_ids"].([]interface{}); ok && len(roleIDs) > 0 {
		ids := make([]string, 0, len(roleIDs))
		for _, r := range roleIDs {
			if id, ok := r.(string); ok {
				ids = append(ids, id)
			}
		}
		if len(ids) > 0 {
			_, _ = s.groupRoleRepo.Set(ctx, tenantID, group.ID, ids)
		}
	}

	// Publish event
	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "group", "created")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.group.created",
		TenantID:  tenantID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.GroupCreatedEvent{
			GroupID:  group.ID,
			TenantID: tenantID,
			Name:     group.Name,
		},
	})

	return result, nil
}

// GetGroup retrieves a group by ID.
// [traces-to: US-FND-02.2.03]
func (s *GroupService) GetGroup(ctx context.Context, tenantID, groupID string) ([]byte, error) {
	result, err := s.groupRepo.GetByID(ctx, tenantID, groupID)
	if err != nil {
		return nil, domain.ErrGroupNotFound
	}
	return result, nil
}

// UpdateGroup updates group fields.
// [traces-to: US-FND-02.2.03]
func (s *GroupService) UpdateGroup(ctx context.Context, tenantID, groupID string, data map[string]interface{}) ([]byte, error) {
	// Validate name if being updated
	if name, ok := data["name"].(string); ok && name != "" {
		if err := domain.ValidateGroupName(name); err != nil {
			return nil, err
		}
	}

	currentBytes, err := s.groupRepo.GetByID(ctx, tenantID, groupID)
	if err != nil {
		return nil, domain.ErrGroupNotFound
	}

	version := extractVersionFromColumnar(currentBytes)
	result, err := s.groupRepo.Update(ctx, tenantID, groupID, data, version)
	if err != nil {
		return nil, fmt.Errorf("update group: %w", err)
	}

	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "group", "updated")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.group.updated",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.GroupUpdatedEvent{
			GroupID:  groupID,
			TenantID: tenantID,
		},
	})

	return result, nil
}

// DeleteGroup soft-deletes a group.
// [traces-to: US-FND-02.2.03]
func (s *GroupService) DeleteGroup(ctx context.Context, tenantID, groupID string) error {
	_, err := s.groupRepo.GetByID(ctx, tenantID, groupID)
	if err != nil {
		return domain.ErrGroupNotFound
	}

	if _, err := s.groupRepo.Delete(ctx, tenantID, groupID); err != nil {
		return fmt.Errorf("delete group: %w", err)
	}

	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "group", "deleted")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.group.deleted",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.GroupDeletedEvent{
			GroupID:  groupID,
			TenantID: tenantID,
		},
	})

	return nil
}

// ListGroups lists groups with pagination.
// [traces-to: US-FND-02.2.03]
func (s *GroupService) ListGroups(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	return s.groupRepo.List(ctx, tenantID, page, pageSize)
}

// AddMember adds a user to a group.
// [traces-to: US-FND-02.2.04]
func (s *GroupService) AddMember(ctx context.Context, tenantID, groupID, userID string) ([]byte, error) {
	// Check if already a member
	if s.extMemberRepo != nil {
		exists, err := s.extMemberRepo.Exists(ctx, tenantID, groupID, userID)
		if err == nil && exists {
			return nil, domain.ErrMemberAlreadyInGroup
		}
	}

	data := map[string]interface{}{
		"id":         uuid.New().String(),
		"tenant_id":  tenantID,
		"group_id":   groupID,
		"user_id":    userID,
		"created_at": time.Now().UTC().Format(time.RFC3339),
	}

	result, err := s.membershipRepo.Add(ctx, tenantID, data)
	if err != nil {
		return nil, fmt.Errorf("add member: %w", err)
	}

	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "group", "member_added")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.group.member_added",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.GroupMemberAddedEvent{
			GroupID:  groupID,
			UserID:   userID,
			TenantID: tenantID,
		},
	})

	return result, nil
}

// RemoveMember removes a user from a group.
// [traces-to: US-FND-02.2.04]
func (s *GroupService) RemoveMember(ctx context.Context, tenantID, groupID, userID string) error {
	if _, err := s.membershipRepo.Remove(ctx, tenantID, groupID, userID); err != nil {
		return fmt.Errorf("remove member: %w", err)
	}

	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "group", "member_removed")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.group.member_removed",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.GroupMemberRemovedEvent{
			GroupID:  groupID,
			UserID:   userID,
			TenantID: tenantID,
		},
	})

	return nil
}

// ListMembers lists members of a group.
// [traces-to: US-FND-02.2.04]
func (s *GroupService) ListMembers(ctx context.Context, tenantID, groupID string) ([]byte, error) {
	return s.membershipRepo.ListByGroup(ctx, tenantID, groupID)
}

// SetRoles sets the roles assigned to a group.
// [traces-to: US-FND-02.2.03]
func (s *GroupService) SetRoles(ctx context.Context, tenantID, groupID string, roleIDs []string) ([]byte, error) {
	result, err := s.groupRoleRepo.Set(ctx, tenantID, groupID, roleIDs)
	if err != nil {
		return nil, fmt.Errorf("set group roles: %w", err)
	}

	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "group", "roles_updated")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.group.roles_updated",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.GroupRolesUpdatedEvent{
			GroupID:  groupID,
			TenantID: tenantID,
			RoleIDs:  roleIDs,
		},
	})

	return result, nil
}

// decodeColumnarField extracts a named string from MsgPack columnar data.
func decodeColumnarField(data []byte, fieldName string) string {
	if data == nil {
		return ""
	}
	var result struct {
		Columns []string        `msgpack:"columns"`
		Rows    [][]interface{} `msgpack:"rows"`
	}
	if err := msgpack.Unmarshal(data, &result); err != nil || len(result.Rows) == 0 {
		return ""
	}
	for i, col := range result.Columns {
		if col == fieldName && i < len(result.Rows[0]) {
			if v, ok := result.Rows[0][i].(string); ok {
				return v
			}
		}
	}
	return ""
}
