// Package domain provides domain entity types for the identity service.
// [traces-to: US-FND-02.1.01, US-FND-02.1.02, US-FND-02.1.03, US-FND-02.1.04, US-FND-02.1.05, US-FND-02.1.06]
package domain

import (
	"strings"
	"time"
	"unicode"

	"github.com/motadata/platform/pkg/errors"
)

// User status constants.
const (
	UserStatusActive      = "active"
	UserStatusDeactivated = "deactivated"
)

// User represents a platform user account.
type User struct {
	ID            string    `msgpack:"id"`
	TenantID      string    `msgpack:"tenant_id"`
	Email         string    `msgpack:"email"`
	FirstName     string    `msgpack:"first_name"`
	LastName      string    `msgpack:"last_name"`
	DisplayName   string    `msgpack:"display_name"`
	Phone         string    `msgpack:"phone"`
	Status        string    `msgpack:"status"`
	PasswordHash  string    `msgpack:"password_hash"`
	MustResetPwd  bool      `msgpack:"must_reset_pwd"`
	LocationID    string    `msgpack:"location_id"`
	DepartmentID  string    `msgpack:"department_id"`
	Timezone      string    `msgpack:"timezone"`
	Locale        string    `msgpack:"locale"`
	LastLoginAt   time.Time `msgpack:"last_login_at"`
	Version       int       `msgpack:"version"`
	IsDeleted     bool      `msgpack:"is_deleted"`
	DeletedAt     time.Time `msgpack:"deleted_at"`
	CreatedAt     time.Time `msgpack:"created_at"`
	UpdatedAt     time.Time `msgpack:"updated_at"`
	CreatedBy     string    `msgpack:"created_by"`
	UpdatedBy     string    `msgpack:"updated_by"`
	CognitoSub    string    `msgpack:"cognito_sub"`
	VIPFlag       bool      `msgpack:"vip_flag"`
	ProfilePicURL string    `msgpack:"profile_pic_url"`
}

