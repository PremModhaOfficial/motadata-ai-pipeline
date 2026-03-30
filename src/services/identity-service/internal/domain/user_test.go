// Package domain tests for User entity validation, creation, and lifecycle.
// [traces-to: US-FND-02.1.01, US-FND-02.1.02, US-FND-02.1.04, US-FND-02.1.05, US-FND-02.1.06]
package domain

import (
	"strings"
	"testing"

	"github.com/motadata/platform/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// [traces-to: US-FND-02.1.01/TS-03]
func TestUser_NewUser_SetsDefaultActiveStatus(t *testing.T) {
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	assert.Equal(t, UserStatusActive, u.Status)
	assert.Equal(t, 1, u.Version)
	assert.Equal(t, "John Doe", u.DisplayName)
	assert.False(t, u.IsDeleted)
}

// [traces-to: US-FND-02.1.01/TS-04]
func TestUser_Validate_RequiredFields(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		tenantID  string
		email     string
		firstName string
		lastName  string
		password  string
		wantField string
	}{
		{"missing email", "u1", "t1", "", "John", "Doe", "Str0ng!Pass", "email"},
		{"missing first_name", "u1", "t1", "a@b.com", "", "Doe", "Str0ng!Pass", "first_name"},
		{"missing last_name", "u1", "t1", "a@b.com", "John", "", "Str0ng!Pass", "last_name"},
		{"missing id", "", "t1", "a@b.com", "John", "Doe", "Str0ng!Pass", "id"},
		{"missing tenant_id", "u1", "", "a@b.com", "John", "Doe", "Str0ng!Pass", "tenant_id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewUser(tt.id, tt.tenantID, tt.email, tt.firstName, tt.lastName, tt.password)
			require.Error(t, err)
			var appErr *errors.AppError
			require.ErrorAs(t, err, &appErr)
			assert.Equal(t, "VALIDATION_ERROR", appErr.Code)
			found := false
			for _, fe := range appErr.Details {
				if fe.Field == tt.wantField {
					found = true
				}
			}
			assert.True(t, found, "expected field error for %s", tt.wantField)
		})
	}
}

// [traces-to: US-FND-02.1.01/TS-05]
func TestCreateUser_PasswordHashed_Argon2id(t *testing.T) {
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	assert.NotEmpty(t, u.PasswordHash)
	assert.NotEqual(t, "Str0ng!Pass", u.PasswordHash)
	// Verify the hash contains argon2id format
	assert.True(t, strings.HasPrefix(u.PasswordHash, "$argon2id$"), "hash should be argon2id format")
	// Verify password verification works
	assert.True(t, VerifyPassword("Str0ng!Pass", u.PasswordHash))
	assert.False(t, VerifyPassword("wrongpassword", u.PasswordHash))
}

// [traces-to: US-FND-02.1.01/TS-05]
func TestValidatePassword_Strength(t *testing.T) {
	tests := []struct {
		name    string
		pw      string
		wantErr bool
	}{
		{"too short", "Ab1!", true},
		{"no upper", "str0ng!pass", true},
		{"no lower", "STR0NG!PASS", true},
		{"no digit", "Strong!Pass", true},
		{"no special", "Str0ngPassw", true},
		{"valid", "Str0ng!Pass", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePasswordStrength(tt.pw)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// [traces-to: US-FND-02.1.02/TS-03]
func TestEmail_Normalize_CaseInsensitiveComparison(t *testing.T) {
	assert.Equal(t, "user@example.com", NormalizeEmail("User@Example.COM"))
	assert.Equal(t, "test@test.com", NormalizeEmail("  TEST@TEST.COM  "))
}

// [traces-to: US-FND-02.1.02]
func TestValidateEmail_Format(t *testing.T) {
	assert.True(t, ValidateEmailFormat("user@example.com"))
	assert.True(t, ValidateEmailFormat("user.name+tag@domain.co.uk"))
	assert.False(t, ValidateEmailFormat("notanemail"))
	assert.False(t, ValidateEmailFormat("@domain.com"))
	assert.False(t, ValidateEmailFormat("user@"))
	assert.False(t, ValidateEmailFormat(""))
}

// [traces-to: US-FND-02.1.04/TS-03]
func TestUpdateProfile_InvalidEmail_ReturnsValidationError(t *testing.T) {
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	err = u.UpdateProfile(map[string]interface{}{"email": "notanemail"})
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidEmail)
}

// [traces-to: US-FND-02.1.04]
func TestUpdateProfile_ValidChanges(t *testing.T) {
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	oldVersion := u.Version
	err = u.UpdateProfile(map[string]interface{}{
		"first_name":    "Jane",
		"phone":         "+1234567890",
		"department_id": "dept-1",
	})
	require.NoError(t, err)
	assert.Equal(t, "Jane", u.FirstName)
	assert.Equal(t, "+1234567890", u.Phone)
	assert.Equal(t, "dept-1", u.DepartmentID)
	assert.Equal(t, oldVersion+1, u.Version)
	assert.Equal(t, "Jane Doe", u.DisplayName)
}

// [traces-to: US-FND-02.1.05]
func TestUser_Deactivate(t *testing.T) {
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	assert.True(t, u.IsActive())

	err = u.Deactivate()
	require.NoError(t, err)
	assert.Equal(t, UserStatusDeactivated, u.Status)
	assert.False(t, u.IsActive())
}

// [traces-to: US-FND-02.1.05/TS-02]
func TestUser_Deactivate_AlreadyDeactivated_Idempotent(t *testing.T) {
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	_ = u.Deactivate()
	err = u.Deactivate()
	assert.NoError(t, err, "deactivating already deactivated user should be idempotent")
}

// [traces-to: US-FND-02.1.06/TS-03]
func TestUser_IsActive_GuardCheck(t *testing.T) {
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	assert.True(t, u.IsActive())
	_ = u.Deactivate()
	assert.False(t, u.IsActive())
}

// [traces-to: US-FND-02.1.06]
func TestUser_UpdateProfile_DeactivatedUser_ReturnsForbidden(t *testing.T) {
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	_ = u.Deactivate()
	err = u.UpdateProfile(map[string]interface{}{"first_name": "Jane"})
	assert.ErrorIs(t, err, ErrUserDeactivated)
}

// [traces-to: US-FND-02.1.06]
func TestUser_Reactivate(t *testing.T) {
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	_ = u.Deactivate()
	err = u.Reactivate()
	require.NoError(t, err)
	assert.True(t, u.IsActive())
}

// [traces-to: US-FND-02.1.06]
func TestUser_Reactivate_AlreadyActive_ReturnsError(t *testing.T) {
	u, err := NewUser("u1", "t1", "test@example.com", "John", "Doe", "Str0ng!Pass")
	require.NoError(t, err)
	err = u.Reactivate()
	assert.ErrorIs(t, err, ErrUserAlreadyActive)
}
