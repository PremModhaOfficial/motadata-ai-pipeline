// Package application provides tests for the authentication service.
// [traces-to: US-FND-01.1.01, US-FND-01.1.02, US-FND-01.1.03, US-FND-01.1.04, US-FND-01.1.05, US-FND-01.1.06, US-FND-01.1.07]
package application

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/services/identity-service/internal/domain"
)

// TestSignIn_ValidCredentials_ReturnsSessionToken tests successful login.
// [traces-to: US-FND-01.1.01/TS-01]
func TestSignIn_ValidCredentials_ReturnsSessionToken(t *testing.T) {
	password := "password123"
	hash, err := domain.HashPassword(password)
	require.NoError(t, err)

	userRepo := &mockUserRepoShared{
		getByEmailFn: func(_ context.Context, _, email string) ([]byte, error) {
			if email == "test@example.com" {
				return makeActiveUserBytesHelper(t, "user-001", "test@example.com", hash), nil
			}
			return nil, errors.ErrNotFound
		},
	}
	sessionRepo := &mockSessionRepoShared{}
	pub := &mockEventPublisherShared{}

	svc := NewAuthService(userRepo, sessionRepo, &mockResetRepoShared{}, pub)

	result, err := svc.Login(context.Background(), sharedTestTenantID, &domain.LoginRequest{
		Email:    "test@example.com",
		Password: password,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.NotEmpty(t, result.SessionToken)
	assert.Equal(t, "user-001", result.UserID)
	assert.Equal(t, "test@example.com", result.Email)
	assert.NotEmpty(t, result.ExpiresAt)

	// Verify sign-in event was published
	require.Len(t, pub.publishedEvents, 1)
	assert.Contains(t, pub.publishedEvents[0].Subject, "event.signed_in")
	assert.Equal(t, sharedTestTenantID, pub.publishedEvents[0].Event.TenantID)
}

// TestSignIn_WrongPassword_ReturnsInvalidCredentials tests wrong password.
// [traces-to: US-FND-01.1.02/TS-01]
func TestSignIn_WrongPassword_ReturnsInvalidCredentials(t *testing.T) {
	hash, _ := domain.HashPassword("correct-password")
	userRepo := &mockUserRepoShared{
		getByEmailFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return makeActiveUserBytesHelper(t, "user-001", "test@example.com", hash), nil
		},
	}

	svc := NewAuthService(userRepo, &mockSessionRepoShared{}, &mockResetRepoShared{}, &mockEventPublisherShared{})

	result, err := svc.Login(context.Background(), sharedTestTenantID, &domain.LoginRequest{
		Email:    "test@example.com",
		Password: "wrong-password",
	})

	assert.Nil(t, result)
	require.Error(t, err)
	var appErr *errors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, "INVALID_CREDENTIALS", appErr.Code)
}

// TestSignIn_NonExistentEmail_ReturnsSameGenericError tests unknown email.
// [traces-to: US-FND-01.1.02/TS-02]
func TestSignIn_NonExistentEmail_ReturnsSameGenericError(t *testing.T) {
	userRepo := &mockUserRepoShared{
		getByEmailFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return nil, errors.ErrNotFound
		},
	}

	svc := NewAuthService(userRepo, &mockSessionRepoShared{}, &mockResetRepoShared{}, &mockEventPublisherShared{})

	result, err := svc.Login(context.Background(), sharedTestTenantID, &domain.LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "any-password",
	})

	assert.Nil(t, result)
	require.Error(t, err)
	var appErr *errors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, "INVALID_CREDENTIALS", appErr.Code)
}

// TestSignIn_DeactivatedUser_ReturnsAccountDeactivated tests deactivated user.
// [traces-to: US-FND-01.1.03/TS-01]
func TestSignIn_DeactivatedUser_ReturnsAccountDeactivated(t *testing.T) {
	userRepo := &mockUserRepoShared{
		getByEmailFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return makeDeactivatedUserBytesHelper(t, "user-001", "deactivated@example.com"), nil
		},
	}

	svc := NewAuthService(userRepo, &mockSessionRepoShared{}, &mockResetRepoShared{}, &mockEventPublisherShared{})

	result, err := svc.Login(context.Background(), sharedTestTenantID, &domain.LoginRequest{
		Email:    "deactivated@example.com",
		Password: "any-password",
	})

	assert.Nil(t, result)
	require.Error(t, err)
	var appErr *errors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, "USER_DEACTIVATED", appErr.Code)
}

