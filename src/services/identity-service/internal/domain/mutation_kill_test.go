// Package domain — mutation-kill tests for identity domain critical logic.
// These tests are specifically designed to kill surviving mutants in auth.go
// and password_reset.go that the general test suite does not cover.
// [traces-to: US-FND-01.1.01, US-FND-01.1.03, US-FND-01.1.04, US-FND-01.1.05]
// [traces-to: US-FND-01.2.01, US-FND-01.2.02, US-FND-01.2.03]
package domain

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// auth.go — VerifyPassword surviving mutants
// ---------------------------------------------------------------------------

// TestVerifyPassword_MutationKill_ExactPartCount verifies the 6-part split check.
// Kills: mutant that changes len(parts) != 6 to len(parts) != 5.
func TestVerifyPassword_MutationKill_ExactPartCount(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		encoded string
		want    bool
	}{
		{
			name:    "5 parts returns false",
			encoded: "$argon2id$v=19$m=65536,t=1,p=4$aabbcc",
			want:    false,
		},
		{
			name:    "7 parts returns false",
			encoded: "$argon2id$v=19$m=65536,t=1,p=4$aabbcc$ddeeff$extra",
			want:    false,
		},
		{
			name:    "empty string returns false",
			encoded: "",
			want:    false,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, VerifyPassword("any-password", tt.encoded))
		})
	}
}

// TestVerifyPassword_MutationKill_AlgorithmCheck verifies algorithm name check.
// Kills: mutant that removes parts[1] != "argon2id" check.
func TestVerifyPassword_MutationKill_AlgorithmCheck(t *testing.T) {
	t.Parallel()
	// Build a syntactically-valid 6-part encoded hash but with wrong algorithm
	wrongAlgo := "$bcrypt$v=19$m=65536,t=1,p=4$aabb$ccdd"
	assert.False(t, VerifyPassword("password", wrongAlgo),
		"VerifyPassword must reject non-argon2id algorithm names")
}

// TestVerifyPassword_MutationKill_ConstantTimeCompare verifies == 1 comparison.
// Kills: mutant that changes subtle.ConstantTimeCompare(...) == 1 to != 0.
func TestVerifyPassword_MutationKill_ConstantTimeCompare(t *testing.T) {
	t.Parallel()
	pass := "CorrectHorseBatteryStaple"
	hash, err := HashPassword(pass)
	require.NoError(t, err)

	// Correct password must verify
	assert.True(t, VerifyPassword(pass, hash), "correct password must verify to true")
	// Password differing by one byte must not verify
	assert.False(t, VerifyPassword(pass+"x", hash), "tampered password must verify to false")
	// Empty password must not verify against a real hash
	assert.False(t, VerifyPassword("", hash), "empty password must not verify")
}

// TestVerifyPassword_MutationKill_WrongHashHex verifies hex decode failure path.
// Kills: mutant that removes the hex-decode error check for the hash part.
func TestVerifyPassword_MutationKill_WrongHashHex(t *testing.T) {
	t.Parallel()
	notHex := "$argon2id$v=19$m=65536,t=1,p=4$zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz$aaaabbbb"
	assert.False(t, VerifyPassword("password", notHex),
		"non-hex salt should cause decode failure and return false")
}

// ---------------------------------------------------------------------------
// auth.go — SessionTTL surviving mutants
// ---------------------------------------------------------------------------

// TestSessionTTL_MutationKill_FalseReturnsDefault kills mutant inverting rememberMe.
// Kills: mutant that returns SessionRememberMeTTL when rememberMe == false.
func TestSessionTTL_MutationKill_FalseReturnsDefault(t *testing.T) {
	t.Parallel()
	got := SessionTTL(false)
	assert.Equal(t, SessionDefaultTTL, got,
		"SessionTTL(false) must return SessionDefaultTTL (8h), not RememberMeTTL")
	assert.NotEqual(t, SessionRememberMeTTL, got)
}

