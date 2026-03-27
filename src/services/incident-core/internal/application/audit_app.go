// Package application provides audit use case orchestration for incident-core-service.
// [traces-to: US-INC-01.1.07]
// [traces-to: US-INC-01.4.01]
// [traces-to: US-INC-01.4.02]
// [traces-to: US-INC-01.4.03]
// [traces-to: US-INC-01.4.04]
// [traces-to: US-INC-01.4.05]
package application

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	sdkdb "github.com/motadata/platform/pkg/sdk/database"
	"github.com/motadata/platform/services/incident-core/internal/domain"
	"github.com/motadata/platform/services/incident-core/internal/ports"
)

// AuditAppService orchestrates audit entry use cases.
type AuditAppService struct {
	pool   *pgxpool.Pool
	audits ports.AuditStorer
}

// NewAuditAppService creates a new AuditAppService.
func NewAuditAppService(pool *pgxpool.Pool, audits ports.AuditStorer) *AuditAppService {
	return &AuditAppService{pool: pool, audits: audits}
}

// LogEvent writes an audit entry within a tenant-scoped transaction.
// [traces-to: US-INC-01.1.07]
func (s *AuditAppService) LogEvent(ctx context.Context, schemaName string, entry *domain.AuditEntry) error {
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.audits.Create(ctx, tx, entry); err != nil {
			return fmt.Errorf("audit log event: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("log audit event tx: %w", err)
	}
	return nil
}

// ListByIncident returns audit entries for a given incident with optional filters.
// [traces-to: US-INC-01.4.01]
// [traces-to: US-INC-01.4.02]
// [traces-to: US-INC-01.4.03]
// [traces-to: US-INC-01.4.04]
// [traces-to: US-INC-01.4.05]
func (s *AuditAppService) ListByIncident(ctx context.Context, schemaName string, incidentID uuid.UUID, queryJSON []byte) ([]byte, error) {
	var result []byte
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		result, err = s.audits.ListByIncident(ctx, tx, incidentID, queryJSON)
		if err != nil {
			return fmt.Errorf("list audit entries: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
