// Package domain provides tests for authentication domain logic.
// [traces-to: US-FND-01.1.01, US-FND-01.1.02, US-FND-01.1.03, US-FND-01.1.04, US-FND-01.1.05]
package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSignIn_EmailNormalization_TrimsAndLowercases validates email normalization.
// [traces-to: US-FND-01.1.01/TS-02]
func TestSignIn_EmailNormalization_TrimsAndLowercases(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"  Test@Example.COM  ", "test@example.com"},
		{"USER@DOMAIN.IO", "user@domain.io"},
		{" alice@test.org ", "alice@test.org"},
		{"", ""},
	}
	for _, tc := range tests {
		got := NormalizeEmail(tc.input)
		assert.Equal(t, tc.expected, got, "NormalizeEmail(%q)", tc.input)
	}
}

// TestSignIn_EmptyEmail_ReturnsValidationError validates empty email rejection.
// [traces-to: US-FND-01.1.01/TS-03]
func TestSignIn_EmptyEmail_ReturnsValidationError(t *testing.T) {
	err := ValidateLoginRequest(&LoginRequest{Email: "", Password: "pass123"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "email is required")
}

// TestSignIn_EmptyPassword_ReturnsValidationError validates empty password rejection.
// [traces-to: US-FND-01.1.01/TS-04]
func TestSignIn_EmptyPassword_ReturnsValidationError(t *testing.T) {
	err := ValidateLoginRequest(&LoginRequest{Email: "test@example.com", Password: ""})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "password is required")
}

// TestSignIn_InvalidEmailFormat_ReturnsFormatError validates email format checking.
// [traces-to: US-FND-01.1.01/TS-05]
func TestSignIn_InvalidEmailFormat_ReturnsFormatError(t *testing.T) {
	invalids := []string{
		"not-an-email",
		"@missing.domain",
		"user@",
		"user@.com",
		"user @example.com",
	}
	for _, email := range invalids {
		err := ValidateLoginRequest(&LoginRequest{Email: email, Password: "pass123"})
		require.Error(t, err, "expected error for email: %s", email)
		assert.Contains(t, err.Error(), "invalid email format")
	}
}

// TestSignIn_ValidEmail_PassesValidation ensures valid emails pass.
// [traces-to: US-FND-01.1.01/TS-02]
func TestSignIn_ValidEmail_PassesValidation(t *testing.T) {
	err := ValidateLoginRequest(&LoginRequest{
		Email:    "user@example.com",
		Password: "password123",
	})
	assert.NoError(t, err)
}

// TestSignIn_NilRequest_ReturnsError ensures nil request is rejected.
// [traces-to: US-FND-01.1.01/TS-03]
func TestSignIn_NilRequest_ReturnsError(t *testing.T) {
	err := ValidateLoginRequest(nil)
	require.Error(t, err)
}

// TestUser_IsActive_ReturnsTrueWhenActive verifies active user check.
// [traces-to: US-FND-01.1.03/TS-02]
func TestUser_IsActive_ReturnsTrueWhenActive(t *testing.T) {
	user := &User{Status: "active"}
	assert.True(t, user.IsActive())
}

// TestUser_IsActive_ReturnsFalseWhenDeactivated verifies deactivated user check.
// [traces-to: US-FND-01.1.03/TS-02]
func TestUser_IsActive_ReturnsFalseWhenDeactivated(t *testing.T) {
	user := &User{Status: "deactivated"}
	assert.False(t, user.IsActive())
}

// TestUser_IsActive_CaseInsensitive verifies status comparison is case-insensitive.
// [traces-to: US-FND-01.1.03/TS-02]
func TestUser_IsActive_CaseInsensitive(t *testing.T) {
	user := &User{Status: "Active"}
	assert.True(t, user.IsActive())
}

// TestSession_IsExpired_ReturnsTrueAfterTimeout verifies expired sessions.
// [traces-to: US-FND-01.1.05/TS-01]
func TestSession_IsExpired_ReturnsTrueAfterTimeout(t *testing.T) {
	session := &Session{
		ExpiresAt: time.Now().UTC().Add(-1 * time.Hour),
	}
	assert.True(t, session.IsExpired())
}

// TestSession_IsExpired_ReturnsFalseWithinTimeout verifies active sessions.
// [traces-to: US-FND-01.1.05/TS-02]
func TestSession_IsExpired_ReturnsFalseWithinTimeout(t *testing.T) {
	session := &Session{
		ExpiresAt: time.Now().UTC().Add(1 * time.Hour),
	}
	assert.False(t, session.IsExpired())
}

