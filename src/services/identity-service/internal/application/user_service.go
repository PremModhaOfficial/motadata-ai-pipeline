// Package application provides application services for the identity service.
// [traces-to: US-FND-02.1.01, US-FND-02.1.02, US-FND-02.1.03, US-FND-02.1.04, US-FND-02.1.05, US-FND-02.1.06]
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

// UserService handles user-related business operations.
type UserService struct {
	userRepo    ports.UserRepository
	sessionRepo ports.SessionRepository
	pub         ports.EventPublisher
}

// NewUserService creates a new UserService.
func NewUserService(userRepo ports.UserRepository, pub ports.EventPublisher) *UserService {
	return &UserService{
		userRepo: userRepo,
		pub:      pub,
	}
}

// NewUserServiceWithSessions creates a UserService with session repo for deactivation.
// [traces-to: US-FND-02.1.05]
func NewUserServiceWithSessions(
	userRepo ports.UserRepository,
	sessionRepo ports.SessionRepository,
	pub ports.EventPublisher,
) *UserService {
	return &UserService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		pub:         pub,
	}
}

// CreateUser creates a new user account.
// [traces-to: US-FND-02.1.01, US-FND-02.1.02]
func (s *UserService) CreateUser(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	email, _ := data["email"].(string)
	password, _ := data["password"].(string)
	firstName, _ := data["first_name"].(string)
	lastName, _ := data["last_name"].(string)

	// Check email uniqueness via DAL query.
	// [traces-to: US-FND-02.1.02]
	existingBytes, err := s.userRepo.GetByEmail(ctx, tenantID, domain.NormalizeEmail(email))
	if err == nil && existingBytes != nil {
		// Check if result has rows
		var result struct {
			Columns []string        `msgpack:"columns"`
			Rows    [][]interface{} `msgpack:"rows"`
		}
		if unmarshalErr := msgpack.Unmarshal(existingBytes, &result); unmarshalErr == nil && len(result.Rows) > 0 {
			return nil, domain.ErrEmailAlreadyExists
		}
	}

	userID := uuid.New().String()
	user, err := domain.NewUser(userID, tenantID, email, firstName, lastName, password)
	if err != nil {
		return nil, err
	}

	// Apply optional fields.
	if phone, ok := data["phone"].(string); ok {
		user.Phone = phone
	}
	if locID, ok := data["location_id"].(string); ok {
		user.LocationID = locID
	}
	if deptID, ok := data["department_id"].(string); ok {
		user.DepartmentID = deptID
	}

	result, err := s.userRepo.Create(ctx, tenantID, user.ToMap())
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	if result == nil {
		result = []byte{}
	}

	// Publish domain event.
	// [traces-to: US-FND-02.1.01/TS-06]
	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "user", "created")
	event := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.user.created",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.UserCreatedEvent{
			UserID:   userID,
			TenantID: tenantID,
			Email:    user.Email,
		},
	}
	if pubErr := s.pub.PublishEvent(ctx, eventSubject, event); pubErr != nil {
		// Log but don't fail the operation.
		_ = pubErr
	}

	return result, nil
}

// GetUser retrieves a user by ID.
// [traces-to: US-FND-02.1.03]
func (s *UserService) GetUser(ctx context.Context, tenantID, userID string) ([]byte, error) {
	result, err := s.userRepo.GetByID(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if result == nil {
		return nil, domain.ErrUserNotFound
	}
	return result, nil
}

// UpdateUser updates user fields.
// [traces-to: US-FND-02.1.04, US-FND-02.1.06]
func (s *UserService) UpdateUser(ctx context.Context, tenantID, userID string, data map[string]interface{}) ([]byte, error) {
	// Fetch the current user to check status.
	currentBytes, err := s.userRepo.GetByID(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("update user fetch: %w", err)
	}
	if currentBytes == nil {
		return nil, domain.ErrUserNotFound
	}

	// Decode the user status from columnar result.
	// [traces-to: US-FND-02.1.06/TS-01]
	userStatus := extractFieldFromColumnar(currentBytes, "status")
	if userStatus == domain.UserStatusDeactivated {
		return nil, domain.ErrUserDeactivated
	}

	// Check email uniqueness if email is being changed.
	// [traces-to: US-FND-02.1.02/TS-02]
	if newEmail, ok := data["email"].(string); ok && newEmail != "" {
		normalized := domain.NormalizeEmail(newEmail)
		existingBytes, lookupErr := s.userRepo.GetByEmail(ctx, tenantID, normalized)
		if lookupErr == nil && existingBytes != nil {
			var result struct {
				Columns []string        `msgpack:"columns"`
				Rows    [][]interface{} `msgpack:"rows"`
			}
			if unmarshalErr := msgpack.Unmarshal(existingBytes, &result); unmarshalErr == nil && len(result.Rows) > 0 {
				existingID := extractFieldFromColumnar(existingBytes, "id")
				if existingID != userID {
					return nil, domain.ErrEmailAlreadyExists
				}
			}
		}
		data["email"] = normalized
	}

	version := extractVersionFromColumnar(currentBytes)
	result, err := s.userRepo.Update(ctx, tenantID, userID, data, version)
	if err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}
	if result == nil {
		result = []byte{}
	}

	// Publish event.
	// [traces-to: US-FND-02.1.04/TS-04]
	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "user", "updated")
	event := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.user.updated",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.UserUpdatedEvent{
			UserID:   userID,
			TenantID: tenantID,
		},
	}
	_ = s.pub.PublishEvent(ctx, eventSubject, event)

	return result, nil
}

