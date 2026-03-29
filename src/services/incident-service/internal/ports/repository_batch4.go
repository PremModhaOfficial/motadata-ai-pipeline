// Package ports provides extended repository interfaces for Batch 4 stories.
// [traces-to: US-INC-04.3.01, US-INC-04.3.06, US-INC-04.2.06]
// [traces-to: US-INC-01.4.02, US-INC-01.5.01]
package ports

import "context"

// WatcherExistenceChecker extends WatcherRepository with existence checking.
type WatcherExistenceChecker interface {
	Exists(ctx context.Context, tenantID, incidentID, userID string) (bool, error)
}

// WorklogSummaryProvider extends WorklogRepository with summary queries.
type WorklogSummaryProvider interface {
	SummaryByIncident(ctx context.Context, tenantID, incidentID string) ([]byte, error)
}

// AuditExporter extends AuditRepository with export capability.
type AuditExporter interface {
	ExportByIncident(ctx context.Context, tenantID, incidentID string) ([]byte, error)
}

// LinkByTargetLister extends LinkRepository to find links by target as well.
type LinkByTargetLister interface {
	ListByTarget(ctx context.Context, tenantID, targetID string) ([]byte, error)
}

// TaskGetByID extends TaskRepository with get-by-ID.
type TaskGetByID interface {
	GetByID(ctx context.Context, tenantID, taskID string) ([]byte, error)
}

// ConversationGetByID extends ConversationRepository with get-by-ID.
type ConversationGetByID interface {
	GetByID(ctx context.Context, tenantID, entryID string) ([]byte, error)
}

// WorklogGetByID extends WorklogRepository with get-by-ID.
type WorklogGetByID interface {
	GetByID(ctx context.Context, tenantID, entryID string) ([]byte, error)
}
