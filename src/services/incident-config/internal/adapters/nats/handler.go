// Package nats implements NATS request handlers for incident-config.
// [traces-to: US-INC-02.1.01, US-INC-03.1.01]
package nats

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"

	"github.com/motadata/platform/pkg/middleware"
	"github.com/motadata/platform/pkg/response"
	"github.com/motadata/platform/services/incident-config/internal/application"
	"github.com/motadata/platform/services/incident-config/internal/domain"
)

// Handler registers NATS request handlers for incident-config operations.
type Handler struct {
	categorySvc    *application.CategoryService
	customFieldSvc *application.CustomFieldService
}

// NewHandler creates a new NATS handler.
func NewHandler(categorySvc *application.CategoryService, customFieldSvc *application.CustomFieldService) *Handler {
	return &Handler{categorySvc: categorySvc, customFieldSvc: customFieldSvc}
}

// RegisterSubscriptions registers all NATS queue subscriptions.
func (h *Handler) RegisterSubscriptions(nc *nats.Conn) error {
	handlers := map[string]middleware.HandlerFunc{
		// Category operations
		"tenant.*.incident-config.category.request.create":  h.handleCategoryCreate,
		"tenant.*.incident-config.category.request.update":  h.handleCategoryUpdate,
		"tenant.*.incident-config.category.request.archive": h.handleCategoryArchive,
		"tenant.*.incident-config.category.request.tree":    h.handleCategoryTree,
		"tenant.*.incident-config.category.request.list":    h.handleCategoryList,
		"tenant.*.incident-config.category.request.reorder": h.handleCategoryReorder,
		// Custom field operations
		"tenant.*.incident-config.custom-field.request.create":     h.handleFieldCreate,
		"tenant.*.incident-config.custom-field.request.update":     h.handleFieldUpdate,
		"tenant.*.incident-config.custom-field.request.deactivate": h.handleFieldDeactivate,
		"tenant.*.incident-config.custom-field.request.list":       h.handleFieldList,
		"tenant.*.incident-config.custom-field.request.reorder":    h.handleFieldReorder,
		"tenant.*.incident-config.custom-field.request.dropdown":   h.handleFieldDropdown,
		// Setting operations
		"tenant.*.incident-config.setting.request.get":    h.handleSettingGet,
		"tenant.*.incident-config.setting.request.update": h.handleSettingUpdate,
	}

	for subject, handler := range handlers {
		queueGroup := "incident-config-" + subject
		wrapped := middleware.Chain(handler, middleware.OTel("incident-config"), middleware.Tenant(), middleware.Auth())
		if _, err := nc.QueueSubscribe(subject, queueGroup, wrapped); err != nil {
			return fmt.Errorf("subscribe %s: %w", subject, err)
		}
	}
	return nil
}