// TestSession_IsExpiredAt_Deterministic verifies deterministic expiry check.
// [traces-to: US-FND-01.1.05/TS-01]
func TestSession_IsExpiredAt_Deterministic(t *testing.T) {
	exp := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	session := &Session{ExpiresAt: exp}

	before := time.Date(2025, 1, 1, 11, 0, 0, 0, time.UTC)
	after := time.Date(2025, 1, 1, 13, 0, 0, 0, time.UTC)

	assert.False(t, session.IsExpiredAt(before))
	assert.True(t, session.IsExpiredAt(after))
}

// TestSession_ExtendExpiry_UpdatesLastActivity verifies session extension.
// [traces-to: US-FND-01.1.05/TS-03]
func TestSession_ExtendExpiry_UpdatesLastActivity(t *testing.T) {
	session := &Session{
		ExpiresAt: time.Now().UTC().Add(-1 * time.Minute), // expired
	}
	assert.True(t, session.IsExpired())

	session.ExtendExpiry(8 * time.Hour)
	assert.False(t, session.IsExpired())
	assert.True(t, session.ExpiresAt.After(time.Now().UTC()))
}

// TestPasswordResetToken_IsValid verifies reset token validity.
// [traces-to: US-FND-01.1.04]
func TestPasswordResetToken_IsValid(t *testing.T) {
	t.Run("valid token", func(t *testing.T) {
		token := &PasswordResetToken{
			ExpiresAt: time.Now().UTC().Add(1 * time.Hour),
		}
		assert.True(t, token.IsValid())
	})

	t.Run("expired token", func(t *testing.T) {
		token := &PasswordResetToken{
			ExpiresAt: time.Now().UTC().Add(-1 * time.Hour),
		}
		assert.False(t, token.IsValid())
	})

	t.Run("used token", func(t *testing.T) {
		token := &PasswordResetToken{
			ExpiresAt: time.Now().UTC().Add(1 * time.Hour),
			UsedAt:    time.Now().UTC(),
		}
		assert.False(t, token.IsValid())
	})
}

// TestHashPassword_Argon2id validates password hashing and verification.
// [traces-to: US-FND-01.1.01]
func TestHashPassword_Argon2id(t *testing.T) {
	password := "MySecureP@ss123"
	hash, err := HashPassword(password)
	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.Contains(t, hash, "$argon2id$")

	// Verify correct password
	assert.True(t, VerifyPassword(password, hash))

	// Verify wrong password
	assert.False(t, VerifyPassword("WrongPassword", hash))
}

// TestHashPassword_UniqueSalts verifies each hash uses a unique salt.
// [traces-to: US-FND-01.1.01]
func TestHashPassword_UniqueSalts(t *testing.T) {
	h1, err := HashPassword("password")
	require.NoError(t, err)
	h2, err := HashPassword("password")
	require.NoError(t, err)
	assert.NotEqual(t, h1, h2, "same password should produce different hashes (different salts)")
}

// TestVerifyPassword_MalformedHash verifies handling of malformed hashes.
// [traces-to: US-FND-01.1.01]
func TestVerifyPassword_MalformedHash(t *testing.T) {
	assert.False(t, VerifyPassword("pass", "not-a-valid-hash"))
	assert.False(t, VerifyPassword("pass", ""))
	assert.False(t, VerifyPassword("pass", "$bcrypt$invalid$data"))
}

// TestGenerateSessionToken_Uniqueness ensures generated tokens are unique.
// [traces-to: US-FND-01.1.01]
func TestGenerateSessionToken_Uniqueness(t *testing.T) {
	t1, err := GenerateSessionToken()
	require.NoError(t, err)
	t2, err := GenerateSessionToken()
	require.NoError(t, err)
	assert.NotEqual(t, t1, t2)
	assert.Len(t, t1, SessionTokenLen*2) // hex encoding doubles length
}

// TestHashToken_Deterministic verifies token hashing is deterministic.
// [traces-to: US-FND-01.1.01]
func TestHashToken_Deterministic(t *testing.T) {
	token := "abc123"
	h1 := HashToken(token)
	h2 := HashToken(token)
	assert.Equal(t, h1, h2)
	assert.NotEqual(t, token, h1) // hash should differ from input
}

// TestSessionTTL_RememberMe validates TTL selection.
// [traces-to: US-FND-01.1.03]
func TestSessionTTL_RememberMe(t *testing.T) {
	assert.Equal(t, SessionDefaultTTL, SessionTTL(false))
	assert.Equal(t, SessionRememberMeTTL, SessionTTL(true))
	assert.True(t, SessionRememberMeTTL > SessionDefaultTTL)
}
