// Package nats provides NATS request handler registration for the incident service.
// [traces-to: US-INC-01.1.01, US-INC-01.1.02, US-INC-01.1.03, US-INC-01.1.04]
// [traces-to: US-INC-02.1.01, US-INC-02.1.02, US-INC-02.1.03, US-INC-02.1.04]
// [traces-to: US-INC-02.2.01, US-INC-02.2.02, US-INC-02.2.03, US-INC-02.2.05]
// [traces-to: US-INC-03.1.05, US-INC-03.1.06]
// [traces-to: US-INC-04.1.01, US-INC-04.1.02, US-INC-04.1.03, US-INC-04.1.04]
// [traces-to: US-INC-04.2.01, US-INC-04.2.02, US-INC-04.2.03, US-INC-04.2.04]
// [traces-to: US-INC-04.3.01, US-INC-04.3.02, US-INC-04.3.03]
// [traces-to: US-INC-04.4.01, US-INC-04.4.02, US-INC-04.4.03, US-INC-04.4.04]
// [traces-to: US-INC-01.5.01, US-INC-01.5.04, US-INC-01.5.05]
// [traces-to: US-INC-01.3.01, US-INC-01.3.02, US-INC-01.3.03, US-INC-01.3.04]
// [traces-to: US-INC-01.3.05, US-INC-01.3.06, US-INC-01.3.07, US-INC-01.3.08]
package nats

import (
	"context"

	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/middleware"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-service/internal/application"
)

// Handler holds references to application services for the incident service.
type Handler struct {
	incidentSvc *application.IncidentService
	categorySvc *application.CategoryService
	fieldSvc    *application.CustomFieldService
	auditSvc    *application.AuditService
	collabSvc   *application.CollaborationService
	taskSvc     *application.TaskService
	linkSvc     *application.LinkService
	viewSvc     *application.IncidentViewService
	presetSvc   *application.FilterPresetService
}

// NewHandler creates a new NATS request handler.
func NewHandler(
	incidentSvc *application.IncidentService,
	categorySvc *application.CategoryService,
	fieldSvc *application.CustomFieldService,
	auditSvc *application.AuditService,
	collabSvc *application.CollaborationService,
	taskSvc *application.TaskService,
	linkSvc *application.LinkService,
	viewSvc *application.IncidentViewService,
	presetSvc *application.FilterPresetService,
) *Handler {
	return &Handler{
		incidentSvc: incidentSvc,
		categorySvc: categorySvc,
		fieldSvc:    fieldSvc,
		auditSvc:    auditSvc,
		collabSvc:   collabSvc,
		taskSvc:     taskSvc,
		linkSvc:     linkSvc,
		viewSvc:     viewSvc,
		presetSvc:   presetSvc,
	}
}

