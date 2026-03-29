// Package nats provides NATS request handler registration for the identity service.
// [traces-to: US-FND-01.1.01, US-FND-01.1.04, US-FND-01.1.05, US-FND-01.1.06, US-FND-01.1.07]
package nats

import (
	"context"
	stderrors "errors"
	"log/slog"

	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/middleware"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/identity-service/internal/application"
	"github.com/motadata/platform/services/identity-service/internal/domain"
)

// Handler holds references to application services and registers NATS subscriptions.
type Handler struct {
	userSvc       *application.UserService
	authSvc       *application.AuthService
	roleSvc       *application.RoleService
	groupSvc      *application.GroupService
	locationSvc   *application.LocationService
	departmentSvc *application.DepartmentService
	accountSvc    *application.AccountService
	logger        *slog.Logger
}

// NewHandler creates a new NATS request handler.
func NewHandler(
	userSvc *application.UserService,
	authSvc *application.AuthService,
	roleSvc *application.RoleService,
	groupSvc *application.GroupService,
	locationSvc *application.LocationService,
	departmentSvc *application.DepartmentService,
	accountSvc *application.AccountService,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		userSvc:       userSvc,
		authSvc:       authSvc,
		roleSvc:       roleSvc,
		groupSvc:      groupSvc,
		locationSvc:   locationSvc,
		departmentSvc: departmentSvc,
		accountSvc:    accountSvc,
		logger:        logger,
	}
}

// RegisterAll registers all NATS request handlers via QueueSubscribe.
func (h *Handler) RegisterAll(nc *natspkg.Client, mw ...natspkg.MiddlewareFunc) error {
	subs := []struct {
		subject string
		queue   string
		handler natspkg.HandlerFunc
	}{
		// Auth
		{"tenant.*.identity.auth.request.login", "identity-auth-login", h.handleLogin},
		{"tenant.*.identity.auth.request.logout", "identity-auth-logout", h.handleLogout},
		{"tenant.*.identity.auth.request.validate_session", "identity-auth-validate", h.handleValidateSession},
		{"tenant.*.identity.auth.request.password_reset", "identity-auth-pwreset", h.handlePasswordReset},
		{"tenant.*.identity.auth.request.password_reset_confirm", "identity-auth-pwconfirm", h.handlePasswordResetConfirm},
		{"tenant.*.identity.auth.request.force_logout", "identity-auth-force-logout", h.handleForceLogout},
		{"tenant.*.identity.auth.request.view_profile", "identity-auth-profile", h.handleViewProfile},
		// User
		{"tenant.*.identity.user.request.create", "identity-user-create", h.handleCreateUser},
		{"tenant.*.identity.user.request.get", "identity-user-get", h.handleGetUser},
		{"tenant.*.identity.user.request.update", "identity-user-update", h.handleUpdateUser},
		{"tenant.*.identity.user.request.deactivate", "identity-user-deactivate", h.handleDeactivateUser},
		{"tenant.*.identity.user.request.reactivate", "identity-user-reactivate", h.handleReactivateUser},
		{"tenant.*.identity.user.request.list", "identity-user-list", h.handleListUsers},
		{"tenant.*.identity.user.request.search", "identity-user-search", h.handleSearchUsers},
		// Role
		{"tenant.*.identity.role.request.create", "identity-role-create", h.handleCreateRole},
		{"tenant.*.identity.role.request.get", "identity-role-get", h.handleGetRole},
		{"tenant.*.identity.role.request.update", "identity-role-update", h.handleUpdateRole},
		{"tenant.*.identity.role.request.list", "identity-role-list", h.handleListRoles},
		// Permission
		{"tenant.*.identity.permission.request.resolve", "identity-perm-resolve", h.handleResolvePermissions},
		// Group
		{"tenant.*.identity.group.request.create", "identity-group-create", h.handleCreateGroup},
		{"tenant.*.identity.group.request.get", "identity-group-get", h.handleGetGroup},
		{"tenant.*.identity.group.request.update", "identity-group-update", h.handleUpdateGroup},
		{"tenant.*.identity.group.request.delete", "identity-group-delete", h.handleDeleteGroup},
		{"tenant.*.identity.group.request.list", "identity-group-list", h.handleListGroups},
		// Location
		{"tenant.*.identity.location.request.create", "identity-loc-create", h.handleCreateLocation},
		{"tenant.*.identity.location.request.get", "identity-loc-get", h.handleGetLocation},
		{"tenant.*.identity.location.request.update", "identity-loc-update", h.handleUpdateLocation},
		{"tenant.*.identity.location.request.delete", "identity-loc-delete", h.handleDeleteLocation},
		{"tenant.*.identity.location.request.tree", "identity-loc-tree", h.handleLocationTree},
		// Department
		{"tenant.*.identity.department.request.create", "identity-dept-create", h.handleCreateDepartment},
		{"tenant.*.identity.department.request.get", "identity-dept-get", h.handleGetDepartment},
		{"tenant.*.identity.department.request.update", "identity-dept-update", h.handleUpdateDepartment},
		{"tenant.*.identity.department.request.delete", "identity-dept-delete", h.handleDeleteDepartment},
		{"tenant.*.identity.department.request.tree", "identity-dept-tree", h.handleDepartmentTree},
		// Account
		{"tenant.*.identity.account.request.get", "identity-acct-get", h.handleGetAccount},
		{"tenant.*.identity.account.request.update", "identity-acct-update", h.handleUpdateAccount},
	}

	for _, s := range subs {
		handler := middleware.Chain(s.handler, mw...)
		if _, err := nc.QueueSubscribe(s.subject, s.queue, handler); err != nil {
			return err
		}
	}
	return nil
}

