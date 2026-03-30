// Package application tests for UserService business logic.
// [traces-to: US-FND-02.1.01, US-FND-02.1.02, US-FND-02.1.03, US-FND-02.1.04, US-FND-02.1.05, US-FND-02.1.06]
package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/identity-service/internal/domain"
)

// publishedEvent is used by seed tests and user tests for event tracking.
// Note: role_seed_test.go references this type from its seedMockPublisher.
type publishedEvent struct {
	Subject string
	Event   *natspkg.NATSEvent
}

// --- Helper ---

func buildColumnarResult(data map[string]interface{}) []byte {
	cols := make([]string, 0, len(data))
	row := make([]interface{}, 0, len(data))
	for k, v := range data {
		cols = append(cols, k)
		row = append(row, v)
	}
	result := struct {
		Columns []string        `msgpack:"columns"`
		Rows    [][]interface{} `msgpack:"rows"`
		Total   int             `msgpack:"total"`
	}{
		Columns: cols,
		Rows:    [][]interface{}{row},
		Total:   1,
	}
	b, _ := msgpack.Marshal(result)
	return b
}

func buildUserColumnar(id, email, status string, version int) []byte {
	data := map[string]interface{}{
		"id":      id,
		"email":   email,
		"status":  status,
		"version": version,
	}
	return buildColumnarResult(data)
}

// --- Tests ---

// [traces-to: US-FND-02.1.01/TS-01]
func TestCreateUser_ValidInput_CreatesUserWithProfile(t *testing.T) {
	repo := &mockUserRepoShared{
		getByEmailFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return nil, domain.ErrUserNotFound
		},
	}
	pub := &mockEventPublisherShared{}
	svc := NewUserService(repo, pub)

	data := map[string]interface{}{
		"email":      "john@example.com",
		"password":   "Str0ng!Pass",
		"first_name": "John",
		"last_name":  "Doe",
		"phone":      "+1234567890",
	}
	result, err := svc.CreateUser(context.Background(), "t1", data)
	require.NoError(t, err)
	assert.NotNil(t, result)
}

// [traces-to: US-FND-02.1.01/TS-02, US-FND-02.1.02/TS-01]
func TestCreateUser_DuplicateEmail_ReturnsConflict(t *testing.T) {
	existingUser := buildUserColumnar("existing-id", "john@example.com", "active", 1)
	repo := &mockUserRepoShared{
		getByEmailFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return existingUser, nil
		},
	}
	pub := &mockEventPublisherShared{}
	svc := NewUserService(repo, pub)

	data := map[string]interface{}{
		"email":      "john@example.com",
		"password":   "Str0ng!Pass",
		"first_name": "John",
		"last_name":  "Doe",
	}
	_, err := svc.CreateUser(context.Background(), "t1", data)
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrEmailAlreadyExists)
}

// [traces-to: US-FND-02.1.01/TS-06]
func TestCreateUser_PublishesUserCreatedEvent(t *testing.T) {
	repo := &mockUserRepoShared{
		getByEmailFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return nil, domain.ErrUserNotFound
		},
	}
	pub := &mockEventPublisherShared{}
	svc := NewUserService(repo, pub)

	data := map[string]interface{}{
		"email":      "john@example.com",
		"password":   "Str0ng!Pass",
		"first_name": "John",
		"last_name":  "Doe",
	}
	_, err := svc.CreateUser(context.Background(), "t1", data)
	require.NoError(t, err)

	require.Len(t, pub.publishedEvents, 1)
	assert.Contains(t, pub.publishedEvents[0].Subject, "identity.user.event.created")
	assert.Equal(t, "identity.user.created", pub.publishedEvents[0].Event.EventType)
	assert.Equal(t, "t1", pub.publishedEvents[0].Event.TenantID)
}

// [traces-to: US-FND-02.1.03/TS-01]
func TestGetUser_ExistingUser_ReturnsFullProfile(t *testing.T) {
	userData := buildUserColumnar("u1", "john@example.com", "active", 1)
	repo := &mockUserRepoShared{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return userData, nil
		},
	}
	pub := &mockEventPublisherShared{}
	svc := NewUserService(repo, pub)

	result, err := svc.GetUser(context.Background(), "t1", "u1")
	require.NoError(t, err)
	assert.NotNil(t, result)
}

// [traces-to: US-FND-02.1.03/TS-02]
func TestGetUser_NonExistent_ReturnsNotFound(t *testing.T) {
	repo := &mockUserRepoShared{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return nil, nil
		},
	}
	pub := &mockEventPublisherShared{}
	svc := NewUserService(repo, pub)

	_, err := svc.GetUser(context.Background(), "t1", "nonexistent")
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrUserNotFound)
}

// [traces-to: US-FND-02.1.04/TS-01]
func TestUpdateUser_ValidChanges_UpdatesProfile(t *testing.T) {
	userData := buildUserColumnar("u1", "john@example.com", "active", 1)
	repo := &mockUserRepoShared{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return userData, nil
		},
	}
	pub := &mockEventPublisherShared{}
	svc := NewUserService(repo, pub)

	data := map[string]interface{}{
		"first_name": "Jane",
		"phone":      "+9876543210",
	}
	result, err := svc.UpdateUser(context.Background(), "t1", "u1", data)
	require.NoError(t, err)
	assert.NotNil(t, result)
}

