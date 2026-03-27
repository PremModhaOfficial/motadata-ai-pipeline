// Package nats implements NATS request handlers for incident-config-service.
// [traces-to: scaffold]
// [traces-to: US-INC-02.1.01]
// [traces-to: US-INC-02.1.02]
// [traces-to: US-INC-02.1.03]
// [traces-to: US-INC-02.1.04]
// [traces-to: US-INC-02.1.05]
// [traces-to: US-INC-02.1.06]
// [traces-to: US-INC-02.2.04]
// [traces-to: US-INC-03.1.01]
// [traces-to: US-INC-03.1.02]
// [traces-to: US-INC-03.1.03]
// [traces-to: US-INC-03.1.04]
// [traces-to: US-INC-03.1.05]
// [traces-to: US-INC-03.1.06]
// [traces-to: US-INC-03.2.01]
// [traces-to: US-INC-03.2.07]
// [traces-to: US-INC-03.3.01]
// [traces-to: US-INC-03.3.02]
package nats

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"

	sdkerrors "github.com/motadata/platform/pkg/sdk/errors"
	sdknats "github.com/motadata/platform/pkg/sdk/nats"
	"github.com/motadata/platform/pkg/sdk/response"
	"github.com/motadata/platform/services/incident-config/internal/application"
)

// Handler holds all NATS RPC handlers for incident-config-service.
type Handler struct {
	client     *sdknats.NATSClient
	categories *application.CategoryAppService
	fields     *application.CustomFieldAppService
	settings   *application.CategorySettingAppService
}

// NewHandler creates a new NATS Handler.
func NewHandler(
	client *sdknats.NATSClient,
	categories *application.CategoryAppService,
	fields *application.CustomFieldAppService,
	settings *application.CategorySettingAppService,
) *Handler {
	return &Handler{client: client, categories: categories, fields: fields, settings: settings}
}

// RegisterAll registers all NATS queue subscriptions for RPC handlers.
func (h *Handler) RegisterAll() error {
	subs := []struct {
		subject string
		queue   string
		handler nats.MsgHandler
	}{
		// Category handlers
		{"tenant.*.incident-config.category.request.create", "config-cat-create", h.handleCreateCategory},
		{"tenant.*.incident-config.category.request.get", "config-cat-get", h.handleGetCategory},
		{"tenant.*.incident-config.category.request.update", "config-cat-update", h.handleUpdateCategory},
		{"tenant.*.incident-config.category.request.delete", "config-cat-delete", h.handleDeleteCategory},
		{"tenant.*.incident-config.category.request.list", "config-cat-list", h.handleListCategories},
		{"tenant.*.incident-config.category.request.list-tree", "config-cat-tree", h.handleListCategoryTree},
		{"tenant.*.incident-config.category.request.move", "config-cat-move", h.handleMoveCategory},
		{"tenant.*.incident-config.category.request.deactivate", "config-cat-deactivate", h.handleDeactivateCategory},
		{"tenant.*.incident-config.category.request.reactivate", "config-cat-reactivate", h.handleReactivateCategory},
		// Custom field handlers
		{"tenant.*.incident-config.custom-field.request.create", "config-cf-create", h.handleCreateField},
		{"tenant.*.incident-config.custom-field.request.get", "config-cf-get", h.handleGetField},
		{"tenant.*.incident-config.custom-field.request.update", "config-cf-update", h.handleUpdateField},
		{"tenant.*.incident-config.custom-field.request.delete", "config-cf-delete", h.handleDeleteField},
		{"tenant.*.incident-config.custom-field.request.list", "config-cf-list", h.handleListFields},
		{"tenant.*.incident-config.custom-field.request.reorder", "config-cf-reorder", h.handleReorderFields},
		{"tenant.*.incident-config.custom-field.request.reactivate", "config-cf-reactivate", h.handleReactivateField},
		{"tenant.*.incident-config.custom-field.request.clear-settings", "config-cf-clear", h.handleClearFieldSettings},
		{"tenant.*.incident-config.custom-field.request.form-fields", "config-cf-form", h.handleGetFormFields},
		{"tenant.*.incident-config.custom-field.request.validate", "config-cf-validate", h.handleValidateFieldValues},
		// Dropdown option handlers
		{"tenant.*.incident-config.dropdown-option.request.create", "config-do-create", h.handleCreateOption},
		{"tenant.*.incident-config.dropdown-option.request.list", "config-do-list", h.handleListOptions},
		{"tenant.*.incident-config.dropdown-option.request.update", "config-do-update", h.handleUpdateOption},
		{"tenant.*.incident-config.dropdown-option.request.delete", "config-do-delete", h.handleDeleteOption},
		// Category setting handlers
		{"tenant.*.incident-config.category-setting.request.get", "config-cs-get", h.handleGetSetting},
		{"tenant.*.incident-config.category-setting.request.update", "config-cs-update", h.handleUpdateSetting},
	}

	for _, s := range subs {
		if _, err := h.client.QueueSubscribeRequest(s.subject, s.queue, s.handler); err != nil {
			return err
		}
	}
	return nil
}