// respondNotImplemented sends a standard not-implemented error response.
func respondNotImplemented(msg *gonats.Msg) {
	natspkg.RespondError(msg, &natspkg.NATSError{
		Code:    errors.ErrNotImplemented.Code,
		Message: errors.ErrNotImplemented.Message,
	})
}

// extractTenantID extracts the tenant ID from the NATS message context headers.
func extractTenantID(ctx context.Context, msg *gonats.Msg) string {
	if tc, ok := tenant.FromContext(ctx); ok {
		return tc.TenantID
	}
	tc, err := tenant.FromNATSMsg(msg)
	if err != nil {
		return ""
	}
	return tc.TenantID
}

// respondAppError maps a domain/application error to a NATS error response.
func respondAppError(msg *gonats.Msg, err error) {
	var appErr *errors.AppError
	if stderrors.As(err, &appErr) {
		natspkg.RespondError(msg, &natspkg.NATSError{
			Code:    appErr.Code,
			Message: appErr.Message,
		})
		return
	}
	natspkg.RespondError(msg, &natspkg.NATSError{
		Code:    errors.ErrInternal.Code,
		Message: err.Error(),
	})
}

// handleLogin handles authentication requests.
// [traces-to: US-FND-01.1.01]
func (h *Handler) handleLogin(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}

	var req domain.LoginRequest
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}

	result, err := h.authSvc.Login(ctx, tenantID, &req)
	if err != nil {
		respondAppError(msg, err)
		return
	}

	natspkg.RespondSuccess(msg, result)
}

// handleLogout handles session invalidation requests.
// [traces-to: US-FND-01.1.06]
func (h *Handler) handleLogout(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}

	var req struct {
		SessionID string `msgpack:"session_id"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}

	if err := h.authSvc.Logout(ctx, tenantID, req.SessionID); err != nil {
		respondAppError(msg, err)
		return
	}

	natspkg.RespondSuccess(msg, map[string]bool{"success": true})
}

// handleValidateSession handles session validation requests.
// [traces-to: US-FND-01.1.04]
func (h *Handler) handleValidateSession(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}

	var req struct {
		Token string `msgpack:"token"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}

	claims, err := h.authSvc.ValidateSession(ctx, tenantID, req.Token)
	if err != nil {
		respondAppError(msg, err)
		return
	}

	natspkg.RespondSuccess(msg, claims)
}

// handleForceLogout handles force-logout requests.
// [traces-to: US-FND-01.1.07]
func (h *Handler) handleForceLogout(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}

	tc, _ := tenant.FromContext(ctx)
	actorID := ""
	if tc != nil {
		actorID = tc.ActorID
	}

	var req struct {
		TargetUserID string `msgpack:"target_user_id"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}

	count, err := h.authSvc.ForceLogout(ctx, tenantID, actorID, req.TargetUserID)
	if err != nil {
		respondAppError(msg, err)
		return
	}

	natspkg.RespondSuccess(msg, map[string]interface{}{"sessions_revoked": count})
}

// handleViewProfile handles profile view requests.
// [traces-to: US-FND-01.1.07]
func (h *Handler) handleViewProfile(ctx context.Context, msg *gonats.Msg) {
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

	profile, err := h.authSvc.ViewProfile(ctx, tenantID, req.UserID)
	if err != nil {
		respondAppError(msg, err)
		return
	}

	natspkg.RespondSuccess(msg, profile)
}

// handlePasswordReset handles password reset initiation.
// [traces-to: US-FND-01.2.01]
func (h *Handler) handlePasswordReset(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}

	var req struct {
		Email string `msgpack:"email"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}

	if err := h.authSvc.RequestPasswordReset(ctx, tenantID, req.Email); err != nil {
		respondAppError(msg, err)
		return
	}

	natspkg.RespondSuccess(msg, map[string]bool{"success": true})
}

