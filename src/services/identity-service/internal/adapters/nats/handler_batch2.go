// Package nats provides NATS handler extensions for Batch 2 identity stories.
// [traces-to: US-FND-01.2.01, US-FND-01.2.02, US-FND-02.2.01, US-FND-02.2.02]
// [traces-to: US-FND-02.2.03, US-FND-02.2.04, US-FND-02.3.01, US-FND-02.3.02]
// [traces-to: US-FND-03.1.01, US-FND-03.1.02, US-FND-03.1.03]
// [traces-to: US-FND-07.1.01, US-FND-07.2.01]
package nats

import (
	"context"

	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/middleware"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/identity-service/internal/application"
)

// Batch2Handler holds application services for Batch 2 stories.
type Batch2Handler struct {
	extRoleSvc    *application.ExtendedRoleService
	userRoleSvc   *application.UserRoleService
	directorySvc  *application.UserDirectoryService
	logger        interface{ Debug(msg string, args ...any) }
}

// NewBatch2Handler creates a Batch 2 handler.
func NewBatch2Handler(
	extRoleSvc *application.ExtendedRoleService,
	userRoleSvc *application.UserRoleService,
	directorySvc *application.UserDirectoryService,
) *Batch2Handler {
	return &Batch2Handler{
		extRoleSvc:   extRoleSvc,
		userRoleSvc:  userRoleSvc,
		directorySvc: directorySvc,
	}
}

// RegisterBatch2Handlers registers Batch 2 NATS handlers with middleware chain.
func (h *Batch2Handler) RegisterBatch2Handlers(nc *natspkg.Client, mw ...natspkg.MiddlewareFunc) error {
	subs := []struct {
		subject string
		queue   string
		handler natspkg.HandlerFunc
	}{
		// User Role Assignment
		{"tenant.*.identity.userrole.request.assign", "identity-userrole-assign", h.handleAssignRoles},
		{"tenant.*.identity.userrole.request.remove", "identity-userrole-remove", h.handleRemoveRoles},
		{"tenant.*.identity.userrole.request.list", "identity-userrole-list", h.handleListUserRoles},
		// Extended Role operations
		{"tenant.*.identity.role.request.create_custom", "identity-role-create-custom", h.handleCreateCustomRole},
		{"tenant.*.identity.role.request.delete", "identity-role-delete", h.handleDeleteRole},
		{"tenant.*.identity.role.request.update_permissions", "identity-role-update-perms", h.handleUpdateRolePermissions},
		{"tenant.*.identity.role.request.resolve_effective", "identity-role-resolve-effective", h.handleResolveEffective},
		{"tenant.*.identity.role.request.list_with_count", "identity-role-list-count", h.handleListRolesWithCount},
		// User Directory
		{"tenant.*.identity.directory.request.list", "identity-dir-list", h.handleDirectoryList},
		{"tenant.*.identity.directory.request.export", "identity-dir-export", h.handleDirectoryExport},
	}

	for _, s := range subs {
		handler := middleware.Chain(s.handler, mw...)
		if _, err := nc.QueueSubscribe(s.subject, s.queue, handler); err != nil {
			return err
		}
	}
	return nil
}

// handleAssignRoles handles user-role assignment requests.
// [traces-to: US-FND-02.2.01]
func (h *Batch2Handler) handleAssignRoles(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		UserID  string   `msgpack:"user_id"`
		RoleIDs []string `msgpack:"role_ids"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	if err := h.userRoleSvc.AssignRoles(ctx, tenantID, req.UserID, req.RoleIDs); err != nil {
		respondAppError(msg, err)
		return
	}
	natspkg.RespondSuccess(msg, map[string]bool{"success": true})
}

// handleRemoveRoles handles user-role removal requests.
// [traces-to: US-FND-02.2.02]
func (h *Batch2Handler) handleRemoveRoles(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		UserID  string   `msgpack:"user_id"`
		RoleIDs []string `msgpack:"role_ids"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	if err := h.userRoleSvc.RemoveRoles(ctx, tenantID, req.UserID, req.RoleIDs); err != nil {
		respondAppError(msg, err)
		return
	}
	natspkg.RespondSuccess(msg, map[string]bool{"success": true})
}

// handleListUserRoles lists roles for a user.
// [traces-to: US-FND-02.2.01]
func (h *Batch2Handler) handleListUserRoles(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		UserID string `msgpack:"user_id"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	result, err := h.userRoleSvc.ListUserRoles(ctx, tenantID, req.UserID)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleCreateCustomRole creates a custom role.
// [traces-to: US-FND-03.1.01]
func (h *Batch2Handler) handleCreateCustomRole(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var data map[string]interface{}
	if err := msgpack.Unmarshal(msg.Data, &data); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	result, err := h.extRoleSvc.CreateCustomRole(ctx, tenantID, data)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleDeleteRole deletes a custom role.
// [traces-to: US-FND-03.1.03]
func (h *Batch2Handler) handleDeleteRole(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		RoleID string `msgpack:"role_id"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	if err := h.extRoleSvc.DeleteRole(ctx, tenantID, req.RoleID); err != nil {
		respondAppError(msg, err)
		return
	}
	natspkg.RespondSuccess(msg, map[string]bool{"success": true})
}

// handleUpdateRolePermissions updates role permissions.
// [traces-to: US-FND-03.1.02]
func (h *Batch2Handler) handleUpdateRolePermissions(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		RoleID  string   `msgpack:"role_id"`
		PermIDs []string `msgpack:"permission_ids"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	if err := h.extRoleSvc.UpdateRolePermissions(ctx, tenantID, req.RoleID, req.PermIDs); err != nil {
		respondAppError(msg, err)
		return
	}
	natspkg.RespondSuccess(msg, map[string]bool{"success": true})
}

// handleResolveEffective resolves effective permissions for a user.
// [traces-to: US-FND-03.1.04]
func (h *Batch2Handler) handleResolveEffective(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		UserID string `msgpack:"user_id"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	result, err := h.extRoleSvc.ResolveEffectivePermissions(ctx, tenantID, req.UserID)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleListRolesWithCount lists roles with user count.
// [traces-to: US-FND-03.1.05]
func (h *Batch2Handler) handleListRolesWithCount(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		Page     int `msgpack:"page"`
		PageSize int `msgpack:"page_size"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		req.Page = 1
		req.PageSize = 20
	}
	result, err := h.extRoleSvc.ListRolesWithUserCount(ctx, tenantID, req.Page, req.PageSize)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleDirectoryList lists users with filtering.
// [traces-to: US-FND-02.3.01, US-FND-02.3.02]
func (h *Batch2Handler) handleDirectoryList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		Filters  map[string]interface{} `msgpack:"filters"`
		Page     int                    `msgpack:"page"`
		PageSize int                    `msgpack:"page_size"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	result, err := h.directorySvc.ListUsersWithFilters(ctx, tenantID, req.Filters, req.Page, req.PageSize)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleDirectoryExport exports user directory.
// [traces-to: US-FND-02.3.03]
func (h *Batch2Handler) handleDirectoryExport(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		Filters map[string]interface{} `msgpack:"filters"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		req.Filters = map[string]interface{}{}
	}
	result, err := h.directorySvc.ExportUsers(ctx, tenantID, req.Filters)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}