// TestValidateSession_ValidToken_ReturnsUserContext tests valid session.
// [traces-to: US-FND-01.1.04/TS-01]
func TestValidateSession_ValidToken_ReturnsUserContext(t *testing.T) {
	token := "valid-session-token-hex"
	tokenHash := domain.HashToken(token)

	sessionBytes, _ := msgpack.Marshal(&domain.Session{
		ID:        "sess-001",
		TenantID:  sharedTestTenantID,
		UserID:    "user-001",
		Token:     tokenHash,
		ExpiresAt: time.Now().UTC().Add(8 * time.Hour),
		IsRevoked: false,
		CreatedAt: time.Now().UTC(),
	})

	sessionRepo := &mockSessionRepoShared{
		getByTokenFn: func(_ context.Context, _, th string) ([]byte, error) {
			if th == tokenHash {
				return sessionBytes, nil
			}
			return nil, errors.ErrNotFound
		},
	}
	userRepo := &mockUserRepoShared{
		getByIDFn: func(_ context.Context, _, uid string) ([]byte, error) {
			if uid == "user-001" {
				return makeActiveUserBytesHelper(t, "user-001", "test@example.com", ""), nil
			}
			return nil, errors.ErrNotFound
		},
	}

	svc := NewAuthService(userRepo, sessionRepo, &mockResetRepoShared{}, &mockEventPublisherShared{})

	claims, err := svc.ValidateSession(context.Background(), sharedTestTenantID, token)

	require.NoError(t, err)
	require.NotNil(t, claims)
	assert.Equal(t, "user-001", claims.UserID)
	assert.Equal(t, sharedTestTenantID, claims.TenantID)
	assert.Equal(t, "test@example.com", claims.Email)
	assert.NotEmpty(t, claims.ExpiresAt)
}

// TestValidateSession_ExpiredToken_ReturnsUnauthorized tests expired session.
// [traces-to: US-FND-01.1.04/TS-02]
func TestValidateSession_ExpiredToken_ReturnsUnauthorized(t *testing.T) {
	token := "expired-token"
	tokenHash := domain.HashToken(token)

	sessionBytes, _ := msgpack.Marshal(&domain.Session{
		ID:        "sess-001",
		TenantID:  sharedTestTenantID,
		UserID:    "user-001",
		Token:     tokenHash,
		ExpiresAt: time.Now().UTC().Add(-1 * time.Hour),
		IsRevoked: false,
	})

	sessionRepo := &mockSessionRepoShared{
		getByTokenFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return sessionBytes, nil
		},
	}

	svc := NewAuthService(&mockUserRepoShared{}, sessionRepo, &mockResetRepoShared{}, &mockEventPublisherShared{})

	claims, err := svc.ValidateSession(context.Background(), sharedTestTenantID, token)

	assert.Nil(t, claims)
	require.Error(t, err)
	var appErr *errors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, "SESSION_EXPIRED", appErr.Code)
}

// TestValidateSession_MalformedToken_ReturnsUnauthorized tests empty token.
// [traces-to: US-FND-01.1.04/TS-03]
func TestValidateSession_MalformedToken_ReturnsUnauthorized(t *testing.T) {
	svc := NewAuthService(&mockUserRepoShared{}, &mockSessionRepoShared{}, &mockResetRepoShared{}, &mockEventPublisherShared{})

	claims, err := svc.ValidateSession(context.Background(), sharedTestTenantID, "")

	assert.Nil(t, claims)
	require.Error(t, err)
	var appErr *errors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, "UNAUTHORIZED", appErr.Code)
}

// TestSignOut_ValidSession_InvalidatesToken tests successful sign-out.
// [traces-to: US-FND-01.1.06/TS-01]
func TestSignOut_ValidSession_InvalidatesToken(t *testing.T) {
	revoked := false
	sessionRepo := &mockSessionRepoShared{
		revokeFn: func(_ context.Context, _, sid string) ([]byte, error) {
			assert.Equal(t, "sess-001", sid)
			revoked = true
			return []byte{}, nil
		},
	}
	pub := &mockEventPublisherShared{}

	svc := NewAuthService(&mockUserRepoShared{}, sessionRepo, &mockResetRepoShared{}, pub)

	err := svc.Logout(context.Background(), sharedTestTenantID, "sess-001")

	assert.NoError(t, err)
	assert.True(t, revoked, "session should have been revoked")
}

// TestSignOut_AlreadyInvalidated_ReturnsSuccess tests idempotent sign-out.
// [traces-to: US-FND-01.1.06/TS-02]
func TestSignOut_AlreadyInvalidated_ReturnsSuccess(t *testing.T) {
	sessionRepo := &mockSessionRepoShared{
		revokeFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return nil, errors.ErrNotFound
		},
	}

	svc := NewAuthService(&mockUserRepoShared{}, sessionRepo, &mockResetRepoShared{}, &mockEventPublisherShared{})

	err := svc.Logout(context.Background(), sharedTestTenantID, "already-revoked")

	assert.NoError(t, err)
}