// extractTenantAndSchema extracts tenant ID from the NATS subject and builds a schema name.
func extractTenantAndSchema(msg *nats.Msg) (tenantID, schemaName string, err error) {
	tc, tcErr := sdknats.ExtractHeaders(msg)
	if tcErr != nil {
		parts := strings.Split(msg.Subject, ".")
		if len(parts) >= 2 {
			tenantID = parts[1]
		}
	} else {
		tenantID = tc.TenantID
		schemaName = tc.SchemaName
	}

	if tenantID == "" {
		return "", "", sdkerrors.New("MISSING_TENANT", "tenant ID is required", 400)
	}

	if schemaName == "" {
		clean := strings.ReplaceAll(tenantID, "-", "")
		if len(clean) < 8 {
			return "", "", sdkerrors.New("INVALID_TENANT", "tenant ID too short for schema derivation", 400)
		}
		schemaName = "t_" + clean[:8]
	}

	return tenantID, schemaName, nil
}

func idFromBody(data []byte) (uuid.UUID, error) {
	var body struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(data, &body); err != nil {
		return uuid.Nil, err
	}
	return uuid.Parse(body.ID)
}

type versionedIDBody struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
}

func idVersionFromBody(data []byte) (uuid.UUID, int, error) {
	var body versionedIDBody
	if err := json.Unmarshal(data, &body); err != nil {
		return uuid.Nil, 0, err
	}
	id, err := uuid.Parse(body.ID)
	if err != nil {
		return uuid.Nil, 0, err
	}
	return id, body.Version, nil
}

func respondError(msg *nats.Msg, err error) {
	if respondErr := msg.Respond(response.FailFromError(err)); respondErr != nil {
		slog.Error("failed to respond with error", "error", respondErr)
	}
}

func respondOK(msg *nats.Msg, data any) {
	if err := msg.Respond(response.OK(data)); err != nil {
		slog.Error("failed to respond with success", "error", err)
	}
}

func respondRaw(msg *nats.Msg, data json.RawMessage) {
	env := struct {
		Success bool            `json:"success"`
		Data    json.RawMessage `json:"data"`
	}{Success: true, Data: data}

	b, err := json.Marshal(env)
	if err != nil {
		respondError(msg, err)
		return
	}
	if err := msg.Respond(b); err != nil {
		slog.Error("failed to respond with raw data", "error", err)
	}
}

func respondBytes(msg *nats.Msg, data []byte) {
	env := struct {
		Success bool            `json:"success"`
		Data    json.RawMessage `json:"data"`
	}{Success: true, Data: json.RawMessage(data)}

	b, err := json.Marshal(env)
	if err != nil {
		respondError(msg, err)
		return
	}
	if err := msg.Respond(b); err != nil {
		slog.Error("failed to respond with bytes", "error", err)
	}
}

func respondSuccess(msg *nats.Msg) {
	env := struct {
		Success bool   `json:"success"`
		Data    string `json:"data"`
	}{Success: true, Data: "ok"}
	b, _ := json.Marshal(env)
	if err := msg.Respond(b); err != nil {
		slog.Error("failed to respond success", "error", err)
	}
}

// --- Category Handlers ---

func (h *Handler) handleCreateCategory(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	result, err := h.categories.Create(context.Background(), schema, tenantID, msg.Data)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondRaw(msg, result)
}

func (h *Handler) handleGetCategory(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	id, err := idFromBody(msg.Data)
	if err != nil {
		respondError(msg, sdkerrors.New("INVALID_ID", "invalid category id", 400))
		return
	}
	cat, err := h.categories.Get(context.Background(), schema, id)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondOK(msg, cat)
}