// handlePasswordResetConfirm handles password reset completion.
// [traces-to: US-FND-01.2.02]
func (h *Handler) handlePasswordResetConfirm(ctx context.Context, msg *gonats.Msg) {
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

	if err := h.authSvc.ConfirmPasswordReset(ctx, tenantID, data); err != nil {
		respondAppError(msg, err)
		return
	}

	natspkg.RespondSuccess(msg, map[string]bool{"success": true})
}

// handleCreateUser handles user creation requests.
// [traces-to: US-FND-02.1.01]
func (h *Handler) handleCreateUser(ctx context.Context, msg *gonats.Msg) {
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
	result, err := h.userSvc.CreateUser(ctx, tenantID, data)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleGetUser handles user retrieval requests.
// [traces-to: US-FND-02.1.03]
func (h *Handler) handleGetUser(ctx context.Context, msg *gonats.Msg) {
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
	result, err := h.userSvc.GetUser(ctx, tenantID, req.UserID)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleUpdateUser handles user update requests.
// [traces-to: US-FND-02.1.04]
func (h *Handler) handleUpdateUser(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		UserID string                 `msgpack:"user_id"`
		Data   map[string]interface{} `msgpack:"data"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	result, err := h.userSvc.UpdateUser(ctx, tenantID, req.UserID, req.Data)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleDeactivateUser handles user deactivation requests.
// [traces-to: US-FND-02.1.05]
func (h *Handler) handleDeactivateUser(ctx context.Context, msg *gonats.Msg) {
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
	result, err := h.userSvc.DeactivateUser(ctx, tenantID, req.UserID)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleReactivateUser handles user reactivation requests.
// [traces-to: US-FND-02.1.06]
func (h *Handler) handleReactivateUser(ctx context.Context, msg *gonats.Msg) {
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
	result, err := h.userSvc.ReactivateUser(ctx, tenantID, req.UserID)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleListUsers handles user listing requests.
// [traces-to: US-FND-02.1.03]
func (h *Handler) handleListUsers(ctx context.Context, msg *gonats.Msg) {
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
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}
	result, err := h.userSvc.ListUsers(ctx, tenantID, req.Page, req.PageSize)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleSearchUsers handles user search requests.
// [traces-to: US-FND-02.1.03]
func (h *Handler) handleSearchUsers(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		Query    string `msgpack:"query"`
		Page     int    `msgpack:"page"`
		PageSize int    `msgpack:"page_size"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}
	result, err := h.userSvc.SearchUsers(ctx, tenantID, req.Query, req.Page, req.PageSize)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleCreateRole handles role creation requests.
// [traces-to: US-FND-03.0.01]
func (h *Handler) handleCreateRole(ctx context.Context, msg *gonats.Msg) {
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
	result, err := h.roleSvc.CreateRole(ctx, tenantID, data)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleGetRole handles role retrieval requests.
// [traces-to: US-FND-03.0.01]
func (h *Handler) handleGetRole(ctx context.Context, msg *gonats.Msg) {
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
	result, err := h.roleSvc.GetRole(ctx, tenantID, req.RoleID)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleUpdateRole handles role update requests.
// [traces-to: US-FND-03.0.01]
func (h *Handler) handleUpdateRole(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		RoleID string                 `msgpack:"role_id"`
		Data   map[string]interface{} `msgpack:"data"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	result, err := h.roleSvc.UpdateRole(ctx, tenantID, req.RoleID, req.Data)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleListRoles handles role listing requests.
// [traces-to: US-FND-03.0.01]
func (h *Handler) handleListRoles(ctx context.Context, msg *gonats.Msg) {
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
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}
	result, err := h.roleSvc.ListRoles(ctx, tenantID, req.Page, req.PageSize)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleResolvePermissions handles permission resolution requests.
// [traces-to: US-FND-03.0.02]
func (h *Handler) handleResolvePermissions(ctx context.Context, msg *gonats.Msg) {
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
	result, err := h.roleSvc.ResolvePermissions(ctx, tenantID, req.UserID)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleCreateGroup handles group creation requests.
// [traces-to: US-FND-02.2.03]
func (h *Handler) handleCreateGroup(ctx context.Context, msg *gonats.Msg) {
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
	result, err := h.groupSvc.CreateGroup(ctx, tenantID, data)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleGetGroup handles group retrieval requests.
// [traces-to: US-FND-02.2.03]
func (h *Handler) handleGetGroup(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		GroupID string `msgpack:"group_id"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	result, err := h.groupSvc.GetGroup(ctx, tenantID, req.GroupID)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleUpdateGroup handles group update requests.
// [traces-to: US-FND-02.2.03]
func (h *Handler) handleUpdateGroup(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		GroupID string                 `msgpack:"group_id"`
		Data    map[string]interface{} `msgpack:"data"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	result, err := h.groupSvc.UpdateGroup(ctx, tenantID, req.GroupID, req.Data)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleDeleteGroup handles group deletion requests.
// [traces-to: US-FND-02.2.03]
func (h *Handler) handleDeleteGroup(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		GroupID string `msgpack:"group_id"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	if err := h.groupSvc.DeleteGroup(ctx, tenantID, req.GroupID); err != nil {
		respondAppError(msg, err)
		return
	}
	natspkg.RespondSuccess(msg, map[string]bool{"success": true})
}

// handleListGroups handles group listing requests.
// [traces-to: US-FND-02.2.03]
func (h *Handler) handleListGroups(ctx context.Context, msg *gonats.Msg) {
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
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}
	result, err := h.groupSvc.ListGroups(ctx, tenantID, req.Page, req.PageSize)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleCreateLocation handles location creation requests.
// [traces-to: US-FND-02.4.01]
func (h *Handler) handleCreateLocation(ctx context.Context, msg *gonats.Msg) {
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
	result, err := h.locationSvc.CreateLocation(ctx, tenantID, data)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleGetLocation handles location retrieval requests.
// [traces-to: US-FND-02.4.02]
func (h *Handler) handleGetLocation(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		LocationID string `msgpack:"location_id"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	result, err := h.locationSvc.GetLocation(ctx, tenantID, req.LocationID)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleUpdateLocation handles location update requests.
// [traces-to: US-FND-02.4.03]
func (h *Handler) handleUpdateLocation(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		LocationID string                 `msgpack:"location_id"`
		Data       map[string]interface{} `msgpack:"data"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	result, err := h.locationSvc.UpdateLocation(ctx, tenantID, req.LocationID, req.Data)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleDeleteLocation handles location deletion requests.
// [traces-to: US-FND-02.4.04]
func (h *Handler) handleDeleteLocation(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		LocationID string `msgpack:"location_id"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	if err := h.locationSvc.DeleteLocation(ctx, tenantID, req.LocationID); err != nil {
		respondAppError(msg, err)
		return
	}
	natspkg.RespondSuccess(msg, map[string]bool{"success": true})
}

// handleLocationTree handles location tree requests.
// [traces-to: US-FND-02.4.05]
func (h *Handler) handleLocationTree(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	result, err := h.locationSvc.Tree(ctx, tenantID)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleCreateDepartment handles department creation requests.
// [traces-to: US-FND-02.5.01]
func (h *Handler) handleCreateDepartment(ctx context.Context, msg *gonats.Msg) {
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
	result, err := h.departmentSvc.CreateDepartment(ctx, tenantID, data)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleGetDepartment handles department retrieval requests.
// [traces-to: US-FND-02.5.02]
func (h *Handler) handleGetDepartment(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		DepartmentID string `msgpack:"department_id"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	result, err := h.departmentSvc.GetDepartment(ctx, tenantID, req.DepartmentID)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleUpdateDepartment handles department update requests.
// [traces-to: US-FND-02.5.03]
func (h *Handler) handleUpdateDepartment(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		DepartmentID string                 `msgpack:"department_id"`
		Data         map[string]interface{} `msgpack:"data"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	result, err := h.departmentSvc.UpdateDepartment(ctx, tenantID, req.DepartmentID, req.Data)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleDeleteDepartment handles department deletion requests.
// [traces-to: US-FND-02.5.04]
func (h *Handler) handleDeleteDepartment(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	var req struct {
		DepartmentID string `msgpack:"department_id"`
	}
	if err := msgpack.Unmarshal(msg.Data, &req); err != nil {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "BAD_REQUEST", Message: "invalid request payload"})
		return
	}
	if err := h.departmentSvc.DeleteDepartment(ctx, tenantID, req.DepartmentID); err != nil {
		respondAppError(msg, err)
		return
	}
	natspkg.RespondSuccess(msg, map[string]bool{"success": true})
}

// handleDepartmentTree handles department tree requests.
// [traces-to: US-FND-02.5.05]
func (h *Handler) handleDepartmentTree(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	result, err := h.departmentSvc.Tree(ctx, tenantID)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleGetAccount handles account settings retrieval.
// [traces-to: US-FND-07.1.04, US-FND-07.2.04]
func (h *Handler) handleGetAccount(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		natspkg.RespondError(msg, &natspkg.NATSError{Code: "UNAUTHORIZED", Message: "tenant_id required"})
		return
	}
	result, err := h.accountSvc.GetSettings(ctx, tenantID)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}

// handleUpdateAccount handles account settings update.
// [traces-to: US-FND-07.1.01, US-FND-07.2.01]
func (h *Handler) handleUpdateAccount(ctx context.Context, msg *gonats.Msg) {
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
	result, err := h.accountSvc.UpdateSettings(ctx, tenantID, data)
	if err != nil {
		respondAppError(msg, err)
		return
	}
	_ = msg.Respond(result)
}