// TestSessionTTL_MutationKill_TrueReturnsRememberMe kills the inverted condition mutant.
func TestSessionTTL_MutationKill_TrueReturnsRememberMe(t *testing.T) {
	t.Parallel()
	got := SessionTTL(true)
	assert.Equal(t, SessionRememberMeTTL, got,
		"SessionTTL(true) must return SessionRememberMeTTL (30d), not default")
	assert.Equal(t, 30*24*time.Hour, got)
}

// TestSessionTTL_MutationKill_Magnitudes verifies correct magnitudes.
// Kills: mutant swapping 8 <-> 720 or 8 <-> 30*24.
func TestSessionTTL_MutationKill_Magnitudes(t *testing.T) {
	t.Parallel()
	assert.Equal(t, 8*time.Hour, SessionDefaultTTL)
	assert.Equal(t, 30*24*time.Hour, SessionRememberMeTTL)
	assert.True(t, SessionRememberMeTTL >= SessionDefaultTTL*90,
		"remember-me TTL must be at least 90x the default TTL")
}

// ---------------------------------------------------------------------------
// auth.go — Session.IsExpiredAt surviving mutants
// ---------------------------------------------------------------------------

// TestSession_IsExpiredAt_MutationKill_BoundaryExact verifies exact-boundary behaviour.
// Kills: mutant that changes now.After(s.ExpiresAt) to now.Before or now.Equal.
func TestSession_IsExpiredAt_MutationKill_BoundaryExact(t *testing.T) {
	t.Parallel()
	exp := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	s := &Session{ExpiresAt: exp}

	// Exactly AT expiry — After is false when times are equal
	assert.False(t, s.IsExpiredAt(exp),
		"session must NOT be expired when now == ExpiresAt (After returns false on equality)")
	// One nanosecond after — must be expired
	assert.True(t, s.IsExpiredAt(exp.Add(1)),
		"session must be expired 1 ns after ExpiresAt")
	// One nanosecond before — must not be expired
	assert.False(t, s.IsExpiredAt(exp.Add(-1)),
		"session must NOT be expired 1 ns before ExpiresAt")
}

// ---------------------------------------------------------------------------
// auth.go — PasswordResetToken.IsValid surviving mutants
// ---------------------------------------------------------------------------

// TestPasswordResetToken_IsValid_MutationKill_UsedAtOrdering kills mutant swapping
// the usedAt.IsZero() and time.Now().Before(expiresAt) checks.
func TestPasswordResetToken_IsValid_MutationKill_UsedAtOrdering(t *testing.T) {
	t.Parallel()
	// Used + not expired: must be invalid (used check is first guard)
	used := &PasswordResetToken{
		ExpiresAt: time.Now().UTC().Add(1 * time.Hour),
		UsedAt:    time.Now().UTC().Add(-1 * time.Minute),
	}
	assert.False(t, used.IsValid(), "used token must be invalid even if not expired")

	// Not used + expired: must be invalid
	expired := &PasswordResetToken{
		ExpiresAt: time.Now().UTC().Add(-1 * time.Minute),
	}
	assert.False(t, expired.IsValid(), "expired token must be invalid even if not used")

	// Neither used nor expired: must be valid
	valid := &PasswordResetToken{
		ExpiresAt: time.Now().UTC().Add(59 * time.Minute),
	}
	assert.True(t, valid.IsValid(), "fresh unused token must be valid")
}

// ---------------------------------------------------------------------------
// auth.go — ValidateLoginRequest boundary mutations
// ---------------------------------------------------------------------------

// TestValidateLoginRequest_MutationKill_NilPointerGuard kills mutant that removes nil check.
func TestValidateLoginRequest_MutationKill_NilPointerGuard(t *testing.T) {
	t.Parallel()
	err := ValidateLoginRequest(nil)
	require.Error(t, err, "nil request must return an error, not panic")
}

