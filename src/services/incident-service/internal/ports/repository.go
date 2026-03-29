// Package ports defines repository interfaces for the incident service.
// [traces-to: US-INC-01.1.01, US-INC-01.1.02, US-INC-01.1.03, US-INC-01.1.04]
// [traces-to: US-INC-02.1.01, US-INC-02.1.02, US-INC-02.1.03, US-INC-02.1.04, US-INC-02.1.06]
// [traces-to: US-INC-02.2.01, US-INC-02.2.02, US-INC-02.2.03, US-INC-02.2.05]
// [traces-to: US-INC-03.1.01, US-INC-03.1.02, US-INC-03.1.03, US-INC-03.1.04, US-INC-03.1.05]
package ports

import "context"

// IncidentRepository defines data access operations for incidents.
type IncidentRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByID(ctx context.Context, tenantID, incidentID string) ([]byte, error)
	Update(ctx context.Context, tenantID, incidentID string, data map[string]interface{}, version int) ([]byte, error)
	List(ctx context.Context, tenantID string, filters map[string]interface{}, page, pageSize int) ([]byte, error)
	SoftDelete(ctx context.Context, tenantID, incidentID string) ([]byte, error)
	CountByCategoryID(ctx context.Context, tenantID, categoryID string) (int, error)
}

// CategoryRepository defines data access operations for categories.
type CategoryRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByID(ctx context.Context, tenantID, categoryID string) ([]byte, error)
	Update(ctx context.Context, tenantID, categoryID string, data map[string]interface{}, version int) ([]byte, error)
	Delete(ctx context.Context, tenantID, categoryID string) ([]byte, error)
	List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
	Tree(ctx context.Context, tenantID string) ([]byte, error)
	CountChildren(ctx context.Context, tenantID, categoryID string) (int, error)
	GetDefault(ctx context.Context, tenantID string) ([]byte, error)
}

// CustomFieldRepository defines data access operations for custom field definitions.
type CustomFieldRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByID(ctx context.Context, tenantID, fieldID string) ([]byte, error)
	Update(ctx context.Context, tenantID, fieldID string, data map[string]interface{}, version int) ([]byte, error)
	Delete(ctx context.Context, tenantID, fieldID string) ([]byte, error)
	List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
}

// AuditRepository defines data access operations for audit entries.
type AuditRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	List(ctx context.Context, tenantID, incidentID string, filters map[string]interface{}, page, pageSize int) ([]byte, error)
}

// ConversationRepository defines data access operations for conversation entries.
type ConversationRepository interface {
	Add(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	Edit(ctx context.Context, tenantID, entryID string, data map[string]interface{}) ([]byte, error)
	Delete(ctx context.Context, tenantID, entryID string) ([]byte, error)
	List(ctx context.Context, tenantID, incidentID string, page, pageSize int) ([]byte, error)
}

// WorklogRepository defines data access operations for worklog entries.
type WorklogRepository interface {
	Add(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	Edit(ctx context.Context, tenantID, entryID string, data map[string]interface{}) ([]byte, error)
	Delete(ctx context.Context, tenantID, entryID string) ([]byte, error)
	List(ctx context.Context, tenantID, incidentID string, page, pageSize int) ([]byte, error)
}

// WatcherRepository defines data access operations for watchlist entries.
type WatcherRepository interface {
	Add(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	Remove(ctx context.Context, tenantID, incidentID, userID string) ([]byte, error)
	List(ctx context.Context, tenantID, incidentID string) ([]byte, error)
}

// TaskRepository defines data access operations for tasks.
type TaskRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	Update(ctx context.Context, tenantID, taskID string, data map[string]interface{}) ([]byte, error)
	Delete(ctx context.Context, tenantID, taskID string) ([]byte, error)
	List(ctx context.Context, tenantID, incidentID string, page, pageSize int) ([]byte, error)
}

// LinkRepository defines data access operations for entity links.
type LinkRepository interface {
	Add(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	Remove(ctx context.Context, tenantID, linkID string) ([]byte, error)
	List(ctx context.Context, tenantID, incidentID string) ([]byte, error)
}

// FilterPresetRepository defines data access operations for filter presets.
type FilterPresetRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	Delete(ctx context.Context, tenantID, presetID string) ([]byte, error)
	List(ctx context.Context, tenantID, userID string) ([]byte, error)
}
