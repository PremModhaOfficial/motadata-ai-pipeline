// Package migration provides schema migration execution for the DAL.
// [traces-to: ALL]
package migration

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/motadata/platform/services/data-access-layer/internal/pool"
)

// Runner executes SQL migrations against a tenant schema.
type Runner struct {
	poolMgr *pool.Manager
	logger  *slog.Logger
}

// NewRunner creates a new migration Runner.
func NewRunner(poolMgr *pool.Manager) *Runner {
	return &Runner{
		poolMgr: poolMgr,
		logger:  slog.Default(),
	}
}

// NewRunnerWithLogger creates a new migration Runner with a custom logger.
func NewRunnerWithLogger(poolMgr *pool.Manager, logger *slog.Logger) *Runner {
	return &Runner{poolMgr: poolMgr, logger: logger}
}

// Run executes migrations for the given database and schema.
// migrationDir is the path to the directory containing .up.sql files.
// If migrationDir is empty, Run is a no-op (useful for tenant schema creation
// which runs after ProvisionSchema sets the search_path).
func (r *Runner) Run(ctx context.Context, appDB, migrationDir string) error {
	if migrationDir == "" {
		return nil
	}

	p, err := r.poolMgr.GetOrCreatePool(ctx, appDB)
	if err != nil {
		return fmt.Errorf("migration runner: get pool for %s: %w", appDB, err)
	}

	conn, err := p.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("migration runner: acquire connection: %w", err)
	}
	defer conn.Release()

	// Ensure migrations tracking table exists (in _mgmt schema or public)
	_, err = conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ DEFAULT NOW()
		)
	`)
	if err != nil {
		return fmt.Errorf("migration runner: ensure migrations table: %w", err)
	}

	// Collect applied migrations
	rows, err := conn.Query(ctx, "SELECT version FROM schema_migrations ORDER BY version")
	if err != nil {
		return fmt.Errorf("migration runner: query applied migrations: %w", err)
	}
	applied := make(map[string]bool)
	for rows.Next() {
		var version string
		if scanErr := rows.Scan(&version); scanErr == nil {
			applied[version] = true
		}
	}
	rows.Close()

	// Collect .up.sql files from migrationDir
	var upFiles []string
	err = filepath.WalkDir(migrationDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil // skip unreadable entries
		}
		if !d.IsDir() && strings.HasSuffix(path, ".up.sql") {
			upFiles = append(upFiles, path)
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("migration runner: walk %s: %w", migrationDir, err)
	}

	sort.Strings(upFiles)

	// Apply pending migrations in order
	for _, filePath := range upFiles {
		version := filepath.Base(filePath)
		version = strings.TrimSuffix(version, ".up.sql")

		if applied[version] {
			continue
		}

		sqlBytes, readErr := os.ReadFile(filePath)
		if readErr != nil {
			return fmt.Errorf("migration runner: read %s: %w", filePath, readErr)
		}

		r.logger.Info("applying migration", "version", version, "database", appDB)

		if _, execErr := conn.Exec(ctx, string(sqlBytes)); execErr != nil {
			return fmt.Errorf("migration runner: apply %s: %w", version, execErr)
		}

		if _, insertErr := conn.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", version); insertErr != nil {
			return fmt.Errorf("migration runner: record %s: %w", version, insertErr)
		}

		r.logger.Info("migration applied", "version", version)
	}

	return nil
}
