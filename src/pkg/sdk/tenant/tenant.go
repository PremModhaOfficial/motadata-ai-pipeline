// Package tenant provides tenant context extraction, schema resolution,
// and search path management for multi-tenant services.
// [traces-to: sdk]
package tenant

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	sdkerrors "github.com/motadata/platform/pkg/sdk/errors"
)

// Header constants for NATS message headers.
const (
	HeaderTenantID  = "X-Tenant-ID"
	HeaderUserID    = "X-User-ID"
	HeaderUserRoles = "X-User-Roles"
	HeaderRequestID = "X-Request-ID"
)

// TenantContext carries per-request tenant isolation data.
type TenantContext struct {
	TenantID   string   `json:"tenant_id"`
	SchemaName string   `json:"schema_name"`
	UserID     string   `json:"user_id"`
	Roles      []string `json:"roles"`
	RequestID  string   `json:"request_id"`
}

// Validate checks that the TenantContext has the minimum required fields.
func (tc TenantContext) Validate() error {
	if tc.TenantID == "" {
		return sdkerrors.Wrap(sdkerrors.ErrUnauthorized, "MISSING_TENANT_ID", "tenant ID is required")
	}
	return nil
}

// HeaderGetter abstracts reading headers from a NATS message,
// allowing tests to avoid importing the nats package directly.
type HeaderGetter interface {
	Header() map[string][]string
}

// FromHeaders extracts TenantContext from a HeaderGetter (typically a NATS message).
func FromHeaders(hg HeaderGetter) (TenantContext, error) {
	h := hg.Header()
	tenantID := firstVal(h, HeaderTenantID)
	if tenantID == "" {
		return TenantContext{}, sdkerrors.Wrap(
			sdkerrors.ErrUnauthorized, "MISSING_TENANT_ID", "X-Tenant-ID header is required",
		)
	}

	roles := parseRoles(firstVal(h, HeaderUserRoles))

	return TenantContext{
		TenantID:  tenantID,
		UserID:    firstVal(h, HeaderUserID),
		Roles:     roles,
		RequestID: firstVal(h, HeaderRequestID),
	}, nil
}

func firstVal(h map[string][]string, key string) string {
	vals, ok := h[key]
	if !ok || len(vals) == 0 {
		return ""
	}
	return vals[0]
}

func parseRoles(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	roles := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			roles = append(roles, trimmed)
		}
	}
	return roles
}

// TxExecutor abstracts a database transaction for SetSearchPath.
type TxExecutor interface {
	Exec(ctx context.Context, sql string, arguments ...any) (any, error)
}

// SetSearchPath executes SET LOCAL search_path within an active transaction.
// The schema name is validated to prevent SQL injection.
func SetSearchPath(ctx context.Context, tx TxExecutor, schemaName string) error {
	if !isValidSchemaName(schemaName) {
		return sdkerrors.Wrap(
			sdkerrors.ErrValidation, "INVALID_SCHEMA", fmt.Sprintf("invalid schema name: %s", schemaName),
		)
	}
	// SET LOCAL is transaction-scoped and resets when the transaction ends.
	_, err := tx.Exec(ctx, fmt.Sprintf("SET LOCAL search_path = '%s'", schemaName))
	if err != nil {
		return fmt.Errorf("set search path to %s: %w", schemaName, err)
	}
	return nil
}

// isValidSchemaName validates tenant schema names (t_ followed by 8 hex chars)
// or the management schema (_mgmt).
func isValidSchemaName(name string) bool {
	if name == "_mgmt" {
		return true
	}
	if len(name) != 10 || !strings.HasPrefix(name, "t_") {
		return false
	}
	for _, c := range name[2:] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

// SchemaResolver looks up tenant schema names from the management database.
type SchemaResolver struct {
	mu    sync.RWMutex
	cache map[string]cacheEntry
}

type cacheEntry struct {
	schema    string
	expiresAt time.Time
}

const schemaCacheTTL = 5 * time.Minute

// NewSchemaResolver creates a SchemaResolver with an in-process cache.
func NewSchemaResolver() *SchemaResolver {
	return &SchemaResolver{
		cache: make(map[string]cacheEntry),
	}
}

// PoolQuerier abstracts pgxpool.Pool.QueryRow for testability.
type PoolQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) Row
}

// Row abstracts pgx.Row.Scan.
type Row interface {
	Scan(dest ...any) error
}

// Resolve looks up t_{8hex} from _mgmt.tenants for a tenant_id.
// Results are cached in-process with 5-minute TTL.
func (r *SchemaResolver) Resolve(ctx context.Context, pool PoolQuerier, tenantID string) (string, error) {
	if tenantID == "" {
		return "", sdkerrors.Wrap(sdkerrors.ErrValidation, "EMPTY_TENANT_ID", "tenant ID cannot be empty")
	}

	// Check cache first.
	r.mu.RLock()
	if entry, ok := r.cache[tenantID]; ok && time.Now().Before(entry.expiresAt) {
		r.mu.RUnlock()
		return entry.schema, nil
	}
	r.mu.RUnlock()

	// Query management schema.
	var schema string
	row := pool.QueryRow(ctx,
		"SELECT schema_name FROM _mgmt.tenants WHERE tenant_id = $1 AND is_active = true",
		tenantID,
	)
	if err := row.Scan(&schema); err != nil {
		return "", sdkerrors.Wrap(sdkerrors.ErrNotFound, "TENANT_NOT_FOUND",
			fmt.Sprintf("tenant %s not found or inactive", tenantID))
	}

	// Update cache.
	r.mu.Lock()
	r.cache[tenantID] = cacheEntry{schema: schema, expiresAt: time.Now().Add(schemaCacheTTL)}
	r.mu.Unlock()

	return schema, nil
}

// Invalidate removes a tenant from the cache.
func (r *SchemaResolver) Invalidate(tenantID string) {
	r.mu.Lock()
	delete(r.cache, tenantID)
	r.mu.Unlock()
}
