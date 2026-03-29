// Package application tests password reset service logic.
// [traces-to: US-FND-01.2.01, US-FND-01.2.02, US-FND-01.2.03, US-FND-01.2.04]
package application

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/services/identity-service/internal/domain"
)

const pwResetTenantID = "t-reset-001"

// mockResetRepo provides configurable password reset repository mock.
type mockResetRepo struct {
	createFn     func(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	getByTokenFn func(ctx context.Context, tenantID, token string) ([]byte, error)
	markUsedFn   func(ctx context.Context, tenantID, tokenID string) ([]byte, error)
}

func (m *mockResetRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	if m.createFn != nil {
		return m.createFn(ctx, tenantID, data)
	}
	return nil, nil
}

func (m *mockResetRepo) GetByToken(ctx context.Context, tenantID, token string) ([]byte, error) {
	if m.getByTokenFn != nil {
		return m.getByTokenFn(ctx, tenantID, token)
	}
	return nil, domain.ErrResetTokenInvalid
}

func (m *mockResetRepo) MarkUsed(ctx context.Context, tenantID, tokenID string) ([]byte, error) {
	if m.markUsedFn != nil {
		return m.markUsedFn(ctx, tenantID, tokenID)
	}
	return nil, nil
}

// TestRequestPasswordReset_Success verifies the happy path for password reset request.
// [traces-to: US-FND-01.2.01/TS-01]
func TestRequestPasswordReset_Success(t *testing.T) {
	hash, err := domain.HashPassword("OldPass123!")
	require.NoError(t, err)

	userBytes := makeActiveUserBytesHelper(t, "user-1", "user@example.com", hash)
	pub := &mockEventPublisherShared{}
	resetRepo := &mockResetRepo{}

	svc := NewAuthService(
		&mockUserRepoShared{
			getByEmailFn: func(_ context.Context, _, _ string) ([]byte, error) {
				return userBytes, nil
			},
			getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
				return userBytes, nil
			},
		},
		&mockSessionRepoShared{},
		resetRepo,
		pub,
	)

	err = svc.RequestPasswordReset(context.Background(), pwResetTenantID, "user@example.com")
	assert.NoError(t, err)

	// Should have published CSC-001 event
	assert.GreaterOrEqual(t, len(pub.publishedEvents), 1)
	found := false
	for _, e := range pub.publishedEvents {
		if e.Event.EventType == "identity.user.password_reset_requested" {
			found = true
			payload, ok := e.Event.Payload.(*domain.PasswordResetRequestedEventV2)
			require.True(t, ok)
			assert.Equal(t, "user-1", payload.UserID)
			assert.Equal(t, "user@example.com", payload.Email)
			assert.NotEmpty(t, payload.ResetToken)
			assert.NotEmpty(t, payload.ExpiresAt)
		}
	}
	assert.True(t, found, "CSC-001 event not published")
}

// TestRequestPasswordReset_UnknownEmail succeeds silently to prevent enumeration.
// [traces-to: US-FND-01.2.01/TS-02]
func TestRequestPasswordReset_UnknownEmail(t *testing.T) {
	pub := &mockEventPublisherShared{}
	svc := NewAuthService(
		&mockUserRepoShared{}, // GetByEmail returns ErrUserNotFound by default
		&mockSessionRepoShared{},
		&mockResetRepo{},
		pub,
	)

	err := svc.RequestPasswordReset(context.Background(), pwResetTenantID, "nonexistent@example.com")
	assert.NoError(t, err, "should not reveal that user does not exist")
	assert.Empty(t, pub.publishedEvents, "no event should be published for unknown user")
}

// TestRequestPasswordReset_EmptyEmail returns validation error.
// [traces-to: US-FND-01.2.01/TS-03]
func TestRequestPasswordReset_EmptyEmail(t *testing.T) {
	svc := NewAuthService(
		&mockUserRepoShared{},
		&mockSessionRepoShared{},
		&mockResetRepo{},
		&mockEventPublisherShared{},
	)

	err := svc.RequestPasswordReset(context.Background(), pwResetTenantID, "")
	assert.Error(t, err)
}