// handleUpdateCategory handles rename and edit operations.
// [traces-to: US-INC-02.1.02]
func (h *Handler) handleUpdateCategory(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	id, err := idFromBody(msg.Data)
	if err != nil {
		respondError(msg, sdkerrors.New("INVALID_ID", "invalid category id", 400))
		return
	}
	result, err := h.categories.Update(context.Background(), schema, tenantID, id, msg.Data)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondRaw(msg, result)
}

// handleDeleteCategory soft-deletes a category.
func (h *Handler) handleDeleteCategory(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	id, version, err := idVersionFromBody(msg.Data)
	if err != nil {
		respondError(msg, sdkerrors.New("INVALID_ID", "invalid category id", 400))
		return
	}
	if err := h.categories.Delete(context.Background(), schema, id, version); err != nil {
		respondError(msg, err)
		return
	}
	respondSuccess(msg)
}

// handleListCategories returns paginated category list.
func (h *Handler) handleListCategories(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	data, err := h.categories.List(context.Background(), schema, msg.Data)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondBytes(msg, data)
}

// handleListCategoryTree returns category tree.
// [traces-to: US-INC-02.1.05]
func (h *Handler) handleListCategoryTree(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	result, err := h.categories.ListTree(context.Background(), schema)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondRaw(msg, result)
}

// handleMoveCategory moves a category to a new parent.
// [traces-to: US-INC-02.1.04]
func (h *Handler) handleMoveCategory(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	id, err := idFromBody(msg.Data)
	if err != nil {
		respondError(msg, sdkerrors.New("INVALID_ID", "invalid category id", 400))
		return
	}
	if err := h.categories.Move(context.Background(), schema, tenantID, id, msg.Data); err != nil {
		respondError(msg, err)
		return
	}
	respondSuccess(msg)
}

// handleDeactivateCategory archives a category.
// [traces-to: US-INC-02.1.03]
func (h *Handler) handleDeactivateCategory(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	id, version, err := idVersionFromBody(msg.Data)
	if err != nil {
		respondError(msg, sdkerrors.New("INVALID_ID", "invalid category id", 400))
		return
	}
	if err := h.categories.Deactivate(context.Background(), schema, tenantID, id, version); err != nil {
		respondError(msg, err)
		return
	}
	respondSuccess(msg)
}

// handleReactivateCategory un-archives a category.
// [traces-to: US-INC-02.1.06]
func (h *Handler) handleReactivateCategory(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	id, version, err := idVersionFromBody(msg.Data)
	if err != nil {
		respondError(msg, sdkerrors.New("INVALID_ID", "invalid category id", 400))
		return
	}
	if err := h.categories.Reactivate(context.Background(), schema, tenantID, id, version); err != nil {
		respondError(msg, err)
		return
	}
	respondSuccess(msg)
}

// --- Custom Field Handlers ---

func (h *Handler) handleCreateField(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	result, err := h.fields.CreateField(context.Background(), schema, tenantID, msg.Data)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondRaw(msg, result)
}

func (h *Handler) handleGetField(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	id, err := idFromBody(msg.Data)
	if err != nil {
		respondError(msg, sdkerrors.New("INVALID_ID", "invalid custom field id", 400))
		return
	}
	field, err := h.fields.GetField(context.Background(), schema, id)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondOK(msg, field)
}

// handleUpdateField handles custom field edit including behavior settings.
// [traces-to: US-INC-03.1.02]
// [traces-to: US-INC-03.2.01]
func (h *Handler) handleUpdateField(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	id, err := idFromBody(msg.Data)
	if err != nil {
		respondError(msg, sdkerrors.New("INVALID_ID", "invalid custom field id", 400))
		return
	}
	result, err := h.fields.UpdateField(context.Background(), schema, tenantID, id, msg.Data)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondRaw(msg, result)
}

// handleDeleteField soft-deletes a custom field.
// [traces-to: US-INC-03.1.03]
func (h *Handler) handleDeleteField(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	id, version, err := idVersionFromBody(msg.Data)
	if err != nil {
		respondError(msg, sdkerrors.New("INVALID_ID", "invalid custom field id", 400))
		return
	}
	if err := h.fields.DeleteField(context.Background(), schema, id, version); err != nil {
		respondError(msg, err)
		return
	}
	respondSuccess(msg)
}

// handleListFields returns paginated custom field list.
// [traces-to: US-INC-03.1.05]
func (h *Handler) handleListFields(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	data, err := h.fields.ListFields(context.Background(), schema, msg.Data)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondBytes(msg, data)
}