// [traces-to: US-FND-02.1.04/TS-02]
func TestUpdateUser_PartialUpdate_OnlyChangedFields(t *testing.T) {
	userData := buildUserColumnar("u1", "john@example.com", "active", 1)
	var capturedData map[string]interface{}
	repo := &mockUserRepoShared{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return userData, nil
		},
		updateFn: func(_ context.Context, _, _ string, data map[string]interface{}, _ int) ([]byte, error) {
			capturedData = data
			return buildColumnarResult(data), nil
		},
	}
	pub := &mockEventPublisherShared{}
	svc := NewUserService(repo, pub)

	data := map[string]interface{}{
		"phone": "+9876543210",
	}
	_, err := svc.UpdateUser(context.Background(), "t1", "u1", data)
	require.NoError(t, err)
	assert.Equal(t, "+9876543210", capturedData["phone"])
}

// [traces-to: US-FND-02.1.04/TS-04]
func TestUpdateUser_PublishesUserUpdatedEvent(t *testing.T) {
	userData := buildUserColumnar("u1", "john@example.com", "active", 1)
	repo := &mockUserRepoShared{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return userData, nil
		},
	}
	pub := &mockEventPublisherShared{}
	svc := NewUserService(repo, pub)

	data := map[string]interface{}{"first_name": "Jane"}
	_, err := svc.UpdateUser(context.Background(), "t1", "u1", data)
	require.NoError(t, err)

	require.Len(t, pub.publishedEvents, 1)
	assert.Contains(t, pub.publishedEvents[0].Subject, "identity.user.event.updated")
	assert.Equal(t, "identity.user.updated", pub.publishedEvents[0].Event.EventType)
}

// [traces-to: US-FND-02.1.02/TS-02]
func TestUpdateUser_EmailChangeToDuplicate_ReturnsConflict(t *testing.T) {
	userData := buildUserColumnar("u1", "john@example.com", "active", 1)
	existingUser := buildUserColumnar("u2", "existing@example.com", "active", 1)
	repo := &mockUserRepoShared{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return userData, nil
		},
		getByEmailFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return existingUser, nil
		},
	}
	pub := &mockEventPublisherShared{}
	svc := NewUserService(repo, pub)

	data := map[string]interface{}{"email": "existing@example.com"}
	_, err := svc.UpdateUser(context.Background(), "t1", "u1", data)
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrEmailAlreadyExists)
}

// [traces-to: US-FND-02.1.05/TS-01]
func TestDeactivateUser_ActiveUser_SetsStatusDeactivated(t *testing.T) {
	userData := buildUserColumnar("u1", "john@example.com", "active", 1)
	repo := &mockUserRepoShared{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return userData, nil
		},
	}
	pub := &mockEventPublisherShared{}
	sessionRepo := &mockSessionRepoShared{}
	svc := NewUserServiceWithSessions(repo, sessionRepo, pub)

	result, err := svc.DeactivateUser(context.Background(), "t1", "u1")
	require.NoError(t, err)
	assert.NotNil(t, result)
}

// [traces-to: US-FND-02.1.05/TS-03]
func TestDeactivateUser_InvalidatesAllSessions(t *testing.T) {
	userData := buildUserColumnar("u1", "john@example.com", "active", 1)
	revokeAllCalled := false
	repo := &mockUserRepoShared{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return userData, nil
		},
	}
	sessionRepo := &mockSessionRepoShared{
		revokeAllForUserFn: func(_ context.Context, _, userID string) ([]byte, error) {
			assert.Equal(t, "u1", userID)
			revokeAllCalled = true
			return nil, nil
		},
	}
	pub := &mockEventPublisherShared{}
	svc := NewUserServiceWithSessions(repo, sessionRepo, pub)

	_, err := svc.DeactivateUser(context.Background(), "t1", "u1")
	require.NoError(t, err)
	assert.True(t, revokeAllCalled, "RevokeAllForUser should be called on deactivation")
}

// [traces-to: US-FND-02.1.05/TS-04]
func TestDeactivateUser_PublishesUserDeactivatedEvent_CSC014(t *testing.T) {
	userData := buildUserColumnar("u1", "john@example.com", "active", 1)
	repo := &mockUserRepoShared{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return userData, nil
		},
	}
	pub := &mockEventPublisherShared{}
	svc := NewUserServiceWithSessions(repo, nil, pub)

	_, err := svc.DeactivateUser(context.Background(), "t1", "u1")
	require.NoError(t, err)

	require.Len(t, pub.publishedEvents, 1)
	evt := pub.publishedEvents[0]
	assert.Contains(t, evt.Subject, "identity.user.event.deactivated")
	assert.Equal(t, "identity.user.deactivated", evt.Event.EventType)
	assert.Equal(t, "t1", evt.Event.TenantID)
	// Verify payload has required fields for CSC-014.
	payload, ok := evt.Event.Payload.(domain.UserDeactivatedEvent)
	require.True(t, ok)
	assert.Equal(t, "u1", payload.UserID)
	assert.Equal(t, "t1", payload.TenantID)
	assert.Equal(t, "deactivated", payload.Status)
}

// [traces-to: US-FND-02.1.06/TS-01]
func TestUpdateUser_DeactivatedUser_ReturnsForbidden(t *testing.T) {
	userData := buildUserColumnar("u1", "john@example.com", "deactivated", 1)
	repo := &mockUserRepoShared{
		getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return userData, nil
		},
	}
	pub := &mockEventPublisherShared{}
	svc := NewUserService(repo, pub)

	data := map[string]interface{}{"first_name": "Jane"}
	_, err := svc.UpdateUser(context.Background(), "t1", "u1", data)
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrUserDeactivated)
}
