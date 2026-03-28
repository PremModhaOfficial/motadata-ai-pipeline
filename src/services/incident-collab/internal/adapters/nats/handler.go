// Package nats implements NATS request handlers for incident-collab.
// [traces-to: US-INC-04.1.01, US-INC-04.2.01, US-INC-04.3.01, US-INC-04.4.01]
package nats

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"

	"github.com/motadata/platform/pkg/middleware"
	"github.com/motadata/platform/pkg/response"
	"github.com/motadata/platform/services/incident-collab/internal/application"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

// Handler registers NATS request handlers for incident-collab.
type Handler struct {
	convSvc    *application.ConversationService
	worklogSvc *application.WorklogService
	watcherSvc *application.WatcherService
	taskSvc    *application.TaskService
}

// NewHandler creates a new NATS handler.
func NewHandler(convSvc *application.ConversationService, worklogSvc *application.WorklogService, watcherSvc *application.WatcherService, taskSvc *application.TaskService) *Handler {
	return &Handler{convSvc: convSvc, worklogSvc: worklogSvc, watcherSvc: watcherSvc, taskSvc: taskSvc}
}

// RegisterSubscriptions registers all NATS queue subscriptions.
func (h *Handler) RegisterSubscriptions(nc *nats.Conn) error {
	handlers := map[string]middleware.HandlerFunc{
		"tenant.*.incident-collab.conversation.request.add":    h.handleConvAdd,
		"tenant.*.incident-collab.conversation.request.update": h.handleConvUpdate,
		"tenant.*.incident-collab.conversation.request.delete": h.handleConvDelete,
		"tenant.*.incident-collab.conversation.request.list":   h.handleConvList,
		"tenant.*.incident-collab.worklog.request.add":         h.handleWorklogAdd,
		"tenant.*.incident-collab.worklog.request.update":      h.handleWorklogUpdate,
		"tenant.*.incident-collab.worklog.request.delete":      h.handleWorklogDelete,
		"tenant.*.incident-collab.worklog.request.list":        h.handleWorklogList,
		"tenant.*.incident-collab.watcher.request.add":         h.handleWatcherAdd,
		"tenant.*.incident-collab.watcher.request.remove":      h.handleWatcherRemove,
		"tenant.*.incident-collab.watcher.request.list":        h.handleWatcherList,
		"tenant.*.incident-collab.task.request.create":         h.handleTaskCreate,
		"tenant.*.incident-collab.task.request.update":         h.handleTaskUpdate,
		"tenant.*.incident-collab.task.request.delete":         h.handleTaskDelete,
		"tenant.*.incident-collab.task.request.transition":     h.handleTaskTransition,
		"tenant.*.incident-collab.task.request.list":           h.handleTaskList,
	}
	for subject, handler := range handlers {
		wrapped := middleware.Chain(handler, middleware.OTel("incident-collab"), middleware.Tenant(), middleware.Auth())
		if _, err := nc.QueueSubscribe(subject, "incident-collab-"+subject, wrapped); err != nil {
			return fmt.Errorf("subscribe %s: %w", subject, err)
		}
	}
	return nil
}