// handleReorderFields reorders custom fields.
func (h *Handler) handleReorderFields(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	var body struct {
		FieldIDs []string `json:"field_ids"`
	}
	if err := json.Unmarshal(msg.Data, &body); err != nil {
		respondError(msg, sdkerrors.New("INVALID_BODY", "invalid reorder body", 400))
		return
	}
	ids := make([]uuid.UUID, len(body.FieldIDs))
	for i, s := range body.FieldIDs {
		parsed, err := uuid.Parse(s)
		if err != nil {
			respondError(msg, sdkerrors.New("INVALID_ID", "invalid field id in list", 400))
			return
		}
		ids[i] = parsed
	}
	if err := h.fields.ReorderFields(context.Background(), schema, ids); err != nil {
		respondError(msg, err)
		return
	}
	respondSuccess(msg)
}

// handleReactivateField restores a soft-deleted custom field.
// [traces-to: US-INC-03.1.06]
func (h *Handler) handleReactivateField(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	id, version, err := idVersionFromBody(msg.Data)
	if err != nil {
		respondError(msg, sdkerrors.New("INVALID_ID", "invalid custom field id", 400))
		return
	}
	if err := h.fields.ReactivateField(context.Background(), schema, id, version); err != nil {
		respondError(msg, err)
		return
	}
	respondSuccess(msg)
}

// handleClearFieldSettings resets a field's behavior settings.
// [traces-to: US-INC-03.2.07]
func (h *Handler) handleClearFieldSettings(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	id, version, err := idVersionFromBody(msg.Data)
	if err != nil {
		respondError(msg, sdkerrors.New("INVALID_ID", "invalid custom field id", 400))
		return
	}
	result, err := h.fields.ClearFieldSettings(context.Background(), schema, tenantID, id, version)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondRaw(msg, result)
}

// handleGetFormFields returns fields configured for a form context.
// [traces-to: US-INC-03.3.01]
func (h *Handler) handleGetFormFields(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	var body struct {
		FormContext string `json:"form_context"`
	}
	if err := json.Unmarshal(msg.Data, &body); err != nil {
		respondError(msg, sdkerrors.New("INVALID_BODY", "invalid form fields body", 400))
		return
	}
	result, err := h.fields.GetFieldsForFormContext(context.Background(), schema, body.FormContext)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondRaw(msg, result)
}

// handleValidateFieldValues validates field values.
// [traces-to: US-INC-03.3.02]
func (h *Handler) handleValidateFieldValues(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	result, err := h.fields.ValidateFieldValues(context.Background(), schema, msg.Data)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondRaw(msg, result)
}

// --- Dropdown Option Handlers ---

func (h *Handler) handleCreateOption(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	result, err := h.fields.CreateOption(context.Background(), schema, msg.Data)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondRaw(msg, result)
}

func (h *Handler) handleListOptions(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	var body struct {
		FieldID string `json:"field_id"`
	}
	if err := json.Unmarshal(msg.Data, &body); err != nil {
		respondError(msg, sdkerrors.New("INVALID_BODY", "invalid list options body", 400))
		return
	}
	fieldID, err := uuid.Parse(body.FieldID)
	if err != nil {
		respondError(msg, sdkerrors.New("INVALID_ID", "invalid field_id", 400))
		return
	}
	data, err := h.fields.ListOptions(context.Background(), schema, fieldID, msg.Data)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondBytes(msg, data)
}

func (h *Handler) handleUpdateOption(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	id, err := idFromBody(msg.Data)
	if err != nil {
		respondError(msg, sdkerrors.New("INVALID_ID", "invalid dropdown option id", 400))
		return
	}
	result, err := h.fields.UpdateOption(context.Background(), schema, id, msg.Data)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondRaw(msg, result)
}

func (h *Handler) handleDeleteOption(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	id, version, err := idVersionFromBody(msg.Data)
	if err != nil {
		respondError(msg, sdkerrors.New("INVALID_ID", "invalid dropdown option id", 400))
		return
	}
	if err := h.fields.DeleteOption(context.Background(), schema, id, version); err != nil {
		respondError(msg, err)
		return
	}
	respondSuccess(msg)
}

// --- Category Setting Handlers ---

func (h *Handler) handleGetSetting(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	setting, err := h.settings.Get(context.Background(), schema)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondOK(msg, setting)
}

func (h *Handler) handleUpdateSetting(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondError(msg, err)
		return
	}
	result, err := h.settings.Update(context.Background(), schema, msg.Data)
	if err != nil {
		respondError(msg, err)
		return
	}
	respondRaw(msg, result)
}
