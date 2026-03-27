// Package nats implements NATS request handlers for incident-collab-service.
// [traces-to: US-INC-04.1.01]
// [traces-to: US-INC-04.2.01]
// [traces-to: US-INC-04.3.01]
// [traces-to: US-INC-04.4.01]
package nats

import (
	"log/slog"
	"strings"

	"github.com/nats-io/nats.go"

	sdknats "github.com/motadata/platform/pkg/sdk/nats"
	"github.com/motadata/platform/pkg/sdk/response"
	"github.com/motadata/platform/services/incident-collab/internal/application"
)

// Handler holds all NATS RPC handlers for incident-collab-service.
type Handler struct {
	client        *sdknats.NATSClient
	conversations *application.ConversationAppService
	worklogs      *application.WorklogAppService
	watchlist     *application.WatchlistAppService
	tasks         *application.TaskAppService
}

// NewHandler creates a new NATS Handler.
func NewHandler(
	client *sdknats.NATSClient,
	conversations *application.ConversationAppService,
	worklogs *application.WorklogAppService,
	watchlist *application.WatchlistAppService,
	tasks *application.TaskAppService,
) *Handler {
	return &Handler{
		client:        client,
		conversations: conversations,
		worklogs:      worklogs,
		watchlist:     watchlist,
		tasks:         tasks,
	}
}

// RegisterAll registers all NATS queue subscriptions for RPC handlers.
func (h *Handler) RegisterAll() error {
	subs := []struct {
		subject string
		queue   string
		handler nats.MsgHandler
	}{
		// Conversation
		{"tenant.*.incident-collab.conversation.request.create", "collab-conv-create", h.handleCreateConversation},
		{"tenant.*.incident-collab.conversation.request.list", "collab-conv-list", h.handleListConversations},
		{"tenant.*.incident-collab.conversation.request.update", "collab-conv-update", h.handleUpdateConversation},
		{"tenant.*.incident-collab.conversation.request.delete", "collab-conv-delete", h.handleDeleteConversation},
		{"tenant.*.incident-collab.conversation.request.count", "collab-conv-count", h.handleCountConversations},
		{"tenant.*.incident-collab.conversation.request.toggle-visibility", "collab-conv-toggle-vis", h.handleToggleVisibility},
		// Worklog
		{"tenant.*.incident-collab.worklog.request.create", "collab-wl-create", h.handleCreateWorklog},
		{"tenant.*.incident-collab.worklog.request.list", "collab-wl-list", h.handleListWorklogs},
		{"tenant.*.incident-collab.worklog.request.update", "collab-wl-update", h.handleUpdateWorklog},
		{"tenant.*.incident-collab.worklog.request.delete", "collab-wl-delete", h.handleDeleteWorklog},
		{"tenant.*.incident-collab.worklog.request.total-time", "collab-wl-total", h.handleTotalTimeSpent},
		{"tenant.*.incident-collab.worklog.request.time-rollup", "collab-wl-rollup", h.handleTimeRollup},
		// Watchlist
		{"tenant.*.incident-collab.watchlist.request.add", "collab-watch-add", h.handleAddWatcher},
		{"tenant.*.incident-collab.watchlist.request.remove", "collab-watch-remove", h.handleRemoveWatcher},
		{"tenant.*.incident-collab.watchlist.request.list", "collab-watch-list", h.handleListWatchers},
		{"tenant.*.incident-collab.watchlist.request.exists", "collab-watch-exists", h.handleExistsWatcher},
		{"tenant.*.incident-collab.watchlist.request.bulk-add", "collab-watch-bulk", h.handleBulkAddWatchers},
		{"tenant.*.incident-collab.watchlist.request.notify", "collab-watch-notify", h.handleNotifyWatchers},
		// Task
		{"tenant.*.incident-collab.task.request.create", "collab-task-create", h.handleCreateTask},
		{"tenant.*.incident-collab.task.request.list", "collab-task-list", h.handleListTasks},
		{"tenant.*.incident-collab.task.request.update", "collab-task-update", h.handleUpdateTask},
		{"tenant.*.incident-collab.task.request.delete", "collab-task-delete", h.handleDeleteTask},
		{"tenant.*.incident-collab.task.request.transition", "collab-task-transition", h.handleTransitionTask},
		{"tenant.*.incident-collab.task.request.completion", "collab-task-completion", h.handleTaskCompletion},
	}

	for _, s := range subs {
		if _, err := h.client.QueueSubscribeRequest(s.subject, s.queue, s.handler); err != nil {
			return err
		}
	}
	return nil
}

// extractTenantAndSchema extracts tenant_id from NATS headers and derives schema name.
func extractTenantAndSchema(msg *nats.Msg) (tenantID, schemaName string, err error) {
	tc, err := sdknats.ExtractHeaders(msg)
	if err != nil {
		return "", "", err
	}
	tenantID = tc.TenantID
	schemaName = tc.SchemaName
	if schemaName == "" {
		parts := strings.SplitN(msg.Subject, ".", 3)
		if len(parts) >= 2 {
			schemaName = "t_" + parts[1]
		}
	}
	return tenantID, schemaName, nil
}

func respond(msg *nats.Msg, data []byte) {
	if err := msg.Respond(data); err != nil {
		slog.Error("failed to respond", "error", err)
	}
}

// respondFail is a helper that wraps error into the response envelope.
func respondFail(msg *nats.Msg, err error) {
	respond(msg, response.FailFromError(err))
}
