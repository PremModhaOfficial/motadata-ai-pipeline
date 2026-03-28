// Package dal implements repository interfaces using the DAL NATS client.
// [traces-to: US-INC-04.1.01, US-INC-04.2.01, US-INC-04.3.01, US-INC-04.4.01]
package dal

import (
	"context"
	"fmt"
	"time"

	dalclient "github.com/motadata/platform/pkg/dal"
	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

func getString(result *dalclient.Result, colIdx, rowIdx int) string {
	if colIdx < len(result.Data) && rowIdx < len(result.Data[colIdx]) {
		if v, ok := result.Data[colIdx][rowIdx].(string); ok {
			return v
		}
	}
	return ""
}

// ConversationRepo implements ports.ConversationRepository.
type ConversationRepo struct{ dal *dalclient.Client }

func NewConversationRepo(dal *dalclient.Client) *ConversationRepo { return &ConversationRepo{dal: dal} }

func (r *ConversationRepo) Create(ctx context.Context, e *domain.ConversationEntry) error {
	qs := dalclient.QueryStruct{Operation: "insert", Table: "conversation_entries", Values: map[string]interface{}{
		"id": e.ID, "tenant_id": e.TenantID, "incident_id": e.IncidentID,
		"entry_type": string(e.EntryType), "content": e.Content, "author_id": e.AuthorID,
		"is_edited": e.IsEdited, "is_deleted": e.IsDeleted, "version": e.Version,
		"created_at": e.CreatedAt, "updated_at": e.UpdatedAt,
	}}
	_, err := r.dal.Mutate(ctx, qs)
	return err
}

func (r *ConversationRepo) GetByID(ctx context.Context, id string) (*domain.ConversationEntry, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "conversation_entries",
		Columns: []interface{}{"id", "tenant_id", "incident_id", "entry_type", "content", "author_id", "is_edited", "is_deleted", "version"},
		Where:   &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}}}, Limit: 1}
	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return nil, fmt.Errorf("get conversation: %w", err)
	}
	if result.Total == 0 {
		return nil, apperrors.NewNotFound("conversation_entry", id)
	}
	return &domain.ConversationEntry{ID: getString(result, 0, 0), TenantID: getString(result, 1, 0), IncidentID: getString(result, 2, 0),
		EntryType: domain.EntryType(getString(result, 3, 0)), Content: getString(result, 4, 0), AuthorID: getString(result, 5, 0)}, nil
}

func (r *ConversationRepo) Update(ctx context.Context, e *domain.ConversationEntry) error {
	qs := dalclient.QueryStruct{Operation: "update", Table: "conversation_entries",
		Where:  &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: e.ID}}},
		Values: map[string]interface{}{"content": e.Content, "is_edited": e.IsEdited, "version": e.Version, "updated_at": e.UpdatedAt}}
	_, err := r.dal.Mutate(ctx, qs)
	return err
}

func (r *ConversationRepo) SoftDelete(ctx context.Context, id string) error {
	qs := dalclient.QueryStruct{Operation: "update", Table: "conversation_entries",
		Where:  &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}}},
		Values: map[string]interface{}{"is_deleted": true, "updated_at": time.Now().UTC()}}
	_, err := r.dal.Mutate(ctx, qs)
	return err
}

func (r *ConversationRepo) ListByIncident(ctx context.Context, incidentID string) ([]domain.ConversationEntry, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "conversation_entries",
		Columns: []interface{}{"id", "tenant_id", "incident_id", "entry_type", "content", "author_id", "is_edited", "is_deleted"},
		Where:   &dalclient.WhereClause{And: []dalclient.Condition{{Field: "incident_id", Op: "eq", Value: incidentID}, {Field: "is_deleted", Op: "eq", Value: false}}},
		OrderBy: []dalclient.OrderSpec{{Field: "created_at"}}, Limit: 500}
	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return nil, err
	}
	entries := make([]domain.ConversationEntry, 0)
	if result.Total > 0 && len(result.Data) > 0 && len(result.Data[0]) > 0 {
		for i := range result.Data[0] {
			entries = append(entries, domain.ConversationEntry{ID: getString(result, 0, i), TenantID: getString(result, 1, i),
				IncidentID: getString(result, 2, i), EntryType: domain.EntryType(getString(result, 3, i)), Content: getString(result, 4, i), AuthorID: getString(result, 5, i)})
		}
	}
	return entries, nil
}

// WorklogRepo implements ports.WorklogRepository.
type WorklogRepo struct{ dal *dalclient.Client }