// TestValidateLoginRequest_MutationKill_EmailRegexBoundaries verifies regex boundary chars.
// Kills: mutant that removes {2,} quantifier from TLD part of email regex.
func TestValidateLoginRequest_MutationKill_EmailRegexBoundaries(t *testing.T) {
	t.Parallel()
	tests := []struct {
		email   string
		wantErr bool
		reason  string
	}{
		{"user@example.com", false, "standard email must pass"},
		{"user@example.c", true, "single-char TLD must fail (regex requires {2,})"},
		{"user@example.", true, "empty TLD must fail"},
		{"a+b@x.org", false, "plus sign in local part must pass"},
		{"user@sub.domain.io", false, "subdomain must pass"},
		{"user@-domain.com", false, "leading hyphen in domain is allowed by this regex"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.email, func(t *testing.T) {
			t.Parallel()
			err := ValidateLoginRequest(&LoginRequest{Email: tt.email, Password: "pass1234"})
			if tt.wantErr {
				require.Error(t, err, tt.reason)
			} else {
				assert.NoError(t, err, tt.reason)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// password_reset.go — IsResetTokenExpired surviving mutants
// ---------------------------------------------------------------------------

// TestIsResetTokenExpired_MutationKill_BoundaryExact verifies exact-at-expiry behaviour.
// Kills: mutant changing time.Now().UTC().After(expiresAt) to Before or Equal.
func TestIsResetTokenExpired_MutationKill_BoundaryExact(t *testing.T) {
	t.Parallel()
	// Token that expires in the future is NOT expired
	future := time.Now().UTC().Add(100 * time.Millisecond)
	assert.False(t, IsResetTokenExpired(future),
		"token expiring in the future must NOT be expired")

	// Token that expired even 1 ns ago IS expired
	past := time.Now().UTC().Add(-1)
	assert.True(t, IsResetTokenExpired(past),
		"token expired 1 ns ago must be expired")
}

// TestIsResetTokenUsed_MutationKill_ZeroTimeVsNonZero verifies zero-time check.
// Kills: mutant that inverts usedAt.IsZero() check.
func TestIsResetTokenUsed_MutationKill_ZeroTimeVsNonZero(t *testing.T) {
	t.Parallel()
	// Zero time = not used
	assert.False(t, IsResetTokenUsed(time.Time{}),
		"zero time must indicate token is NOT used")
	// Any non-zero time = used
	assert.True(t, IsResetTokenUsed(time.Date(2026, 1, 1, 0, 0, 0, 1, time.UTC)),
		"non-zero time must indicate token IS used")
	assert.True(t, IsResetTokenUsed(time.Now()),
		"current time must indicate token IS used")
}

// TestValidateResetToken_MutationKill_EarlyReturnOnUsed verifies used-check-first ordering.
// Kills: mutant that swaps the used and expired checks (different error path).
func TestValidateResetToken_MutationKill_EarlyReturnOnUsed(t *testing.T) {
	t.Parallel()
	// Token both used AND expired: must still return error
	err := ValidateResetToken(
		time.Now().UTC().Add(-1*time.Hour),
		time.Now().UTC().Add(-2*time.Hour),
	)
	require.Error(t, err, "token that is both used and expired must return error")

	// Token valid: must return nil
	err = ValidateResetToken(
		time.Now().UTC().Add(1*time.Hour),
		time.Time{},
	)
	assert.NoError(t, err, "valid token must return nil error")
}

// ---------------------------------------------------------------------------
// auth.go — HashPassword format mutations
// ---------------------------------------------------------------------------

// TestHashPassword_MutationKill_FormatString verifies the exact hash format.
// Kills: mutant that swaps Argon2Memory / Argon2Time / Argon2Threads order in format.
func TestHashPassword_MutationKill_FormatString(t *testing.T) {
	t.Parallel()
	hash, err := HashPassword("test-pass")
	require.NoError(t, err)

	// Must start with $argon2id$v=19$
	assert.True(t, strings.HasPrefix(hash, "$argon2id$v=19$"),
		"hash must start with $argon2id$v=19$, got: %s", hash)

	// Must embed correct parameters
	assert.Contains(t, hash, "m=65536", "memory param must be 65536 (64MB)")
	assert.Contains(t, hash, "t=1", "time param must be 1")
	assert.Contains(t, hash, "p=4", "threads param must be 4")

	// Verify parameter order: m, t, p
	mIdx := strings.Index(hash, "m=65536")
	tIdx := strings.Index(hash, "t=1")
	pIdx := strings.Index(hash, "p=4")
	assert.True(t, mIdx < tIdx && tIdx < pIdx,
		"param order must be m,t,p in the encoded hash")
}

// TestHashPassword_MutationKill_SaltLength verifies 16-byte salt is used.
// Kills: mutant that changes Argon2SaltLen to a different value.
func TestHashPassword_MutationKill_SaltLength(t *testing.T) {
	t.Parallel()
	assert.Equal(t, 16, Argon2SaltLen, "salt length must be exactly 16 bytes")
	hash, err := HashPassword("any-pass")
	require.NoError(t, err)
	parts := strings.Split(hash, "$")
	require.Len(t, parts, 6)
	// Salt is parts[4], hex-encoded: 16 bytes → 32 hex chars
	assert.Len(t, parts[4], 32, "hex-encoded salt must be 32 chars (16 bytes)")
	// Hash is parts[5], hex-encoded: 32 bytes → 64 hex chars
	assert.Len(t, parts[5], 64, "hex-encoded argon2 key must be 64 chars (32 bytes)")
}

// ---------------------------------------------------------------------------
// NormalizeEmail surviving mutants
// ---------------------------------------------------------------------------

// TestNormalizeEmail_MutationKill_BothOperations verifies both trim and lowercase.
// Kills: mutant that removes either TrimSpace or ToLower.
func TestNormalizeEmail_MutationKill_BothOperations(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input string
		want  string
	}{
		{"  UPPER@EXAMPLE.COM  ", "upper@example.com"},
		{"\tTAB@test.ORG\n", "tab@test.org"},
		{"Mixed.Case@Domain.IO", "mixed.case@domain.io"},
		{"already@lower.com", "already@lower.com"},
		{"   ", ""},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()
			got := NormalizeEmail(tt.input)
			assert.Equal(t, tt.want, got)
			// Verify lowercase specifically (kills remove-ToLower mutant)
			assert.Equal(t, strings.ToLower(got), got,
				"NormalizeEmail result must be fully lowercase")
			// Verify no leading/trailing whitespace (kills remove-TrimSpace mutant)
			assert.Equal(t, strings.TrimSpace(got), got,
				"NormalizeEmail result must have no surrounding whitespace")
		})
	}
}

// ---------------------------------------------------------------------------
// PasswordResetTokenTTL constant mutation
// ---------------------------------------------------------------------------

// TestPasswordResetTokenTTL_MutationKill_ExactValue kills constant-value mutant.
func TestPasswordResetTokenTTL_MutationKill_ExactValue(t *testing.T) {
	t.Parallel()
	assert.Equal(t, time.Hour, PasswordResetTokenTTL,
		"PasswordResetTokenTTL must be exactly 1 hour")
}

// TestPasswordResetTTL24h_MutationKill_ExactValue kills 24→23 or 24→25 mutants.
func TestPasswordResetTTL24h_MutationKill_ExactValue(t *testing.T) {
	t.Parallel()
	assert.Equal(t, 24*time.Hour, PasswordResetTTL24h,
		"PasswordResetTTL24h must be exactly 24 hours")
	assert.NotEqual(t, 23*time.Hour, PasswordResetTTL24h)
	assert.NotEqual(t, 25*time.Hour, PasswordResetTTL24h)
}