func (h *Handler) handleConvAdd(ctx context.Context, msg *nats.Msg) error {
	var req struct{ Body json.RawMessage `json:"body"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	var entry domain.ConversationEntry
	if err := json.Unmarshal(req.Body, &entry); err != nil { return fmt.Errorf("unmarshal body: %w", err) }
	result, err := h.convSvc.Add(ctx, &entry)
	if err != nil { return err }
	return response.ReplyCreated(msg, result)
}

func (h *Handler) handleConvUpdate(ctx context.Context, msg *nats.Msg) error {
	var req struct { Body json.RawMessage `json:"body"`; PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	var body struct{ Content string `json:"content"` }
	if err := json.Unmarshal(req.Body, &body); err != nil { return fmt.Errorf("unmarshal body: %w", err) }
	result, err := h.convSvc.Update(ctx, req.PathParams["entryId"], body.Content)
	if err != nil { return err }
	return response.Reply(msg, result)
}

func (h *Handler) handleConvDelete(ctx context.Context, msg *nats.Msg) error {
	var req struct{ PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	return h.convSvc.Delete(ctx, req.PathParams["entryId"])
}

func (h *Handler) handleConvList(ctx context.Context, msg *nats.Msg) error {
	var req struct{ PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	entries, err := h.convSvc.List(ctx, req.PathParams["incidentId"])
	if err != nil { return err }
	return response.Reply(msg, entries)
}

func (h *Handler) handleWorklogAdd(ctx context.Context, msg *nats.Msg) error {
	var req struct{ Body json.RawMessage `json:"body"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	var entry domain.WorklogEntry
	if err := json.Unmarshal(req.Body, &entry); err != nil { return fmt.Errorf("unmarshal body: %w", err) }
	result, err := h.worklogSvc.Add(ctx, &entry)
	if err != nil { return err }
	return response.ReplyCreated(msg, result)
}

func (h *Handler) handleWorklogUpdate(ctx context.Context, msg *nats.Msg) error {
	var req struct { Body json.RawMessage `json:"body"`; PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	var body struct { Hours int `json:"hours"`; Minutes int `json:"minutes"`; Description string `json:"description"` }
	if err := json.Unmarshal(req.Body, &body); err != nil { return fmt.Errorf("unmarshal body: %w", err) }
	result, err := h.worklogSvc.Update(ctx, req.PathParams["entryId"], body.Hours, body.Minutes, body.Description)
	if err != nil { return err }
	return response.Reply(msg, result)
}

func (h *Handler) handleWorklogDelete(ctx context.Context, msg *nats.Msg) error {
	var req struct{ PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	return h.worklogSvc.Delete(ctx, req.PathParams["entryId"])
}

func (h *Handler) handleWorklogList(ctx context.Context, msg *nats.Msg) error {
	var req struct{ PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	entries, totalH, totalM, err := h.worklogSvc.List(ctx, req.PathParams["incidentId"])
	if err != nil { return err }
	return response.Reply(msg, map[string]interface{}{"entries": entries, "total_hours": totalH, "total_minutes": totalM})
}

func (h *Handler) handleWatcherAdd(ctx context.Context, msg *nats.Msg) error {
	var req struct { Body json.RawMessage `json:"body"`; PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	var body struct{ UserID string `json:"user_id"` }
	if err := json.Unmarshal(req.Body, &body); err != nil { return fmt.Errorf("unmarshal body: %w", err) }
	result, err := h.watcherSvc.Add(ctx, req.PathParams["incidentId"], body.UserID)
	if err != nil { return err }
	return response.ReplyCreated(msg, result)
}

func (h *Handler) handleWatcherRemove(ctx context.Context, msg *nats.Msg) error {
	var req struct{ PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	return h.watcherSvc.Remove(ctx, req.PathParams["incidentId"], req.PathParams["userId"])
}

func (h *Handler) handleWatcherList(ctx context.Context, msg *nats.Msg) error {
	var req struct{ PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	watchers, err := h.watcherSvc.List(ctx, req.PathParams["incidentId"])
	if err != nil { return err }
	return response.Reply(msg, watchers)
}

func (h *Handler) handleTaskCreate(ctx context.Context, msg *nats.Msg) error {
	var req struct{ Body json.RawMessage `json:"body"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	var task domain.Task
	if err := json.Unmarshal(req.Body, &task); err != nil { return fmt.Errorf("unmarshal body: %w", err) }
	result, err := h.taskSvc.Create(ctx, &task)
	if err != nil { return err }
	return response.ReplyCreated(msg, result)
}

func (h *Handler) handleTaskUpdate(ctx context.Context, msg *nats.Msg) error {
	var req struct { Body json.RawMessage `json:"body"`; PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	var updates map[string]interface{}
	if err := json.Unmarshal(req.Body, &updates); err != nil { return fmt.Errorf("unmarshal body: %w", err) }
	result, err := h.taskSvc.Update(ctx, req.PathParams["taskId"], updates)
	if err != nil { return err }
	return response.Reply(msg, result)
}

func (h *Handler) handleTaskDelete(ctx context.Context, msg *nats.Msg) error {
	var req struct{ PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	return h.taskSvc.Delete(ctx, req.PathParams["taskId"])
}

func (h *Handler) handleTaskTransition(ctx context.Context, msg *nats.Msg) error {
	var req struct { Body json.RawMessage `json:"body"`; PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	var body struct{ Status string `json:"status"` }
	if err := json.Unmarshal(req.Body, &body); err != nil { return fmt.Errorf("unmarshal body: %w", err) }
	result, err := h.taskSvc.Transition(ctx, req.PathParams["taskId"], domain.TaskStatus(body.Status))
	if err != nil { return err }
	return response.Reply(msg, result)
}

func (h *Handler) handleTaskList(ctx context.Context, msg *nats.Msg) error {
	var req struct{ PathParams map[string]string `json:"path_params"`; QueryParams map[string]string `json:"query_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil { return fmt.Errorf("unmarshal: %w", err) }
	var statusFilter *domain.TaskStatus
	if s := req.QueryParams["status"]; s != "" {
		st := domain.TaskStatus(s)
		statusFilter = &st
	}
	tasks, err := h.taskSvc.List(ctx, req.PathParams["incidentId"], statusFilter)
	if err != nil { return err }
	return response.Reply(msg, tasks)
}