// RegisterAll registers all NATS request handlers via QueueSubscribe.
func (h *Handler) RegisterAll(nc *natspkg.Client, mw ...natspkg.MiddlewareFunc) error {
	subs := []struct {
		subject string
		queue   string
		handler natspkg.HandlerFunc
	}{
		// Incident CRUD
		{"tenant.*.incident.incident.request.create", "incident-create", h.handleIncidentCreate},
		{"tenant.*.incident.incident.request.get", "incident-get", h.handleIncidentGet},
		{"tenant.*.incident.incident.request.update", "incident-update", h.handleIncidentUpdate},
		{"tenant.*.incident.incident.request.list", "incident-list", h.handleIncidentList},
		{"tenant.*.incident.incident.request.assign", "incident-assign", h.handleIncidentAssign},
		{"tenant.*.incident.incident.request.transition", "incident-transition", h.handleIncidentTransition},
		// Category
		{"tenant.*.incident.category.request.create", "incident-cat-create", h.handleCategoryCreate},
		{"tenant.*.incident.category.request.get", "incident-cat-get", h.handleCategoryGet},
		{"tenant.*.incident.category.request.update", "incident-cat-update", h.handleCategoryUpdate},
		{"tenant.*.incident.category.request.delete", "incident-cat-delete", h.handleCategoryDelete},
		{"tenant.*.incident.category.request.tree", "incident-cat-tree", h.handleCategoryTree},
		{"tenant.*.incident.category.request.list", "incident-cat-list", h.handleCategoryList},
		// Custom field
		{"tenant.*.incident.customfield.request.create", "incident-cf-create", h.handleFieldCreate},
		{"tenant.*.incident.customfield.request.get", "incident-cf-get", h.handleFieldGet},
		{"tenant.*.incident.customfield.request.update", "incident-cf-update", h.handleFieldUpdate},
		{"tenant.*.incident.customfield.request.delete", "incident-cf-delete", h.handleFieldDelete},
		{"tenant.*.incident.customfield.request.list", "incident-cf-list", h.handleFieldList},
		// Audit
		{"tenant.*.incident.audit.request.list", "incident-audit-list", h.handleAuditList},
		// Conversation
		{"tenant.*.incident.conversation.request.add", "incident-conv-add", h.handleConversationAdd},
		{"tenant.*.incident.conversation.request.edit", "incident-conv-edit", h.handleConversationEdit},
		{"tenant.*.incident.conversation.request.delete", "incident-conv-delete", h.handleConversationDelete},
		{"tenant.*.incident.conversation.request.list", "incident-conv-list", h.handleConversationList},
		// Worklog
		{"tenant.*.incident.worklog.request.add", "incident-wl-add", h.handleWorklogAdd},
		{"tenant.*.incident.worklog.request.edit", "incident-wl-edit", h.handleWorklogEdit},
		{"tenant.*.incident.worklog.request.delete", "incident-wl-delete", h.handleWorklogDelete},
		{"tenant.*.incident.worklog.request.list", "incident-wl-list", h.handleWorklogList},
		// Watcher
		{"tenant.*.incident.watcher.request.add", "incident-watch-add", h.handleWatcherAdd},
		{"tenant.*.incident.watcher.request.remove", "incident-watch-rm", h.handleWatcherRemove},
		{"tenant.*.incident.watcher.request.list", "incident-watch-list", h.handleWatcherList},
		// Task
		{"tenant.*.incident.task.request.create", "incident-task-create", h.handleTaskCreate},
		{"tenant.*.incident.task.request.update", "incident-task-update", h.handleTaskUpdate},
		{"tenant.*.incident.task.request.delete", "incident-task-delete", h.handleTaskDelete},
		{"tenant.*.incident.task.request.transition", "incident-task-transition", h.handleTaskTransition},
		{"tenant.*.incident.task.request.list", "incident-task-list", h.handleTaskList},
		// Link
		{"tenant.*.incident.link.request.add", "incident-link-add", h.handleLinkAdd},
		{"tenant.*.incident.link.request.remove", "incident-link-rm", h.handleLinkRemove},
		{"tenant.*.incident.link.request.list", "incident-link-list", h.handleLinkList},
		// Batch 7: Views, filtering, presets
		{"tenant.*.incident.incident.request.list_advanced", "incident-list-adv", h.handleIncidentListAdvanced},
		{"tenant.*.incident.incident.request.kanban", "incident-kanban", h.handleIncidentKanban},
		{"tenant.*.incident.incident.request.search", "incident-search", h.handleIncidentSearch},
		{"tenant.*.incident.incident.request.export", "incident-export", h.handleIncidentExport},
		{"tenant.*.incident.preset.request.save", "incident-preset-save", h.handlePresetSave},
		{"tenant.*.incident.preset.request.list", "incident-preset-list", h.handlePresetList},
		{"tenant.*.incident.preset.request.delete", "incident-preset-del", h.handlePresetDelete},
	}

	for _, s := range subs {
		handler := middleware.Chain(s.handler, mw...)
		if _, err := nc.QueueSubscribe(s.subject, s.queue, handler); err != nil {
			return err
		}
	}
	return nil
}

// extractTenantID gets the tenant ID from context.
func extractTenantID(ctx context.Context) string {
	tc, ok := tenant.FromContext(ctx)
	if ok && tc != nil {
		return tc.TenantID
	}
	return ""
}

// decodePayload decodes MsgPack request body into a map.
func decodePayload(msg *gonats.Msg) (map[string]interface{}, error) {
	if len(msg.Data) == 0 {
		return make(map[string]interface{}), nil
	}
	var data map[string]interface{}
	if err := msgpack.Unmarshal(msg.Data, &data); err != nil {
		return nil, err
	}
	return data, nil
}

// respondResult sends a raw byte result or error.
func respondResult(msg *gonats.Msg, result []byte, err error) {
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// respondErr sends a MsgPack-encoded error response.
func respondErr(msg *gonats.Msg, err error) {
	natspkg.RespondError(msg, &natspkg.NATSError{
		Code:    "ERROR",
		Message: err.Error(),
	})
}