// TestConfirmPasswordReset_Success verifies token validation and password update.
// [traces-to: US-FND-01.2.02/TS-01]
func TestConfirmPasswordReset_Success(t *testing.T) {
	// Create a valid token
	rawToken := "abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890"
	tokenHash := domain.HashToken(rawToken)
	expiresAt := time.Now().UTC().Add(23 * time.Hour)

	storedToken := domain.PasswordResetToken{
		ID:        "tok-1",
		TenantID:  pwResetTenantID,
		UserID:    "user-1",
		Token:     tokenHash,
		ExpiresAt: expiresAt,
		// UsedAt is zero = not used
	}
	tokenBytes, err := msgpack.Marshal(&storedToken)
	require.NoError(t, err)

	hash, err := domain.HashPassword("OldPass123!")
	require.NoError(t, err)
	userBytes := makeActiveUserBytesHelper(t, "user-1", "user@example.com", hash)

	pub := &mockEventPublisherShared{}
	updated := false

	svc := NewAuthService(
		&mockUserRepoShared{
			getByIDFn: func(_ context.Context, _, _ string) ([]byte, error) {
				return userBytes, nil
			},
			updateFn: func(_ context.Context, _, _ string, data map[string]interface{}, _ int) ([]byte, error) {
				updated = true
				assert.NotEmpty(t, data["password_hash"])
				return userBytes, nil
			},
		},
		&mockSessionRepoShared{},
		&mockResetRepo{
			getByTokenFn: func(_ context.Context, _, _ string) ([]byte, error) {
				return tokenBytes, nil
			},
			markUsedFn: func(_ context.Context, _, _ string) ([]byte, error) {
				return nil, nil
			},
		},
		pub,
	)

	data := map[string]interface{}{
		"token":        rawToken,
		"new_password": "NewPass456!",
	}
	err = svc.ConfirmPasswordReset(context.Background(), pwResetTenantID, data)
	assert.NoError(t, err)
	assert.True(t, updated, "user password should be updated")

	// Should publish password_reset_completed event
	found := false
	for _, e := range pub.publishedEvents {
		if e.Event.EventType == "identity.user.password_reset_completed" {
			found = true
		}
	}
	assert.True(t, found, "completion event not published")
}

// TestConfirmPasswordReset_ExpiredToken fails with expired token.
// [traces-to: US-FND-01.2.03/TS-01]
func TestConfirmPasswordReset_ExpiredToken(t *testing.T) {
	rawToken := "expired1234567890expired1234567890expired1234567890expired12345678"
	tokenHash := domain.HashToken(rawToken)
	expiresAt := time.Now().UTC().Add(-1 * time.Hour) // expired

	storedToken := domain.PasswordResetToken{
		ID:        "tok-2",
		TenantID:  pwResetTenantID,
		UserID:    "user-1",
		Token:     tokenHash,
		ExpiresAt: expiresAt,
	}
	tokenBytes, _ := msgpack.Marshal(&storedToken)

	svc := NewAuthService(
		&mockUserRepoShared{},
		&mockSessionRepoShared{},
		&mockResetRepo{
			getByTokenFn: func(_ context.Context, _, _ string) ([]byte, error) {
				return tokenBytes, nil
			},
		},
		&mockEventPublisherShared{},
	)

	data := map[string]interface{}{
		"token":        rawToken,
		"new_password": "NewPass456!",
	}
	err := svc.ConfirmPasswordReset(context.Background(), pwResetTenantID, data)
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrResetTokenInvalid)
}

// TestConfirmPasswordReset_UsedToken fails with already-used token.
// [traces-to: US-FND-01.2.02/TS-02]
func TestConfirmPasswordReset_UsedToken(t *testing.T) {
	rawToken := "usedtoken1234567890usedtoken1234567890usedtoken1234567890usedtok"
	tokenHash := domain.HashToken(rawToken)

	storedToken := domain.PasswordResetToken{
		ID:        "tok-3",
		TenantID:  pwResetTenantID,
		UserID:    "user-1",
		Token:     tokenHash,
		ExpiresAt: time.Now().UTC().Add(23 * time.Hour),
		UsedAt:    time.Now().UTC(), // already used
	}
	tokenBytes, _ := msgpack.Marshal(&storedToken)

	svc := NewAuthService(
		&mockUserRepoShared{},
		&mockSessionRepoShared{},
		&mockResetRepo{
			getByTokenFn: func(_ context.Context, _, _ string) ([]byte, error) {
				return tokenBytes, nil
			},
		},
		&mockEventPublisherShared{},
	)

	data := map[string]interface{}{
		"token":        rawToken,
		"new_password": "NewPass456!",
	}
	err := svc.ConfirmPasswordReset(context.Background(), pwResetTenantID, data)
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrResetTokenInvalid)
}

// TestConfirmPasswordReset_WeakPassword fails with weak password.
// [traces-to: US-FND-01.2.02/TS-03]
func TestConfirmPasswordReset_WeakPassword(t *testing.T) {
	svc := NewAuthService(
		&mockUserRepoShared{},
		&mockSessionRepoShared{},
		&mockResetRepo{},
		&mockEventPublisherShared{},
	)

	data := map[string]interface{}{
		"token":        "somevalidtoken1234567890somevalidtoken1234567890somevalidtoken12",
		"new_password": "weak",
	}
	err := svc.ConfirmPasswordReset(context.Background(), pwResetTenantID, data)
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrPasswordTooWeak)
}