func (h *Handler) handleCategoryCreate(ctx context.Context, msg *nats.Msg) error {
	var req struct{ Body json.RawMessage `json:"body"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	var node domain.CategoryNode
	if err := json.Unmarshal(req.Body, &node); err != nil {
		return fmt.Errorf("unmarshal body: %w", err)
	}
	result, err := h.categorySvc.Create(ctx, &node)
	if err != nil {
		return err
	}
	return response.ReplyCreated(msg, result)
}

func (h *Handler) handleCategoryUpdate(ctx context.Context, msg *nats.Msg) error {
	var req struct {
		Body       json.RawMessage   `json:"body"`
		PathParams map[string]string `json:"path_params"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	var body struct{ Name string `json:"name"` }
	if err := json.Unmarshal(req.Body, &body); err != nil {
		return fmt.Errorf("unmarshal body: %w", err)
	}
	result, err := h.categorySvc.Update(ctx, req.PathParams["categoryId"], body.Name)
	if err != nil {
		return err
	}
	return response.Reply(msg, result)
}

func (h *Handler) handleCategoryArchive(ctx context.Context, msg *nats.Msg) error {
	var req struct{ PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	if err := h.categorySvc.Archive(ctx, req.PathParams["categoryId"]); err != nil {
		return err
	}
	return response.ReplyNoContent(msg)
}

func (h *Handler) handleCategoryTree(ctx context.Context, msg *nats.Msg) error {
	var req struct{ QueryParams map[string]string `json:"query_params"` }
	_ = json.Unmarshal(msg.Data, &req)
	tree, err := h.categorySvc.GetTree(ctx, req.QueryParams["root_id"])
	if err != nil {
		return err
	}
	return response.Reply(msg, tree)
}

func (h *Handler) handleCategoryList(ctx context.Context, msg *nats.Msg) error {
	result, err := h.categorySvc.List(ctx, nil)
	if err != nil {
		return err
	}
	return response.Reply(msg, result)
}

func (h *Handler) handleCategoryReorder(ctx context.Context, msg *nats.Msg) error {
	var req struct{ Body json.RawMessage `json:"body"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	var items []domain.ReorderItem
	if err := json.Unmarshal(req.Body, &items); err != nil {
		return fmt.Errorf("unmarshal body: %w", err)
	}
	if err := h.categorySvc.Reorder(ctx, items); err != nil {
		return err
	}
	return response.ReplyNoContent(msg)
}

func (h *Handler) handleFieldCreate(ctx context.Context, msg *nats.Msg) error {
	var req struct{ Body json.RawMessage `json:"body"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	var def domain.CustomFieldDefinition
	if err := json.Unmarshal(req.Body, &def); err != nil {
		return fmt.Errorf("unmarshal body: %w", err)
	}
	result, err := h.customFieldSvc.Create(ctx, &def)
	if err != nil {
		return err
	}
	return response.ReplyCreated(msg, result)
}

func (h *Handler) handleFieldUpdate(ctx context.Context, msg *nats.Msg) error {
	var req struct {
		Body       json.RawMessage   `json:"body"`
		PathParams map[string]string `json:"path_params"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	var updates map[string]interface{}
	if err := json.Unmarshal(req.Body, &updates); err != nil {
		return fmt.Errorf("unmarshal body: %w", err)
	}
	result, err := h.customFieldSvc.Update(ctx, req.PathParams["fieldId"], updates)
	if err != nil {
		return err
	}
	return response.Reply(msg, result)
}

func (h *Handler) handleFieldDeactivate(ctx context.Context, msg *nats.Msg) error {
	var req struct{ PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	if err := h.customFieldSvc.Deactivate(ctx, req.PathParams["fieldId"]); err != nil {
		return err
	}
	return response.ReplyNoContent(msg)
}

func (h *Handler) handleFieldList(ctx context.Context, msg *nats.Msg) error {
	defs, err := h.customFieldSvc.List(ctx)
	if err != nil {
		return err
	}
	return response.Reply(msg, defs)
}

func (h *Handler) handleFieldReorder(ctx context.Context, msg *nats.Msg) error {
	var req struct{ Body json.RawMessage `json:"body"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	var items []domain.ReorderItem
	if err := json.Unmarshal(req.Body, &items); err != nil {
		return fmt.Errorf("unmarshal body: %w", err)
	}
	if err := h.customFieldSvc.Reorder(ctx, items); err != nil {
		return err
	}
	return response.ReplyNoContent(msg)
}

func (h *Handler) handleFieldDropdown(ctx context.Context, msg *nats.Msg) error {
	var req struct {
		Body       json.RawMessage   `json:"body"`
		PathParams map[string]string `json:"path_params"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	var opts []domain.DropdownOption
	if err := json.Unmarshal(req.Body, &opts); err != nil {
		return fmt.Errorf("unmarshal body: %w", err)
	}
	if err := h.customFieldSvc.ManageDropdownOptions(ctx, req.PathParams["fieldId"], opts); err != nil {
		return err
	}
	return response.ReplyNoContent(msg)
}

func (h *Handler) handleSettingGet(ctx context.Context, msg *nats.Msg) error {
	var req struct{ PathParams map[string]string `json:"path_params"` }
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	setting, err := h.categorySvc.GetSetting(ctx, req.PathParams["key"])
	if err != nil {
		return err
	}
	return response.Reply(msg, setting)
}

func (h *Handler) handleSettingUpdate(ctx context.Context, msg *nats.Msg) error {
	var req struct {
		Body       json.RawMessage   `json:"body"`
		PathParams map[string]string `json:"path_params"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}
	var body struct{ Value string `json:"value"` }
	if err := json.Unmarshal(req.Body, &body); err != nil {
		return fmt.Errorf("unmarshal body: %w", err)
	}
	setting, err := h.categorySvc.UpdateSetting(ctx, req.PathParams["key"], body.Value)
	if err != nil {
		return err
	}
	return response.Reply(msg, setting)
}