func NewWorklogRepo(dal *dalclient.Client) *WorklogRepo { return &WorklogRepo{dal: dal} }

func (r *WorklogRepo) Create(ctx context.Context, e *domain.WorklogEntry) error {
	qs := dalclient.QueryStruct{Operation: "insert", Table: "worklog_entries", Values: map[string]interface{}{
		"id": e.ID, "tenant_id": e.TenantID, "incident_id": e.IncidentID,
		"hours": e.Hours, "minutes": e.Minutes, "work_date": e.WorkDate,
		"description": e.Description, "agent_id": e.AgentID, "version": e.Version,
		"created_at": e.CreatedAt, "updated_at": e.UpdatedAt}}
	_, err := r.dal.Mutate(ctx, qs)
	return err
}

func (r *WorklogRepo) GetByID(ctx context.Context, id string) (*domain.WorklogEntry, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "worklog_entries",
		Columns: []interface{}{"id", "tenant_id", "incident_id", "hours", "minutes", "agent_id"},
		Where:   &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}}}, Limit: 1}
	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return nil, err
	}
	if result.Total == 0 {
		return nil, apperrors.NewNotFound("worklog_entry", id)
	}
	return &domain.WorklogEntry{ID: getString(result, 0, 0), TenantID: getString(result, 1, 0), IncidentID: getString(result, 2, 0)}, nil
}

func (r *WorklogRepo) Update(ctx context.Context, e *domain.WorklogEntry) error {
	qs := dalclient.QueryStruct{Operation: "update", Table: "worklog_entries",
		Where:  &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: e.ID}}},
		Values: map[string]interface{}{"hours": e.Hours, "minutes": e.Minutes, "description": e.Description, "version": e.Version, "updated_at": e.UpdatedAt}}
	_, err := r.dal.Mutate(ctx, qs)
	return err
}

func (r *WorklogRepo) Delete(ctx context.Context, id string) error {
	now := time.Now().UTC()
	qs := dalclient.QueryStruct{Operation: "update", Table: "worklog_entries",
		Where:  &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}}},
		Values: map[string]interface{}{"deleted_at": now, "updated_at": now}}
	_, err := r.dal.Mutate(ctx, qs)
	return err
}

func (r *WorklogRepo) ListByIncident(ctx context.Context, incidentID string) ([]domain.WorklogEntry, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "worklog_entries",
		Columns: []interface{}{"id", "tenant_id", "incident_id", "hours", "minutes", "description", "agent_id"},
		Where:   &dalclient.WhereClause{And: []dalclient.Condition{{Field: "incident_id", Op: "eq", Value: incidentID}, {Field: "deleted_at", Op: "is_null"}}},
		OrderBy: []dalclient.OrderSpec{{Field: "created_at", Desc: true}}, Limit: 500}
	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return nil, err
	}
	entries := make([]domain.WorklogEntry, 0)
	if result.Total > 0 && len(result.Data) > 0 && len(result.Data[0]) > 0 {
		for i := range result.Data[0] {
			entries = append(entries, domain.WorklogEntry{ID: getString(result, 0, i), IncidentID: getString(result, 2, i)})
		}
	}
	return entries, nil
}

// WatcherRepo implements ports.WatcherRepository.
type WatcherRepo struct{ dal *dalclient.Client }

func NewWatcherRepo(dal *dalclient.Client) *WatcherRepo { return &WatcherRepo{dal: dal} }

func (r *WatcherRepo) Add(ctx context.Context, w *domain.Watcher) error {
	qs := dalclient.QueryStruct{Operation: "insert", Table: "watchers", Values: map[string]interface{}{
		"id": w.ID, "tenant_id": w.TenantID, "incident_id": w.IncidentID, "user_id": w.UserID, "created_at": w.CreatedAt}}
	_, err := r.dal.Mutate(ctx, qs)
	return err
}

func (r *WatcherRepo) Remove(ctx context.Context, incidentID, userID string) error {
	qs := dalclient.QueryStruct{Operation: "delete", Table: "watchers",
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "incident_id", Op: "eq", Value: incidentID}, {Field: "user_id", Op: "eq", Value: userID}}}}
	_, err := r.dal.Mutate(ctx, qs)
	return err
}

func (r *WatcherRepo) ListByIncident(ctx context.Context, incidentID string) ([]domain.Watcher, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "watchers",
		Columns: []interface{}{"id", "tenant_id", "incident_id", "user_id"},
		Where:   &dalclient.WhereClause{And: []dalclient.Condition{{Field: "incident_id", Op: "eq", Value: incidentID}}}, Limit: 500}
	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return nil, err
	}
	watchers := make([]domain.Watcher, 0)
	if result.Total > 0 && len(result.Data) > 0 && len(result.Data[0]) > 0 {
		for i := range result.Data[0] {
			watchers = append(watchers, domain.Watcher{ID: getString(result, 0, i), IncidentID: getString(result, 2, i), UserID: getString(result, 3, i)})
		}
	}
	return watchers, nil
}