// TestSignOut_PublishesSignedOutEvent tests event publication on sign-out.
// [traces-to: US-FND-01.1.06/TS-03]
func TestSignOut_PublishesSignedOutEvent(t *testing.T) {
	pub := &mockEventPublisherShared{}
	sessionRepo := &mockSessionRepoShared{}

	svc := NewAuthService(&mockUserRepoShared{}, sessionRepo, &mockResetRepoShared{}, pub)

	err := svc.Logout(context.Background(), sharedTestTenantID, "sess-001")

	require.NoError(t, err)
	require.Len(t, pub.publishedEvents, 1)
	assert.Contains(t, pub.publishedEvents[0].Subject, "event.signed_out")
}

// TestForceLogout_InvalidatesAllSessions tests admin force-logout.
// [traces-to: US-FND-01.1.07/TS-01]
func TestForceLogout_InvalidatesAllSessions(t *testing.T) {
	countBytes, _ := msgpack.Marshal(map[string]int{"count": 3})
	sessionRepo := &mockSessionRepoShared{
		revokeAllForUserFn: func(_ context.Context, _, uid string) ([]byte, error) {
			assert.Equal(t, "target-user", uid)
			return countBytes, nil
		},
	}
	pub := &mockEventPublisherShared{}

	svc := NewAuthService(&mockUserRepoShared{}, sessionRepo, &mockResetRepoShared{}, pub)

	count, err := svc.ForceLogout(context.Background(), sharedTestTenantID, "admin-001", "target-user")

	require.NoError(t, err)
	assert.Equal(t, 3, count)
}

// TestForceLogout_NoActiveSessions_ReturnsSuccess tests force-logout with no sessions.
// [traces-to: US-FND-01.1.07/TS-03]
func TestForceLogout_NoActiveSessions_ReturnsSuccess(t *testing.T) {
	countBytes, _ := msgpack.Marshal(map[string]int{"count": 0})
	sessionRepo := &mockSessionRepoShared{
		revokeAllForUserFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return countBytes, nil
		},
	}

	svc := NewAuthService(&mockUserRepoShared{}, sessionRepo, &mockResetRepoShared{}, &mockEventPublisherShared{})

	count, err := svc.ForceLogout(context.Background(), sharedTestTenantID, "admin-001", "target-user")

	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

// TestForceLogout_PublishesForceLogoutEvent tests event publication on force-logout.
// [traces-to: US-FND-01.1.07/TS-04]
func TestForceLogout_PublishesForceLogoutEvent(t *testing.T) {
	pub := &mockEventPublisherShared{}
	countBytes, _ := msgpack.Marshal(map[string]int{"count": 2})
	sessionRepo := &mockSessionRepoShared{
		revokeAllForUserFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return countBytes, nil
		},
	}

	svc := NewAuthService(&mockUserRepoShared{}, sessionRepo, &mockResetRepoShared{}, pub)

	_, err := svc.ForceLogout(context.Background(), sharedTestTenantID, "admin-001", "target-user")

	require.NoError(t, err)
	require.Len(t, pub.publishedEvents, 1)
	assert.Contains(t, pub.publishedEvents[0].Subject, "event.force_logout")
	assert.Equal(t, "admin-001", pub.publishedEvents[0].Event.ActorID)
}

// TestViewProfile_ReturnsUserDetails tests view own profile.
// [traces-to: US-FND-01.1.07]
func TestViewProfile_ReturnsUserDetails(t *testing.T) {
	userRepo := &mockUserRepoShared{
		getByIDFn: func(_ context.Context, _, uid string) ([]byte, error) {
			if uid == "user-001" {
				user := domain.User{
					ID:        "user-001",
					TenantID:  sharedTestTenantID,
					Email:     "test@example.com",
					FirstName: "Alice",
					LastName:  "Smith",
					Status:    "active",
					Timezone:  "UTC",
					Locale:    "en",
				}
				data, _ := msgpack.Marshal(&user)
				return data, nil
			}
			return nil, errors.ErrNotFound
		},
	}

	svc := NewAuthService(userRepo, &mockSessionRepoShared{}, &mockResetRepoShared{}, &mockEventPublisherShared{})

	profile, err := svc.ViewProfile(context.Background(), sharedTestTenantID, "user-001")

	require.NoError(t, err)
	require.NotNil(t, profile)
	assert.Equal(t, "user-001", profile.ID)
	assert.Equal(t, "test@example.com", profile.Email)
	assert.Equal(t, "Alice", profile.FirstName)
	assert.Equal(t, "Smith", profile.LastName)
}

