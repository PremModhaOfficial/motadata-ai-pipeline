//go:build testing

// Package testutil provides typed factory functions for identity-service domain entities.
// These factories can access internal domain types directly.
// Use functional options pattern — every factory returns a NEW object, never shared state.
// [traces-to: US-FND-02.1.01, US-FND-02.1.02, US-FND-02.1.03, US-FND-02.1.04]
package testutil

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/motadata/platform/services/identity-service/internal/domain"
)

const (
	// TestTenantA is the primary test tenant.
	TestTenantA = "t_aabbccdd"
	// TestTenantB is the secondary test tenant for isolation tests.
	TestTenantB = "t_11223344"
)

// newRng creates a seeded math/rand source for deterministic data.
func newRng(seed int64) *rand.Rand {
	//nolint:gosec // math/rand intentional for test data
	return rand.New(rand.NewSource(seed))
}

func uuid(rng *rand.Rand) string {
	var b [16]byte
	rng.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%12x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// ─────────────────────────────────────────────────────────────────────────────
// User factories
// ─────────────────────────────────────────────────────────────────────────────

// UserOption is a functional option for User factory.
type UserOption func(*domain.User)

// WithTenantID overrides the tenant ID.
func WithTenantID(id string) UserOption {
	return func(u *domain.User) { u.TenantID = id }
}

// WithEmail overrides the email.
func WithEmail(email string) UserOption {
	return func(u *domain.User) { u.Email = email }
}

// WithID overrides the ID.
func WithID(id string) UserOption {
	return func(u *domain.User) { u.ID = id }
}

// WithStatus overrides the status.
func WithStatus(status string) UserOption {
	return func(u *domain.User) { u.Status = status }
}

// WithDeactivated marks the user as deactivated.
func WithDeactivated() UserOption {
	return func(u *domain.User) { u.Status = domain.UserStatusDeactivated }
}

// WithMustResetPwd sets the must-reset password flag.
func WithMustResetPwd(v bool) UserOption {
	return func(u *domain.User) { u.MustResetPwd = v }
}

// NewUser builds a valid User with sensible defaults. Returns a new object every call.
func NewUser(opts ...UserOption) *domain.User {
	rng := newRng(42)
	now := time.Now().UTC()
	u := &domain.User{
		ID:           uuid(rng),
		TenantID:     TestTenantA,
		Email:        fmt.Sprintf("user%d@test.example.com", rng.Intn(100000)),
		FirstName:    "Test",
		LastName:     "User",
		DisplayName:  "Test User",
		Status:       domain.UserStatusActive,
		PasswordHash: "$argon2id$v=19$m=65536,t=1,p=4$dGVzdHNhbHQ$hashedpassword",
		Timezone:     "UTC",
		Locale:       "en",
		Version:      1,
		CreatedAt:    now,
		UpdatedAt:    now,
		CreatedBy:    "system",
	}
	for _, o := range opts {
		o(u)
	}
	return u
}

// ─────────────────────────────────────────────────────────────────────────────
// Role factories
// ─────────────────────────────────────────────────────────────────────────────

// RoleOption is a functional option for Role factory.
type RoleOption func(*domain.Role)

// WithRoleTenantID overrides the tenant ID.
func WithRoleTenantID(id string) RoleOption {
	return func(r *domain.Role) { r.TenantID = id }
}

// WithRoleName overrides the name.
func WithRoleName(name string) RoleOption {
	return func(r *domain.Role) { r.Name = name }
}

// WithRoleID overrides the ID.
func WithRoleID(id string) RoleOption {
	return func(r *domain.Role) { r.ID = id }
}

// WithRoleSeed marks the role as a seed role.
func WithRoleSeed(v bool) RoleOption {
	return func(r *domain.Role) { r.IsSeed = v }
}

// NewRole builds a valid Role with sensible defaults.
func NewRole(opts ...RoleOption) *domain.Role {
	rng := newRng(43)
	now := time.Now().UTC()
	r := &domain.Role{
		ID:          uuid(rng),
		TenantID:    TestTenantA,
		Name:        "test-role",
		Description: "Test role for automated tests",
		Status:      "active",
		IsSeed:      false,
		Version:     1,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	for _, o := range opts {
		o(r)
	}
	return r
}

// ─────────────────────────────────────────────────────────────────────────────
// Group factories
// ─────────────────────────────────────────────────────────────────────────────

// GroupOption is a functional option for Group factory.
type GroupOption func(*domain.Group)

// WithGroupTenantID overrides the tenant ID.
func WithGroupTenantID(id string) GroupOption {
	return func(g *domain.Group) { g.TenantID = id }
}

// WithGroupName overrides the name.
func WithGroupName(name string) GroupOption {
	return func(g *domain.Group) { g.Name = name }
}

// WithGroupID overrides the ID.
func WithGroupID(id string) GroupOption {
	return func(g *domain.Group) { g.ID = id }
}

// NewGroup builds a valid Group with sensible defaults.
func NewGroup(opts ...GroupOption) *domain.Group {
	rng := newRng(44)
	now := time.Now().UTC()
	g := &domain.Group{
		ID:          uuid(rng),
		TenantID:    TestTenantA,
		Name:        "test-group",
		Description: "Test group for automated tests",
		Version:     1,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	for _, o := range opts {
		o(g)
	}
	return g
}

// ─────────────────────────────────────────────────────────────────────────────
// Permission factories
// ─────────────────────────────────────────────────────────────────────────────

// NewPermission builds a valid Permission.
func NewPermission(module, resource, action string) *domain.Permission {
	rng := newRng(45)
	return &domain.Permission{
		ID:       uuid(rng),
		TenantID: TestTenantA,
		Module:   module,
		Resource: resource,
		Action:   action,
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// UserRoleAssignment factory
// ─────────────────────────────────────────────────────────────────────────────

// NewUserRoleAssignment creates a UserRoleAssignment linking a user to a role.
func NewUserRoleAssignment(tenantID, userID, roleID string) *domain.UserRoleAssignment {
	rng := newRng(46)
	return &domain.UserRoleAssignment{
		ID:        uuid(rng),
		TenantID:  tenantID,
		UserID:    userID,
		RoleID:    roleID,
		CreatedAt: time.Now().UTC(),
		CreatedBy: "system",
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Session factory
// ─────────────────────────────────────────────────────────────────────────────

// SessionOption is a functional option for Session factory.
type SessionOption func(*domain.Session)

// WithExpiredSession marks the session as expired.
func WithExpiredSession() SessionOption {
	return func(s *domain.Session) {
		s.ExpiresAt = time.Now().UTC().Add(-time.Hour)
	}
}

// NewSession builds a valid Session with sensible defaults.
func NewSession(tenantID, userID string, opts ...SessionOption) *domain.Session {
	rng := newRng(47)
	s := &domain.Session{
		ID:        uuid(rng),
		TenantID:  tenantID,
		UserID:    userID,
		Token:     fmt.Sprintf("test-token-%s", uuid(rng)),
		ExpiresAt: time.Now().UTC().Add(24 * time.Hour),
		CreatedAt: time.Now().UTC(),
	}
	for _, o := range opts {
		o(s)
	}
	return s
}

// ─────────────────────────────────────────────────────────────────────────────
// AccountSettings factory
// ─────────────────────────────────────────────────────────────────────────────

// NewAccountSettings builds a valid AccountSettings for a tenant.
func NewAccountSettings(tenantID string) *domain.AccountSettings {
	rng := newRng(48)
	return &domain.AccountSettings{
		ID:          uuid(rng),
		TenantID:    tenantID,
		AccountName: "Test Corp",
		Timezone:    "UTC",
		DateFormat:  "MM/DD/YYYY",
		Language:    "en",
		Version:     1,
		UpdatedAt:   time.Now().UTC(),
	}
}
