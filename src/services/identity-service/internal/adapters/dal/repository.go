// Package dal provides DAL client adapter implementations for the identity service.
// All repositories use pkg/dal.Client to send QueryStruct requests to DAL via NATS.
// [traces-to: US-FND-01.1.01, US-FND-01.1.04, US-FND-01.1.05, US-FND-01.1.06, US-FND-01.1.07]
package dal

import (
	"context"
	"fmt"
	"time"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/cache"
	"github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/pkg/errors"
)

// UserDALRepo implements ports.UserRepository using the DAL client.
type UserDALRepo struct {
	client *dal.Client
	l1     *cache.Cache
}

// NewUserDALRepo creates a new UserDALRepo.
func NewUserDALRepo(client *dal.Client, l1 *cache.Cache) *UserDALRepo {
	return &UserDALRepo{client: client, l1: l1}
}

// Create inserts a new user via DAL.
// [traces-to: US-FND-02.1.01]
func (r *UserDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := &dal.QueryStruct{
		Operation: "insert",
		Table:     "users",
		Data:      data,
		Returning: []string{"id", "email", "first_name", "last_name", "status", "created_at"},
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("user create: %w", err)
	}
	return marshalResult(result)
}

// GetByID retrieves a user by ID, checking L1 cache first.
// [traces-to: US-FND-01.1.04, US-FND-01.1.07]
func (r *UserDALRepo) GetByID(ctx context.Context, tenantID, userID string) ([]byte, error) {
	// Check L1 cache
	if cached, ok := r.l1.Get(tenantID, "users", userID); ok {
		return cached, nil
	}

	qs := &dal.QueryStruct{
		Operation: "select",
		Table:     "users",
		Columns:   []string{"id", "email", "first_name", "last_name", "display_name", "phone", "status", "password_hash", "timezone", "locale", "profile_pic_url", "last_login_at", "version", "created_at", "updated_at"},
		Filters: []dal.Filter{
			{Field: "id", Operator: "eq", Value: userID},
			{Field: "is_deleted", Operator: "eq", Value: false},
		},
		Limit: 1,
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("user get by id: %w", err)
	}
	if result.Total == 0 {
		return nil, errors.ErrNotFound
	}

	data, err := marshalResult(result)
	if err != nil {
		return nil, err
	}

	// Populate L1 cache
	_ = r.l1.Set(tenantID, "users", userID, data, cache.DefaultTTL)
	return data, nil
}

// GetByEmail retrieves a user by email address.
// [traces-to: US-FND-01.1.01]
func (r *UserDALRepo) GetByEmail(ctx context.Context, tenantID, email string) ([]byte, error) {
	qs := &dal.QueryStruct{
		Operation: "select",
		Table:     "users",
		Columns:   []string{"id", "email", "first_name", "last_name", "display_name", "phone", "status", "password_hash", "timezone", "locale", "profile_pic_url", "last_login_at", "version", "created_at", "updated_at"},
		Filters: []dal.Filter{
			{Field: "email", Operator: "eq", Value: email},
			{Field: "is_deleted", Operator: "eq", Value: false},
		},
		Limit: 1,
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("user get by email: %w", err)
	}
	if result.Total == 0 {
		return nil, errors.ErrNotFound
	}
	return marshalResult(result)
}

// Update modifies user fields with optimistic locking.
func (r *UserDALRepo) Update(ctx context.Context, tenantID, userID string, data map[string]interface{}, version int) ([]byte, error) {
	data["updated_at"] = time.Now().UTC().Format(time.RFC3339)
	qs := &dal.QueryStruct{
		Operation: "update",
		Table:     "users",
		Data:      data,
		Filters: []dal.Filter{
			{Field: "id", Operator: "eq", Value: userID},
			{Field: "version", Operator: "eq", Value: version},
		},
		Returning: []string{"id", "email", "first_name", "last_name", "status", "version"},
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("user update: %w", err)
	}
	// Invalidate L1 cache
	r.l1.Delete(tenantID, "users", userID)
	return marshalResult(result)
}

// Deactivate soft-deactivates a user.
func (r *UserDALRepo) Deactivate(ctx context.Context, tenantID, userID string, version int) ([]byte, error) {
	data := map[string]interface{}{
		"status":     "deactivated",
		"updated_at": time.Now().UTC().Format(time.RFC3339),
		"version":    version + 1,
	}
	return r.Update(ctx, tenantID, userID, data, version)
}