// NewUser creates a new User with required fields and validates them.
// Uses HashPassword and NormalizeEmail from auth.go (Group A).
// [traces-to: US-FND-02.1.01]
func NewUser(id, tenantID, email, firstName, lastName, password string) (*User, error) {
	normalizedEmail := NormalizeEmail(email)
	now := time.Now().UTC()
	u := &User{
		ID:        id,
		TenantID:  tenantID,
		Email:     normalizedEmail,
		FirstName: strings.TrimSpace(firstName),
		LastName:  strings.TrimSpace(lastName),
		Status:    UserStatusActive,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
	u.DisplayName = u.FirstName + " " + u.LastName

	if err := u.Validate(); err != nil {
		return nil, err
	}
	if err := ValidatePasswordStrength(password); err != nil {
		return nil, err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return nil, errors.Wrap(err, "INTERNAL_ERROR", "failed to hash password")
	}
	u.PasswordHash = hash
	return u, nil
}

// Validate checks all required fields on the User struct.
// [traces-to: US-FND-02.1.01]
func (u *User) Validate() error {
	var fieldErrors []errors.FieldError
	if u.ID == "" {
		fieldErrors = append(fieldErrors, errors.FieldError{Field: "id", Message: "id is required"})
	}
	if u.TenantID == "" {
		fieldErrors = append(fieldErrors, errors.FieldError{Field: "tenant_id", Message: "tenant_id is required"})
	}
	if u.Email == "" {
		fieldErrors = append(fieldErrors, errors.FieldError{Field: "email", Message: "email is required"})
	} else if !ValidateEmailFormat(u.Email) {
		fieldErrors = append(fieldErrors, errors.FieldError{Field: "email", Message: "email format is invalid"})
	}
	if u.FirstName == "" {
		fieldErrors = append(fieldErrors, errors.FieldError{Field: "first_name", Message: "first_name is required"})
	}
	if u.LastName == "" {
		fieldErrors = append(fieldErrors, errors.FieldError{Field: "last_name", Message: "last_name is required"})
	}
	if len(fieldErrors) > 0 {
		return errors.NewValidationError(fieldErrors...)
	}
	return nil
}

// ValidateEmailFormat checks if the email matches a valid format.
// Uses the emailRegex defined in auth.go.
// [traces-to: US-FND-02.1.02]
func ValidateEmailFormat(email string) bool {
	return emailRegex.MatchString(email)
}

// Deactivate sets the user status to deactivated (soft delete).
// [traces-to: US-FND-02.1.05]
func (u *User) Deactivate() error {
	if u.Status == UserStatusDeactivated {
		// Idempotent — already deactivated, no error.
		return nil
	}
	u.Status = UserStatusDeactivated
	u.UpdatedAt = time.Now().UTC()
	u.Version++
	return nil
}

// Reactivate sets the user status back to active.
// [traces-to: US-FND-02.1.06]
func (u *User) Reactivate() error {
	if u.Status == UserStatusActive {
		return ErrUserAlreadyActive
	}
	u.Status = UserStatusActive
	u.UpdatedAt = time.Now().UTC()
	u.Version++
	return nil
}

// UpdateProfile applies partial profile changes (name, phone, location, department).
// [traces-to: US-FND-02.1.04]
func (u *User) UpdateProfile(changes map[string]interface{}) error {
	if !u.IsActive() {
		return ErrUserDeactivated
	}
	if v, ok := changes["first_name"].(string); ok && v != "" {
		u.FirstName = strings.TrimSpace(v)
	}
	if v, ok := changes["last_name"].(string); ok && v != "" {
		u.LastName = strings.TrimSpace(v)
	}
	if v, ok := changes["phone"].(string); ok {
		u.Phone = v
	}
	if v, ok := changes["location_id"].(string); ok {
		u.LocationID = v
	}
	if v, ok := changes["department_id"].(string); ok {
		u.DepartmentID = v
	}
	if v, ok := changes["email"].(string); ok && v != "" {
		normalized := NormalizeEmail(v)
		if !ValidateEmailFormat(normalized) {
			return ErrInvalidEmail
		}
		u.Email = normalized
	}
	u.DisplayName = u.FirstName + " " + u.LastName
	u.UpdatedAt = time.Now().UTC()
	u.Version++
	return nil
}

// ValidatePasswordStrength checks password strength: min 8 chars, 1 upper, 1 lower, 1 digit, 1 special.
// [traces-to: US-FND-02.1.01]
func ValidatePasswordStrength(password string) error {
	if len(password) < 8 {
		return ErrPasswordTooWeak
	}
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, c := range password {
		switch {
		case unicode.IsUpper(c):
			hasUpper = true
		case unicode.IsLower(c):
			hasLower = true
		case unicode.IsDigit(c):
			hasDigit = true
		case unicode.IsPunct(c) || unicode.IsSymbol(c):
			hasSpecial = true
		}
	}
	if !hasUpper || !hasLower || !hasDigit || !hasSpecial {
		return ErrPasswordTooWeak
	}
	return nil
}

// ToMap converts the user to a map for DAL insert/update operations.
// [traces-to: US-FND-02.1.01]
func (u *User) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"id":             u.ID,
		"tenant_id":      u.TenantID,
		"email":          u.Email,
		"first_name":     u.FirstName,
		"last_name":      u.LastName,
		"display_name":   u.DisplayName,
		"phone":          u.Phone,
		"status":         u.Status,
		"password_hash":  u.PasswordHash,
		"must_reset_pwd": u.MustResetPwd,
		"location_id":    u.LocationID,
		"department_id":  u.DepartmentID,
		"timezone":       u.Timezone,
		"locale":         u.Locale,
		"version":        u.Version,
		"is_deleted":     u.IsDeleted,
		"created_at":     u.CreatedAt.Format(time.RFC3339),
		"updated_at":     u.UpdatedAt.Format(time.RFC3339),
		"created_by":     u.CreatedBy,
		"updated_by":     u.UpdatedBy,
	}
}