func (r *WatcherRepo) Exists(ctx context.Context, incidentID, userID string) (bool, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "watchers", Columns: []interface{}{"id"},
		Where: &dalclient.WhereClause{And: []dalclient.Condition{{Field: "incident_id", Op: "eq", Value: incidentID}, {Field: "user_id", Op: "eq", Value: userID}}}, Limit: 1}
	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return false, err
	}
	return result.Total > 0, nil
}

// TaskRepo implements ports.TaskRepository.
type TaskRepo struct{ dal *dalclient.Client }

func NewTaskRepo(dal *dalclient.Client) *TaskRepo { return &TaskRepo{dal: dal} }

func (r *TaskRepo) Create(ctx context.Context, t *domain.Task) error {
	qs := dalclient.QueryStruct{Operation: "insert", Table: "tasks", Values: map[string]interface{}{
		"id": t.ID, "tenant_id": t.TenantID, "incident_id": t.IncidentID, "title": t.Title,
		"description": t.Description, "assignee_id": t.AssigneeID, "status": string(t.Status),
		"created_by": t.CreatedBy, "version": t.Version, "created_at": t.CreatedAt, "updated_at": t.UpdatedAt}}
	_, err := r.dal.Mutate(ctx, qs)
	return err
}

func (r *TaskRepo) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	qs := dalclient.QueryStruct{Operation: "select", Table: "tasks",
		Columns: []interface{}{"id", "tenant_id", "incident_id", "title", "description", "assignee_id", "status", "version", "created_by"},
		Where:   &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}}}, Limit: 1}
	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return nil, err
	}
	if result.Total == 0 {
		return nil, apperrors.NewNotFound("task", id)
	}
	return &domain.Task{ID: getString(result, 0, 0), TenantID: getString(result, 1, 0), IncidentID: getString(result, 2, 0),
		Title: getString(result, 3, 0), Status: domain.TaskStatus(getString(result, 6, 0))}, nil
}

func (r *TaskRepo) Update(ctx context.Context, t *domain.Task) error {
	qs := dalclient.QueryStruct{Operation: "update", Table: "tasks",
		Where:  &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: t.ID}}},
		Values: map[string]interface{}{"title": t.Title, "description": t.Description, "assignee_id": t.AssigneeID, "status": string(t.Status), "version": t.Version, "updated_at": t.UpdatedAt}}
	_, err := r.dal.Mutate(ctx, qs)
	return err
}

func (r *TaskRepo) Delete(ctx context.Context, id string) error {
	now := time.Now().UTC()
	qs := dalclient.QueryStruct{Operation: "update", Table: "tasks",
		Where:  &dalclient.WhereClause{And: []dalclient.Condition{{Field: "id", Op: "eq", Value: id}}},
		Values: map[string]interface{}{"deleted_at": now, "updated_at": now}}
	_, err := r.dal.Mutate(ctx, qs)
	return err
}

func (r *TaskRepo) ListByIncident(ctx context.Context, incidentID string, statusFilter *domain.TaskStatus) ([]domain.Task, error) {
	conditions := []dalclient.Condition{{Field: "incident_id", Op: "eq", Value: incidentID}, {Field: "deleted_at", Op: "is_null"}}
	if statusFilter != nil {
		conditions = append(conditions, dalclient.Condition{Field: "status", Op: "eq", Value: string(*statusFilter)})
	}
	qs := dalclient.QueryStruct{Operation: "select", Table: "tasks",
		Columns: []interface{}{"id", "tenant_id", "incident_id", "title", "description", "assignee_id", "status", "version"},
		Where:   &dalclient.WhereClause{And: conditions}, OrderBy: []dalclient.OrderSpec{{Field: "created_at"}}, Limit: 500}
	result, err := r.dal.Query(ctx, qs)
	if err != nil {
		return nil, err
	}
	tasks := make([]domain.Task, 0)
	if result.Total > 0 && len(result.Data) > 0 && len(result.Data[0]) > 0 {
		for i := range result.Data[0] {
			tasks = append(tasks, domain.Task{ID: getString(result, 0, i), Title: getString(result, 3, i), Status: domain.TaskStatus(getString(result, 6, i))})
		}
	}
	return tasks, nil
}