// List returns paginated users.
func (r *UserDALRepo) List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}
	qs := &dal.QueryStruct{
		Operation: "select",
		Table:     "users",
		Columns:   []string{"id", "email", "first_name", "last_name", "status", "created_at"},
		Filters:   []dal.Filter{{Field: "is_deleted", Operator: "eq", Value: false}},
		Limit:     pageSize,
		Offset:    offset,
		OrderByList: []dal.OrderBy{{Field: "created_at", Desc: true}},
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("user list: %w", err)
	}
	return marshalResult(result)
}

// Search searches users by query string.
func (r *UserDALRepo) Search(ctx context.Context, tenantID, query string, page, pageSize int) ([]byte, error) {
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}
	qs := &dal.QueryStruct{
		Operation: "select",
		Table:     "users",
		Columns:   []string{"id", "email", "first_name", "last_name", "status"},
		Filters: []dal.Filter{
			{Field: "is_deleted", Operator: "eq", Value: false},
			{Field: "email", Operator: "ilike", Value: "%" + query + "%"},
		},
		Limit:  pageSize,
		Offset: offset,
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("user search: %w", err)
	}
	return marshalResult(result)
}

// SessionDALRepo implements ports.SessionRepository using the DAL client.
// [traces-to: US-FND-01.1.01, US-FND-01.1.04, US-FND-01.1.06]
type SessionDALRepo struct {
	client *dal.Client
}

// NewSessionDALRepo creates a new SessionDALRepo.
func NewSessionDALRepo(client *dal.Client) *SessionDALRepo {
	return &SessionDALRepo{client: client}
}

// Create inserts a new session via DAL.
// [traces-to: US-FND-01.1.01]
func (r *SessionDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := &dal.QueryStruct{
		Operation: "insert",
		Table:     "sessions",
		Data:      data,
		Returning: []string{"id", "user_id", "expires_at"},
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("session create: %w", err)
	}
	return marshalResult(result)
}

// GetByToken retrieves a session by token hash.
// [traces-to: US-FND-01.1.04]
func (r *SessionDALRepo) GetByToken(ctx context.Context, tenantID, tokenHash string) ([]byte, error) {
	qs := &dal.QueryStruct{
		Operation: "select",
		Table:     "sessions",
		Columns:   []string{"id", "user_id", "token", "expires_at", "is_revoked", "created_at"},
		Filters: []dal.Filter{
			{Field: "token", Operator: "eq", Value: tokenHash},
		},
		Limit: 1,
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("session get by token: %w", err)
	}
	if result.Total == 0 {
		return nil, errors.ErrNotFound
	}
	return marshalResult(result)
}

// Revoke invalidates a session by setting is_revoked = true.
// [traces-to: US-FND-01.1.06]
func (r *SessionDALRepo) Revoke(ctx context.Context, tenantID, sessionID string) ([]byte, error) {
	qs := &dal.QueryStruct{
		Operation: "update",
		Table:     "sessions",
		Data:      map[string]interface{}{"is_revoked": true},
		Filters: []dal.Filter{
			{Field: "id", Operator: "eq", Value: sessionID},
		},
		Returning: []string{"id"},
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("session revoke: %w", err)
	}
	return marshalResult(result)
}

// RevokeAllForUser invalidates all sessions for a user.
// [traces-to: US-FND-01.1.07]
func (r *SessionDALRepo) RevokeAllForUser(ctx context.Context, tenantID, userID string) ([]byte, error) {
	qs := &dal.QueryStruct{
		Operation: "update",
		Table:     "sessions",
		Data:      map[string]interface{}{"is_revoked": true},
		Filters: []dal.Filter{
			{Field: "user_id", Operator: "eq", Value: userID},
			{Field: "is_revoked", Operator: "eq", Value: false},
		},
		Returning: []string{"id"},
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("session revoke all: %w", err)
	}
	// Return a count structure
	count := result.Total
	countBytes, _ := msgpack.Marshal(map[string]int{"count": count})
	return countBytes, nil
}

// PasswordResetDALRepo implements ports.PasswordResetRepository using the DAL client.
type PasswordResetDALRepo struct {
	client *dal.Client
}

// NewPasswordResetDALRepo creates a new PasswordResetDALRepo.
func NewPasswordResetDALRepo(client *dal.Client) *PasswordResetDALRepo {
	return &PasswordResetDALRepo{client: client}
}

// Create inserts a new password reset token via DAL.
func (r *PasswordResetDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := &dal.QueryStruct{
		Operation: "insert",
		Table:     "password_reset_tokens",
		Data:      data,
		Returning: []string{"id", "user_id", "expires_at"},
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("password reset create: %w", err)
	}
	return marshalResult(result)
}