// Session represents an active user session.
type Session struct {
	ID           string    `msgpack:"id"`
	TenantID     string    `msgpack:"tenant_id"`
	UserID       string    `msgpack:"user_id"`
	Token        string    `msgpack:"token"`
	RefreshToken string    `msgpack:"refresh_token"`
	IPAddress    string    `msgpack:"ip_address"`
	UserAgent    string    `msgpack:"user_agent"`
	ExpiresAt    time.Time `msgpack:"expires_at"`
	CreatedAt    time.Time `msgpack:"created_at"`
	IsRevoked    bool      `msgpack:"is_revoked"`
}

// NewSession creates a new Session.
func NewSession(id, tenantID, userID, token string, expiresAt time.Time) *Session {
	return &Session{
		ID:        id,
		TenantID:  tenantID,
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().UTC(),
	}
}

// PasswordResetToken stores a pending password reset request.
type PasswordResetToken struct {
	ID        string    `msgpack:"id"`
	TenantID  string    `msgpack:"tenant_id"`
	UserID    string    `msgpack:"user_id"`
	Token     string    `msgpack:"token"`
	ExpiresAt time.Time `msgpack:"expires_at"`
	UsedAt    time.Time `msgpack:"used_at"`
	CreatedAt time.Time `msgpack:"created_at"`
}

// NewPasswordResetToken creates a new PasswordResetToken.
func NewPasswordResetToken(id, tenantID, userID, token string, expiresAt time.Time) *PasswordResetToken {
	return &PasswordResetToken{
		ID:        id,
		TenantID:  tenantID,
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().UTC(),
	}
}

// Role represents a named set of permissions.
type Role struct {
	ID          string    `msgpack:"id"`
	TenantID    string    `msgpack:"tenant_id"`
	Name        string    `msgpack:"name"`
	Description string    `msgpack:"description"`
	IsSeed      bool      `msgpack:"is_seed"`
	Status      string    `msgpack:"status"`
	Version     int       `msgpack:"version"`
	IsDeleted   bool      `msgpack:"is_deleted"`
	CreatedAt   time.Time `msgpack:"created_at"`
	UpdatedAt   time.Time `msgpack:"updated_at"`
	CreatedBy   string    `msgpack:"created_by"`
	UpdatedBy   string    `msgpack:"updated_by"`
}

