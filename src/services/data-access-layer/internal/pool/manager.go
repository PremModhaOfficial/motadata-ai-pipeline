// Package pool manages pgxpool connections per app-database.
// [traces-to: ALL]
package pool

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/motadata/platform/pkg/tenant"
)

// Manager manages a pool of pgxpool.Pool instances, one per app-database.
type Manager struct {
	pools map[string]*pgxpool.Pool
	mu    sync.RWMutex
	dsn   string
}

// NewManager creates a new pool Manager with a base DSN template.
// The DSN should include all connection params except the database name.
func NewManager(dsn string) *Manager {
	return &Manager{
		pools: make(map[string]*pgxpool.Pool),
		dsn:   dsn,
	}
}

// AcquireForTenant acquires a connection from the app-database pool
// and sets the search_path to the tenant's schema.
func (m *Manager) AcquireForTenant(ctx context.Context, appDB, tenantID string) (*pgxpool.Conn, error) {
	p, err := m.GetOrCreatePool(ctx, appDB)
	if err != nil {
		return nil, fmt.Errorf("pool: acquire for tenant: %w", err)
	}

	conn, err := p.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("pool: acquire connection: %w", err)
	}

	schema := tenant.SchemaName(tenantID)
	// Use quoted identifier for defense-in-depth against schema name injection
	_, err = conn.Exec(ctx, fmt.Sprintf(`SET search_path TO "%s"`, schema))
	if err != nil {
		conn.Release()
		return nil, fmt.Errorf("pool: set search_path to %s: %w", schema, err)
	}

	return conn, nil
}

// GetPool returns a pool for the given database if it already exists.
func (m *Manager) GetPool(_ context.Context, database string) (*pgxpool.Pool, error) {
	m.mu.RLock()
	p, ok := m.pools[database]
	m.mu.RUnlock()
	if ok {
		return p, nil
	}
	return nil, fmt.Errorf("pool: no pool for database %s", database)
}

// GetOrCreatePool returns the pool for a given database, creating one if needed.
func (m *Manager) GetOrCreatePool(ctx context.Context, database string) (*pgxpool.Pool, error) {
	m.mu.RLock()
	p, ok := m.pools[database]
	m.mu.RUnlock()
	if ok {
		return p, nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// Double-check after acquiring write lock
	if p, ok := m.pools[database]; ok {
		return p, nil
	}

	dsn := m.dsnForDatabase(database)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("pool: create pool for %s: %w", database, err)
	}

	m.pools[database] = pool
	return pool, nil
}

// AddPool manually adds a pool for a database (useful for testing).
func (m *Manager) AddPool(database string, p *pgxpool.Pool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pools[database] = p
}

// Close closes all managed pools.
func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.pools {
		p.Close()
	}
}

// dsnForDatabase derives a DSN for a specific database from the base DSN.
func (m *Manager) dsnForDatabase(database string) string {
	// If the base DSN contains a database name, replace it
	dsn := m.dsn
	if idx := strings.Index(dsn, "dbname="); idx >= 0 {
		end := strings.IndexByte(dsn[idx:], ' ')
		if end < 0 {
			dsn = dsn[:idx] + "dbname=" + database
		} else {
			dsn = dsn[:idx] + "dbname=" + database + dsn[idx+end:]
		}
		return dsn
	}
	// For URL-style DSN, replace the path component
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		// Find the last / before ? (database name in URL)
		qIdx := strings.Index(dsn, "?")
		base := dsn
		query := ""
		if qIdx >= 0 {
			base = dsn[:qIdx]
			query = dsn[qIdx:]
		}
		lastSlash := strings.LastIndex(base, "/")
		if lastSlash >= 0 {
			return base[:lastSlash+1] + database + query
		}
	}
	return dsn
}