// TestViewProfile_UserNotFound tests profile for non-existent user.
// [traces-to: US-FND-01.1.07]
func TestViewProfile_UserNotFound(t *testing.T) {
	svc := NewAuthService(&mockUserRepoShared{}, &mockSessionRepoShared{}, &mockResetRepoShared{}, &mockEventPublisherShared{})

	profile, err := svc.ViewProfile(context.Background(), sharedTestTenantID, "nonexistent")

	assert.Nil(t, profile)
	require.Error(t, err)
}

// TestLogin_RememberMe_ExtendedTTL tests 30-day session with remember-me.
// [traces-to: US-FND-01.1.03]
func TestLogin_RememberMe_ExtendedTTL(t *testing.T) {
	password := "password123"
	hash, _ := domain.HashPassword(password)

	userRepo := &mockUserRepoShared{
		getByEmailFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return makeActiveUserBytesHelper(t, "user-001", "test@example.com", hash), nil
		},
	}

	var createdSessionData map[string]interface{}
	sessionRepo := &mockSessionRepoShared{
		createFn: func(_ context.Context, _ string, data map[string]interface{}) ([]byte, error) {
			createdSessionData = data
			return []byte{}, nil
		},
	}

	svc := NewAuthService(userRepo, sessionRepo, &mockResetRepoShared{}, &mockEventPublisherShared{})

	result, err := svc.Login(context.Background(), sharedTestTenantID, &domain.LoginRequest{
		Email:      "test@example.com",
		Password:   password,
		RememberMe: true,
	})

	require.NoError(t, err)
	require.NotNil(t, result)

	// Parse the expiry and verify it's approximately 30 days from now
	expiresAt, parseErr := time.Parse(time.RFC3339, result.ExpiresAt)
	require.NoError(t, parseErr)
	expectedMinExpiry := time.Now().UTC().Add(29 * 24 * time.Hour)
	assert.True(t, expiresAt.After(expectedMinExpiry), "remember-me session should expire after ~30 days")

	require.NotNil(t, createdSessionData)
}

// TestLogin_DefaultTTL_8Hours tests standard session without remember-me.
// [traces-to: US-FND-01.1.03]
func TestLogin_DefaultTTL_8Hours(t *testing.T) {
	password := "password123"
	hash, _ := domain.HashPassword(password)

	userRepo := &mockUserRepoShared{
		getByEmailFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return makeActiveUserBytesHelper(t, "user-001", "test@example.com", hash), nil
		},
	}
	sessionRepo := &mockSessionRepoShared{}

	svc := NewAuthService(userRepo, sessionRepo, &mockResetRepoShared{}, &mockEventPublisherShared{})

	result, err := svc.Login(context.Background(), sharedTestTenantID, &domain.LoginRequest{
		Email:      "test@example.com",
		Password:   password,
		RememberMe: false,
	})

	require.NoError(t, err)
	require.NotNil(t, result)

	expiresAt, parseErr := time.Parse(time.RFC3339, result.ExpiresAt)
	require.NoError(t, parseErr)
	maxExpiry := time.Now().UTC().Add(9 * time.Hour)
	assert.True(t, expiresAt.Before(maxExpiry), "standard session should expire within ~8 hours")
}

// TestValidateSession_RevokedSession_ReturnsExpired tests revoked session detection.
// [traces-to: US-FND-01.1.04]
func TestValidateSession_RevokedSession_ReturnsExpired(t *testing.T) {
	token := "revoked-token"
	tokenHash := domain.HashToken(token)

	sessionBytes, _ := msgpack.Marshal(&domain.Session{
		ID:        "sess-001",
		TenantID:  sharedTestTenantID,
		UserID:    "user-001",
		Token:     tokenHash,
		ExpiresAt: time.Now().UTC().Add(8 * time.Hour),
		IsRevoked: true,
	})

	sessionRepo := &mockSessionRepoShared{
		getByTokenFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return sessionBytes, nil
		},
	}

	svc := NewAuthService(&mockUserRepoShared{}, sessionRepo, &mockResetRepoShared{}, &mockEventPublisherShared{})

	claims, err := svc.ValidateSession(context.Background(), sharedTestTenantID, token)

	assert.Nil(t, claims)
	require.Error(t, err)
	var appErr *errors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, "SESSION_EXPIRED", appErr.Code)
}