// NewRole creates a new Role with required fields.
func NewRole(id, tenantID, name string) *Role {
	now := time.Now().UTC()
	return &Role{
		ID:        id,
		TenantID:  tenantID,
		Name:      name,
		Status:    "active",
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// Permission represents a system-level capability.
type Permission struct {
	ID          string `msgpack:"id"`
	TenantID    string `msgpack:"tenant_id"`
	Module      string `msgpack:"module"`
	Resource    string `msgpack:"resource"`
	Action      string `msgpack:"action"`
	Description string `msgpack:"description"`
}

// NewPermission creates a new Permission.
func NewPermission(id, tenantID, module, resource, action string) *Permission {
	return &Permission{
		ID:       id,
		TenantID: tenantID,
		Module:   module,
		Resource: resource,
		Action:   action,
	}
}

// UserRoleAssignment links a user to a role.
type UserRoleAssignment struct {
	ID        string    `msgpack:"id"`
	TenantID  string    `msgpack:"tenant_id"`
	UserID    string    `msgpack:"user_id"`
	RoleID    string    `msgpack:"role_id"`
	CreatedAt time.Time `msgpack:"created_at"`
	CreatedBy string    `msgpack:"created_by"`
}

// Group represents a technician group.
type Group struct {
	ID          string    `msgpack:"id"`
	TenantID    string    `msgpack:"tenant_id"`
	Name        string    `msgpack:"name"`
	Description string    `msgpack:"description"`
	Version     int       `msgpack:"version"`
	IsDeleted   bool      `msgpack:"is_deleted"`
	CreatedAt   time.Time `msgpack:"created_at"`
	UpdatedAt   time.Time `msgpack:"updated_at"`
	CreatedBy   string    `msgpack:"created_by"`
	UpdatedBy   string    `msgpack:"updated_by"`
}

// NewGroup creates a new Group.
func NewGroup(id, tenantID, name string) *Group {
	now := time.Now().UTC()
	return &Group{
		ID:        id,
		TenantID:  tenantID,
		Name:      name,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// GroupRole links a group to a role.
type GroupRole struct {
	ID        string    `msgpack:"id"`
	TenantID  string    `msgpack:"tenant_id"`
	GroupID   string    `msgpack:"group_id"`
	RoleID    string    `msgpack:"role_id"`
	CreatedAt time.Time `msgpack:"created_at"`
}

// GroupMembership links a user to a group.
type GroupMembership struct {
	ID        string    `msgpack:"id"`
	TenantID  string    `msgpack:"tenant_id"`
	GroupID   string    `msgpack:"group_id"`
	UserID    string    `msgpack:"user_id"`
	CreatedAt time.Time `msgpack:"created_at"`
}

// Location represents a physical or logical location in the org hierarchy.
type Location struct {
	ID        string    `msgpack:"id"`
	TenantID  string    `msgpack:"tenant_id"`
	Name      string    `msgpack:"name"`
	ParentID  string    `msgpack:"parent_id"`
	Address   string    `msgpack:"address"`
	Version   int       `msgpack:"version"`
	IsDeleted bool      `msgpack:"is_deleted"`
	CreatedAt time.Time `msgpack:"created_at"`
	UpdatedAt time.Time `msgpack:"updated_at"`
}

// NewLocation creates a new Location.
func NewLocation(id, tenantID, name string) *Location {
	now := time.Now().UTC()
	return &Location{
		ID:        id,
		TenantID:  tenantID,
		Name:      name,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// Department represents an organizational department.
type Department struct {
	ID        string    `msgpack:"id"`
	TenantID  string    `msgpack:"tenant_id"`
	Name      string    `msgpack:"name"`
	ParentID  string    `msgpack:"parent_id"`
	Version   int       `msgpack:"version"`
	IsDeleted bool      `msgpack:"is_deleted"`
	CreatedAt time.Time `msgpack:"created_at"`
	UpdatedAt time.Time `msgpack:"updated_at"`
}

// NewDepartment creates a new Department.
func NewDepartment(id, tenantID, name string) *Department {
	now := time.Now().UTC()
	return &Department{
		ID:        id,
		TenantID:  tenantID,
		Name:      name,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// AccountSettings holds tenant-level branding and locale preferences.
type AccountSettings struct {
	ID           string    `msgpack:"id"`
	TenantID     string    `msgpack:"tenant_id"`
	AccountName  string    `msgpack:"account_name"`
	Timezone     string    `msgpack:"timezone"`
	DateFormat   string    `msgpack:"date_format"`
	Language     string    `msgpack:"language"`
	PrimaryColor string   `msgpack:"primary_color"`
	LogoURL      string    `msgpack:"logo_url"`
	Version      int       `msgpack:"version"`
	UpdatedAt    time.Time `msgpack:"updated_at"`
	UpdatedBy    string    `msgpack:"updated_by"`
}

// NewAccountSettings creates default AccountSettings for a tenant.
func NewAccountSettings(id, tenantID string) *AccountSettings {
	return &AccountSettings{
		ID:         id,
		TenantID:   tenantID,
		Timezone:   "UTC",
		DateFormat: "MM/DD/YYYY",
		Language:   "en",
		Version:    1,
		UpdatedAt:  time.Now().UTC(),
	}
}