// DeactivateUser deactivates a user account (soft delete).
// [traces-to: US-FND-02.1.05]
func (s *UserService) DeactivateUser(ctx context.Context, tenantID, userID string) ([]byte, error) {
	// Fetch current user.
	currentBytes, err := s.userRepo.GetByID(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("deactivate user fetch: %w", err)
	}
	if currentBytes == nil {
		return nil, domain.ErrUserNotFound
	}

	version := extractVersionFromColumnar(currentBytes)
	result, err := s.userRepo.Deactivate(ctx, tenantID, userID, version)
	if err != nil {
		return nil, fmt.Errorf("deactivate user: %w", err)
	}
	if result == nil {
		result = []byte{}
	}

	// Invalidate all sessions.
	// [traces-to: US-FND-02.1.05/TS-03]
	if s.sessionRepo != nil {
		_, _ = s.sessionRepo.RevokeAllForUser(ctx, tenantID, userID)
	}

	// Publish domain event.
	// [traces-to: US-FND-02.1.05/TS-04]
	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "user", "deactivated")
	event := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.user.deactivated",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.UserDeactivatedEvent{
			UserID:   userID,
			TenantID: tenantID,
			Status:   domain.UserStatusDeactivated,
		},
	}
	_ = s.pub.PublishEvent(ctx, eventSubject, event)

	return result, nil
}

// ReactivateUser reactivates a deactivated user.
// [traces-to: US-FND-02.1.06]
func (s *UserService) ReactivateUser(ctx context.Context, tenantID, userID string) ([]byte, error) {
	currentBytes, err := s.userRepo.GetByID(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("reactivate user fetch: %w", err)
	}
	if currentBytes == nil {
		return nil, domain.ErrUserNotFound
	}

	userStatus := extractFieldFromColumnar(currentBytes, "status")
	if userStatus == domain.UserStatusActive {
		return nil, domain.ErrUserAlreadyActive
	}

	version := extractVersionFromColumnar(currentBytes)
	data := map[string]interface{}{
		"status": domain.UserStatusActive,
	}
	result, err := s.userRepo.Update(ctx, tenantID, userID, data, version)
	if err != nil {
		return nil, fmt.Errorf("reactivate user: %w", err)
	}

	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "user", "reactivated")
	event := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.user.reactivated",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.UserReactivatedEvent{
			UserID:   userID,
			TenantID: tenantID,
		},
	}
	_ = s.pub.PublishEvent(ctx, eventSubject, event)

	return result, nil
}

// ListUsers lists users with pagination.
func (s *UserService) ListUsers(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	return s.userRepo.List(ctx, tenantID, page, pageSize)
}

// SearchUsers searches users by query string.
func (s *UserService) SearchUsers(ctx context.Context, tenantID, query string, page, pageSize int) ([]byte, error) {
	return s.userRepo.Search(ctx, tenantID, query, page, pageSize)
}

// extractFieldFromColumnar extracts a string field from a MsgPack columnar result.
func extractFieldFromColumnar(data []byte, fieldName string) string {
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

// extractVersionFromColumnar extracts the version field from a MsgPack columnar result.
func extractVersionFromColumnar(data []byte) int {
	if data == nil {
		return 1
	}
	var result struct {
		Columns []string        `msgpack:"columns"`
		Rows    [][]interface{} `msgpack:"rows"`
	}
	if err := msgpack.Unmarshal(data, &result); err != nil || len(result.Rows) == 0 {
		return 1
	}
	for i, col := range result.Columns {
		if col == "version" && i < len(result.Rows[0]) {
			switch v := result.Rows[0][i].(type) {
			case int64:
				return int(v)
			case int:
				return v
			case uint64:
				return int(v)
			case int8:
				return int(v)
			}
		}
	}
	return 1
}
