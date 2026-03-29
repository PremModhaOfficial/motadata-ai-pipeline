// Package dal provides DAL client adapter implementations for collab repositories.
// [traces-to: ALL]
package dal

import (
	"context"
	"fmt"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
)

// CollabDALRepo implements conversation and worklog repository interfaces.
type CollabDALRepo struct {
	client *dal.Client
	table  string
}

// NewCollabDALRepo creates a new CollabDALRepo for the given table.
func NewCollabDALRepo(client *dal.Client, table string) *CollabDALRepo {
	return &CollabDALRepo{client: client, table: table}
}

// Add adds a conversation or worklog entry.
func (r *CollabDALRepo) Add(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert(r.table, data).WithReturning("id")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal add %s: %w", r.table, err)
	}
	return msgpack.Marshal(result)
}

// Edit edits a conversation or worklog entry.
func (r *CollabDALRepo) Edit(ctx context.Context, tenantID, entryID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewUpdate(r.table, data).Where("id", "eq", entryID).WithReturning("id")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal edit %s: %w", r.table, err)
	}
	return msgpack.Marshal(result)
}

// Delete soft-deletes an entry.
func (r *CollabDALRepo) Delete(ctx context.Context, tenantID, entryID string) ([]byte, error) {
	qs := dal.NewSoftDelete(r.table).Where("id", "eq", entryID).WithReturning("id")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal delete %s: %w", r.table, err)
	}
	return msgpack.Marshal(result)
}

// List lists entries for an incident.
func (r *CollabDALRepo) List(ctx context.Context, tenantID, incidentID string, page, pageSize int) ([]byte, error) {
	qs := dal.NewSelect(r.table, "*").
		Where("incident_id", "eq", incidentID).
		Where("is_deleted", "eq", false).
		OrderByDesc("created_at").
		Page(page, pageSize)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list %s: %w", r.table, err)
	}
	return msgpack.Marshal(result)
}

// WatcherDALRepo implements ports.WatcherRepository.
type WatcherDALRepo struct {
	client *dal.Client
}

// NewWatcherDALRepo creates a new WatcherDALRepo.
func NewWatcherDALRepo(client *dal.Client) *WatcherDALRepo {
	return &WatcherDALRepo{client: client}
}

// Add adds a watcher.
func (r *WatcherDALRepo) Add(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert("incident_watchers", data).WithReturning("id")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal add watcher: %w", err)
	}
	return msgpack.Marshal(result)
}

// Remove removes a watcher.
func (r *WatcherDALRepo) Remove(ctx context.Context, tenantID, incidentID, userID string) ([]byte, error) {
	qs := dal.NewSoftDelete("incident_watchers").
		Where("incident_id", "eq", incidentID).
		Where("user_id", "eq", userID).
		WithReturning("id")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal remove watcher: %w", err)
	}
	return msgpack.Marshal(result)
}

// List lists watchers for an incident.
func (r *WatcherDALRepo) List(ctx context.Context, tenantID, incidentID string) ([]byte, error) {
	qs := dal.NewSelect("incident_watchers", "*").
		Where("incident_id", "eq", incidentID).
		WithLimit(1000)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list watchers: %w", err)
	}
	return msgpack.Marshal(result)
}

// TaskDALRepo implements ports.TaskRepository.
type TaskDALRepo struct {
	client *dal.Client
}

// NewTaskDALRepo creates a new TaskDALRepo.
func NewTaskDALRepo(client *dal.Client) *TaskDALRepo {
	return &TaskDALRepo{client: client}
}

// Create creates a task.
func (r *TaskDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert("incident_tasks", data).WithReturning("id")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create task: %w", err)
	}
	return msgpack.Marshal(result)
}

// Update updates a task.
func (r *TaskDALRepo) Update(ctx context.Context, tenantID, taskID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewUpdate("incident_tasks", data).Where("id", "eq", taskID).WithReturning("id")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal update task: %w", err)
	}
	return msgpack.Marshal(result)
}

// Delete deletes a task.
func (r *TaskDALRepo) Delete(ctx context.Context, tenantID, taskID string) ([]byte, error) {
	qs := dal.NewSoftDelete("incident_tasks").Where("id", "eq", taskID).WithReturning("id")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal delete task: %w", err)
	}
	return msgpack.Marshal(result)
}

// List lists tasks for an incident.
func (r *TaskDALRepo) List(ctx context.Context, tenantID, incidentID string, page, pageSize int) ([]byte, error) {
	qs := dal.NewSelect("incident_tasks", "*").
		Where("incident_id", "eq", incidentID).
		Where("is_deleted", "eq", false).
		OrderByAsc("created_at").
		Page(page, pageSize)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list tasks: %w", err)
	}
	return msgpack.Marshal(result)
}

// LinkDALRepo implements ports.LinkRepository.
type LinkDALRepo struct {
	client *dal.Client
}

// NewLinkDALRepo creates a new LinkDALRepo.
func NewLinkDALRepo(client *dal.Client) *LinkDALRepo {
	return &LinkDALRepo{client: client}
}

// Add adds a link.
func (r *LinkDALRepo) Add(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert("incident_links", data).WithReturning("id")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal add link: %w", err)
	}
	return msgpack.Marshal(result)
}

// Remove removes a link.
func (r *LinkDALRepo) Remove(ctx context.Context, tenantID, linkID string) ([]byte, error) {
	qs := dal.NewSoftDelete("incident_links").Where("id", "eq", linkID).WithReturning("id")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal remove link: %w", err)
	}
	return msgpack.Marshal(result)
}

// List lists links for an incident.
func (r *LinkDALRepo) List(ctx context.Context, tenantID, incidentID string) ([]byte, error) {
	qs := dal.NewSelect("incident_links", "*").
		Where("source_id", "eq", incidentID).
		WithLimit(1000)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list links: %w", err)
	}
	return msgpack.Marshal(result)
}

// FilterPresetDALRepo implements ports.FilterPresetRepository.
type FilterPresetDALRepo struct {
	client *dal.Client
}

// NewFilterPresetDALRepo creates a new FilterPresetDALRepo.
func NewFilterPresetDALRepo(client *dal.Client) *FilterPresetDALRepo {
	return &FilterPresetDALRepo{client: client}
}

// Create creates a filter preset.
func (r *FilterPresetDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert("filter_presets", data).WithReturning("id")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create preset: %w", err)
	}
	return msgpack.Marshal(result)
}

// Delete deletes a filter preset.
func (r *FilterPresetDALRepo) Delete(ctx context.Context, tenantID, presetID string) ([]byte, error) {
	qs := dal.NewSoftDelete("filter_presets").Where("id", "eq", presetID).WithReturning("id")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal delete preset: %w", err)
	}
	return msgpack.Marshal(result)
}

// List lists filter presets for a user.
func (r *FilterPresetDALRepo) List(ctx context.Context, tenantID, userID string) ([]byte, error) {
	qs := dal.NewSelect("filter_presets", "*").
		Where("user_id", "eq", userID).
		Where("is_deleted", "eq", false).
		OrderByAsc("name").
		WithLimit(100)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list presets: %w", err)
	}
	return msgpack.Marshal(result)
}