// GetByToken retrieves a password reset token.
func (r *PasswordResetDALRepo) GetByToken(ctx context.Context, tenantID, token string) ([]byte, error) {
	qs := &dal.QueryStruct{
		Operation: "select",
		Table:     "password_reset_tokens",
		Columns:   []string{"id", "user_id", "token", "expires_at", "used_at", "created_at"},
		Filters: []dal.Filter{
			{Field: "token", Operator: "eq", Value: token},
		},
		Limit: 1,
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("password reset get: %w", err)
	}
	if result.Total == 0 {
		return nil, errors.ErrNotFound
	}
	return marshalResult(result)
}

// MarkUsed marks a token as used.
func (r *PasswordResetDALRepo) MarkUsed(ctx context.Context, tenantID, tokenID string) ([]byte, error) {
	qs := &dal.QueryStruct{
		Operation: "update",
		Table:     "password_reset_tokens",
		Data:      map[string]interface{}{"used_at": time.Now().UTC().Format(time.RFC3339)},
		Filters: []dal.Filter{
			{Field: "id", Operator: "eq", Value: tokenID},
		},
		Returning: []string{"id"},
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("password reset mark used: %w", err)
	}
	return marshalResult(result)
}

// RoleDALRepo implements ports.RoleRepository using the DAL client.
type RoleDALRepo struct {
	client *dal.Client
	l1     *cache.Cache
}

// NewRoleDALRepo creates a new RoleDALRepo.
func NewRoleDALRepo(client *dal.Client, l1 *cache.Cache) *RoleDALRepo {
	return &RoleDALRepo{client: client, l1: l1}
}

// Create inserts a new role via DAL.
func (r *RoleDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := &dal.QueryStruct{
		Operation: "insert",
		Table:     "roles",
		Data:      data,
		Returning: []string{"id", "name", "status", "created_at"},
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("role create: %w", err)
	}
	return marshalResult(result)
}

// GetByID retrieves a role by ID.
func (r *RoleDALRepo) GetByID(ctx context.Context, tenantID, roleID string) ([]byte, error) {
	if cached, ok := r.l1.Get(tenantID, "roles", roleID); ok {
		return cached, nil
	}
	qs := &dal.QueryStruct{
		Operation: "select",
		Table:     "roles",
		Columns:   []string{"id", "name", "description", "is_seed", "status", "version", "created_at", "updated_at"},
		Filters: []dal.Filter{
			{Field: "id", Operator: "eq", Value: roleID},
			{Field: "is_deleted", Operator: "eq", Value: false},
		},
		Limit: 1,
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("role get by id: %w", err)
	}
	if result.Total == 0 {
		return nil, errors.ErrNotFound
	}
	data, err := marshalResult(result)
	if err != nil {
		return nil, err
	}
	_ = r.l1.Set(tenantID, "roles", roleID, data, cache.DefaultTTL)
	return data, nil
}

// Update modifies role fields with optimistic locking.
func (r *RoleDALRepo) Update(ctx context.Context, tenantID, roleID string, data map[string]interface{}, version int) ([]byte, error) {
	data["updated_at"] = time.Now().UTC().Format(time.RFC3339)
	qs := &dal.QueryStruct{
		Operation: "update",
		Table:     "roles",
		Data:      data,
		Filters: []dal.Filter{
			{Field: "id", Operator: "eq", Value: roleID},
			{Field: "version", Operator: "eq", Value: version},
		},
		Returning: []string{"id", "name", "version"},
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("role update: %w", err)
	}
	r.l1.Delete(tenantID, "roles", roleID)
	return marshalResult(result)
}

// List returns paginated roles.
func (r *RoleDALRepo) List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}
	qs := &dal.QueryStruct{
		Operation: "select",
		Table:     "roles",
		Columns:   []string{"id", "name", "description", "is_seed", "status"},
		Filters:   []dal.Filter{{Field: "is_deleted", Operator: "eq", Value: false}},
		Limit:     pageSize,
		Offset:    offset,
	}
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("role list: %w", err)
	}
	return marshalResult(result)
}

// marshalResult serializes a DAL Result to MsgPack bytes.
func marshalResult(result *dal.Result) ([]byte, error) {
	if result == nil {
		return nil, errors.ErrNotFound
	}
	data, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("marshal result: %w", err)
	}
	return data, nil
}
