// Package application provides shared helpers for incident-sla-service app layer.
package application

import (
	"context"
	"fmt"
	"regexp"

	"github.com/jackc/pgx/v5"
)

// validSchemaRe matches only t_{8hex} or _mgmt patterns.
var validSchemaRe = regexp.MustCompile(`^(t_[0-9a-f]{8}|_mgmt)$`)

// setSearchPath sets the PostgreSQL search_path to the tenant schema within a transaction.
// Validates schema name against t_{8hex} or _mgmt pattern to prevent SQL injection.
func setSearchPath(ctx context.Context, tx pgx.Tx, schemaName string) error {
	if !validSchemaRe.MatchString(schemaName) {
		return fmt.Errorf("invalid schema name: %s", schemaName)
	}
	_, err := tx.Exec(ctx, "SET LOCAL search_path TO "+schemaName)
	if err != nil {
		return fmt.Errorf("set search_path to %s: %w", schemaName, err)
	}
	return nil
}
