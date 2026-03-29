// Package application provides shared test mocks and helpers for application tests.
// [traces-to: ALL]
package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/identity-service/internal/domain"
)

const sharedTestTenantID = "t-00000001"

// --- Shared Mock implementations ---

type mockUserRepoShared struct {
	getByEmailFn func(ctx context.Context, tenantID, email string) ([]byte, error)
	getByIDFn    func(ctx context.Context, tenantID, userID string) ([]byte, error)
	createFn     func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	updateFn     func(ctx context.Context, tenantID, userID string, data map[string]interface{}, version int) ([]byte, error)
	deactivateFn func(ctx context.Context, tenantID, userID string, version int) ([]byte, error)
	listFn       func(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
	searchFn     func(ctx context.Context, tenantID, query string, page, pageSize int) ([]byte, error)
}

func (m *mockUserRepoShared) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	if m.createFn != nil {
		return m.createFn(ctx, tenantID, data)
	}
	return nil, nil
}
func (m *mockUserRepoShared) GetByID(ctx context.Context, tenantID, userID string) ([]byte, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, tenantID, userID)
	}
	return nil, domain.ErrUserNotFound
}
func (m *mockUserRepoShared) GetByEmail(ctx context.Context, tenantID, email string) ([]byte, error) {
	if m.getByEmailFn != nil {
		return m.getByEmailFn(ctx, tenantID, email)
	}
	return nil, domain.ErrUserNotFound
}
func (m *mockUserRepoShared) Update(ctx context.Context, tenantID, userID string, data map[string]interface{}, version int) ([]byte, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, tenantID, userID, data, version)
	}
	return nil, nil
}
func (m *mockUserRepoShared) Deactivate(ctx context.Context, tenantID, userID string, version int) ([]byte, error) {
	if m.deactivateFn != nil {
		return m.deactivateFn(ctx, tenantID, userID, version)
	}
	return nil, nil
}
func (m *mockUserRepoShared) List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	if m.listFn != nil {
		return m.listFn(ctx, tenantID, page, pageSize)
	}
	return nil, nil
}
func (m *mockUserRepoShared) Search(ctx context.Context, tenantID, query string, page, pageSize int) ([]byte, error) {
	if m.searchFn != nil {
		return m.searchFn(ctx, tenantID, query, page, pageSize)
	}
	return nil, nil
}

type mockSessionRepoShared struct {
	createFn           func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	getByTokenFn       func(ctx context.Context, tenantID, token string) ([]byte, error)
	revokeFn           func(ctx context.Context, tenantID, sessionID string) ([]byte, error)
	revokeAllForUserFn func(ctx context.Context, tenantID, userID string) ([]byte, error)
}

func (m *mockSessionRepoShared) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	if m.createFn != nil {
		return m.createFn(ctx, tenantID, data)
	}
	return []byte{}, nil
}
func (m *mockSessionRepoShared) GetByToken(ctx context.Context, tenantID, token string) ([]byte, error) {
	if m.getByTokenFn != nil {
		return m.getByTokenFn(ctx, tenantID, token)
	}
	return nil, domain.ErrSessionNotFound
}
func (m *mockSessionRepoShared) Revoke(ctx context.Context, tenantID, sessionID string) ([]byte, error) {
	if m.revokeFn != nil {
		return m.revokeFn(ctx, tenantID, sessionID)
	}
	return []byte{}, nil
}
func (m *mockSessionRepoShared) RevokeAllForUser(ctx context.Context, tenantID, userID string) ([]byte, error) {
	if m.revokeAllForUserFn != nil {
		return m.revokeAllForUserFn(ctx, tenantID, userID)
	}
	return []byte{}, nil
}

type mockResetRepoShared struct{}

func (m *mockResetRepoShared) Create(_ context.Context, _ string, _ map[string]interface{}) ([]byte, error) {
	return nil, nil
}
func (m *mockResetRepoShared) GetByToken(_ context.Context, _, _ string) ([]byte, error) {
	return nil, nil
}
func (m *mockResetRepoShared) MarkUsed(_ context.Context, _, _ string) ([]byte, error) {
	return nil, nil
}

type mockEventPublisherShared struct {
	publishedEvents []sharedPublishedEvent
}

type sharedPublishedEvent struct {
	Subject string
	Event   *natspkg.NATSEvent
}

func (m *mockEventPublisherShared) PublishEvent(_ context.Context, subject string, event *natspkg.NATSEvent) error {
	m.publishedEvents = append(m.publishedEvents, sharedPublishedEvent{Subject: subject, Event: event})
	return nil
}

// --- Helper to create user bytes ---

func makeActiveUserBytesHelper(t *testing.T, id, email, passwordHash string) []byte {
	t.Helper()
	user := domain.User{
		ID:           id,
		TenantID:     sharedTestTenantID,
		Email:        email,
		FirstName:    "Test",
		LastName:     "User",
		Status:       "active",
		PasswordHash: passwordHash,
		Version:      1,
	}
	data, err := msgpack.Marshal(&user)
	require.NoError(t, err)
	return data
}

func makeDeactivatedUserBytesHelper(t *testing.T, id, email string) []byte {
	t.Helper()
	user := domain.User{
		ID:       id,
		TenantID: sharedTestTenantID,
		Email:    email,
		Status:   "deactivated",
		Version:  1,
	}
	data, err := msgpack.Marshal(&user)
	require.NoError(t, err)
	return data
}

func makeSessionBytesHelper(t *testing.T, id, userID, tokenHash string, expiresAt string, revoked bool) []byte {
	t.Helper()
	session := map[string]interface{}{
		"id":         id,
		"user_id":    userID,
		"token":      tokenHash,
		"expires_at": expiresAt,
		"is_revoked": revoked,
	}
	data, err := msgpack.Marshal(&session)
	require.NoError(t, err)
	return data
}
