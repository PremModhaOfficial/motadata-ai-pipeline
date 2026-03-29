// Package domain tests password reset domain logic.
// [traces-to: US-FND-01.2.01, US-FND-01.2.02, US-FND-01.2.03]
package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGenerateResetToken verifies cryptographic token generation.
// [traces-to: US-FND-01.2.01/TS-01]
func TestGenerateResetToken(t *testing.T) {
	token1, err := GenerateResetToken()
	require.NoError(t, err)
	assert.Len(t, token1, PasswordResetTokenLen*2) // hex encoding doubles length

	token2, err := GenerateResetToken()
	require.NoError(t, err)
	assert.NotEqual(t, token1, token2, "tokens must be unique")
}

// TestIsResetTokenExpired verifies 24h TTL enforcement.
// [traces-to: US-FND-01.2.03/TS-01]
func TestIsResetTokenExpired(t *testing.T) {
	// Token that expires in the future
	futureExpiry := time.Now().UTC().Add(1 * time.Hour)
	assert.False(t, IsResetTokenExpired(futureExpiry))

	// Token that expired in the past
	pastExpiry := time.Now().UTC().Add(-1 * time.Hour)
	assert.True(t, IsResetTokenExpired(pastExpiry))

	// Token that just expired
	justExpired := time.Now().UTC().Add(-1 * time.Second)
	assert.True(t, IsResetTokenExpired(justExpired))
}

// TestIsResetTokenUsed verifies one-time use enforcement.
// [traces-to: US-FND-01.2.02/TS-01]
func TestIsResetTokenUsed(t *testing.T) {
	// Unused token
	assert.False(t, IsResetTokenUsed(time.Time{}))

	// Used token
	usedAt := time.Now().UTC()
	assert.True(t, IsResetTokenUsed(usedAt))
}

// TestValidateResetToken verifies complete token validation.
// [traces-to: US-FND-01.2.02/TS-02, US-FND-01.2.03/TS-02]
func TestValidateResetToken(t *testing.T) {
	tests := []struct {
		name      string
		expiresAt time.Time
		usedAt    time.Time
		wantErr   bool
	}{
		{
			name:      "valid token - not expired, not used",
			expiresAt: time.Now().UTC().Add(23 * time.Hour),
			usedAt:    time.Time{},
			wantErr:   false,
		},
		{
			name:      "expired token",
			expiresAt: time.Now().UTC().Add(-1 * time.Hour),
			usedAt:    time.Time{},
			wantErr:   true,
		},
		{
			name:      "used token",
			expiresAt: time.Now().UTC().Add(23 * time.Hour),
			usedAt:    time.Now().UTC(),
			wantErr:   true,
		},
		{
			name:      "expired and used token",
			expiresAt: time.Now().UTC().Add(-1 * time.Hour),
			usedAt:    time.Now().UTC(),
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateResetToken(tt.expiresAt, tt.usedAt)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestPasswordResetTTL24h verifies the 24h TTL constant.
// [traces-to: US-FND-01.2.03/TS-03]
func TestPasswordResetTTL24h(t *testing.T) {
	assert.Equal(t, 24*time.Hour, PasswordResetTTL24h)
}

// TestResetTokenToMap verifies map conversion for DAL.
// [traces-to: US-FND-01.2.01/TS-02]
func TestResetTokenToMap(t *testing.T) {
	expiresAt := time.Now().UTC().Add(PasswordResetTTL24h)
	m := ResetTokenToMap("tok-1", "t-001", "user-1", "hashedtoken", expiresAt)

	assert.Equal(t, "tok-1", m["id"])
	assert.Equal(t, "t-001", m["tenant_id"])
	assert.Equal(t, "user-1", m["user_id"])
	assert.Equal(t, "hashedtoken", m["token"])
	assert.NotEmpty(t, m["expires_at"])
	assert.NotEmpty(t, m["created_at"])
}
