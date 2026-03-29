// Gap-filling unit tests for identity service User domain entity.
// Covers: UpdateProfile field variations, Reactivate on deleted user,
// multi-tenant isolation, email normalization edge cases, user MsgPack round-trip.
// [traces-to: US-FND-02.1.01, US-FND-02.1.02, US-FND-02.1.04, US-FND-02.1.05, US-FND-02.1.06]
package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"
)

// TestNewUser_DisplayNameIsFirstPlusLast verifies display name is set correctly.
func TestNewUser_DisplayName_IsFirstPlusLast(t *testing.T) {
	t.Parallel()
	u, err := NewUser("u1", "t1", "test@example.com", "Jane", "Smith", "Str0ng!Pass")
	require.NoError(t, err)
	assert.Equal(t, "Jane Smith", u.DisplayName)
}

// TestNewUser_TrimsWhitespaceFromName verifies whitespace is trimmed.
func TestNewUser_TrimsWhitespace_FromName(t *testing.T) {
	t.Parallel()
	u, err := NewUser("u1", "t1", "test@example.com", "  Jane  ", "  Smith  ", "Str0ng!Pass")
	require.NoError(t, err)
	assert.Equal(t, "Jane", u.FirstName)
	assert.Equal(t, "Smith", u.LastName)
	assert.Equal(t, "Jane Smith", u.DisplayName)
}

// TestNewUser_NormalizesEmail verifies email is lowercased.
func TestNewUser_NormalizesEmail_LowerCase(t *testing.T) {
	t.Parallel()
	u, err := NewUser("u1", "t1", "TEST@EXAMPLE.COM", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	assert.Equal(t, "test@example.com", u.Email)
}

// TestNewUser_WeakPassword_ReturnsError verifies password strength is enforced.
func TestNewUser_WeakPassword_ReturnsValidationError(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		password string
	}{
		{"too short", "Ab1!"},
		{"no uppercase", "str0ng!pass"},
		{"no number", "Strong!Pass"},
		{"no special", "Str0ngPassw"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", tt.password)
			assert.Error(t, err, "expected error for weak password: %q", tt.password)
		})
	}
}

// TestUpdateProfile_MultipleFields updates several fields at once.
func TestUpdateProfile_MultipleFields_AllUpdated(t *testing.T) {
	t.Parallel()
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)

	err = u.UpdateProfile(map[string]interface{}{
		"first_name":    "Updated",
		"last_name":     "Name",
		"phone":         "+9876543210",
		"location_id":   "loc-001",
		"department_id": "dept-001",
	})
	require.NoError(t, err)
	assert.Equal(t, "Updated", u.FirstName)
	assert.Equal(t, "Name", u.LastName)
	assert.Equal(t, "+9876543210", u.Phone)
	assert.Equal(t, "loc-001", u.LocationID)
	assert.Equal(t, "dept-001", u.DepartmentID)
	assert.Equal(t, "Updated Name", u.DisplayName)
}

// TestUpdateProfile_EmailUpdate updates email field.
func TestUpdateProfile_EmailUpdate_Normalized(t *testing.T) {
	t.Parallel()
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	err = u.UpdateProfile(map[string]interface{}{"email": "NEW@EXAMPLE.COM"})
	require.NoError(t, err)
	assert.Equal(t, "new@example.com", u.Email)
}

// TestUpdateProfile_IncreasesVersion on successful update.
func TestUpdateProfile_VersionIncrement(t *testing.T) {
	t.Parallel()
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	initialVersion := u.Version

	for i := 0; i < 3; i++ {
		err = u.UpdateProfile(map[string]interface{}{"phone": "+123456789"})
		require.NoError(t, err)
	}
	assert.Equal(t, initialVersion+3, u.Version)
}

// TestDeactivate_UpdatesVersion on deactivation.
func TestDeactivate_VersionIncrement(t *testing.T) {
	t.Parallel()
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	initialVersion := u.Version
	err = u.Deactivate()
	require.NoError(t, err)
	assert.Equal(t, initialVersion+1, u.Version)
}

// TestReactivate_SetsActiveStatus on reactivation.
func TestReactivate_SetsActiveStatus(t *testing.T) {
	t.Parallel()
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	require.NoError(t, u.Deactivate())
	require.NoError(t, u.Reactivate())
	assert.Equal(t, UserStatusActive, u.Status)
}

// TestMultiTenantIsolation_TwoUsersHaveDifferentTenantIDs verifies tenant IDs are distinct.
func TestMultiTenantIsolation_TwoUsers_HaveDifferentTenantIDs(t *testing.T) {
	t.Parallel()
	u1, err := NewUser("u1", "tenant-A", "a@example.com", "Alice", "A", "Str0ng!Pass")
	require.NoError(t, err)
	u2, err := NewUser("u2", "tenant-B", "b@example.com", "Bob", "B", "Str0ng!Pass")
	require.NoError(t, err)

	if u1.TenantID == u2.TenantID {
		t.Errorf("tenant isolation failed: both users have TenantID=%q", u1.TenantID)
	}
	assert.Equal(t, "tenant-A", u1.TenantID)
	assert.Equal(t, "tenant-B", u2.TenantID)
}

// TestUser_MsgPackRoundTrip verifies User serializes correctly.
func TestUser_MsgPackRoundTrip(t *testing.T) {
	t.Parallel()
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)

	data, err := msgpack.Marshal(u)
	require.NoError(t, err)

	var decoded User
	require.NoError(t, msgpack.Unmarshal(data, &decoded))
	assert.Equal(t, u.ID, decoded.ID)
	assert.Equal(t, u.TenantID, decoded.TenantID)
	assert.Equal(t, u.Email, decoded.Email)
	assert.Equal(t, u.FirstName, decoded.FirstName)
	assert.Equal(t, u.Status, decoded.Status)
}

// TestVerifyPassword_CorrectPassword_ReturnsTrue verifies password verification.
func TestVerifyPassword_CorrectPassword_ReturnsTrue(t *testing.T) {
	t.Parallel()
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	assert.True(t, VerifyPassword("Str0ng!Pass", u.PasswordHash))
}

// TestVerifyPassword_WrongPassword_ReturnsFalse.
func TestVerifyPassword_WrongPassword_ReturnsFalse(t *testing.T) {
	t.Parallel()
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	assert.False(t, VerifyPassword("WrongPass123!", u.PasswordHash))
}

// TestVerifyPassword_EmptyHash_ReturnsFalse.
func TestVerifyPassword_EmptyHash_ReturnsFalse(t *testing.T) {
	t.Parallel()
	assert.False(t, VerifyPassword("Str0ng!Pass", ""))
}

// TestNormalizeEmail_EdgeCases covers whitespace and case normalization.
func TestNormalizeEmail_EdgeCases(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input string
		want  string
	}{
		{"User@Example.COM", "user@example.com"},
		{"  test@test.com  ", "test@test.com"},
		{"UPPER@DOMAIN.ORG", "upper@domain.org"},
		{"", ""},
		{"already@lower.com", "already@lower.com"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()
			got := NormalizeEmail(tt.input)
			if got != tt.want {
				t.Errorf("NormalizeEmail(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// TestValidatePasswordStrength_MinimumValidPassword passes with 8+ chars meeting all criteria.
func TestValidatePasswordStrength_BoundaryLength(t *testing.T) {
	t.Parallel()
	// Exactly 8 chars with all requirements
	err := ValidatePasswordStrength("Str0ng!P")
	assert.NoError(t, err)
}
