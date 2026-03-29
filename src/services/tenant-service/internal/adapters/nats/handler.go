// Package nats provides NATS handler registration for the tenant service.
// [traces-to: US-FND-01.1.01, US-FND-01.1.02]
package nats

import (
	"context"
	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/middleware"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/tenant-service/internal/application"
)

// Handler holds references to tenant application services.
type Handler struct {
	tenantSvc *application.TenantService
}

// NewHandler creates a new NATS request handler.
func NewHandler(tenantSvc *application.TenantService) *Handler {
	return &Handler{tenantSvc: tenantSvc}
}

// RegisterAll registers all NATS request handlers.
func (h *Handler) RegisterAll(nc *natspkg.Client, mw ...natspkg.MiddlewareFunc) error {
	subs := []struct {
		subject string
		queue   string
		handler natspkg.HandlerFunc
	}{
		{"tenant.mgmt.tenant.tenant.request.provision", "tenant-provision", h.handleProvision},
		{"tenant.mgmt.tenant.tenant.request.get", "tenant-get", h.handleGet},
		{"tenant.mgmt.tenant.tenant.request.list", "tenant-list", h.handleList},
		{"tenant.mgmt.tenant.tenant.request.suspend", "tenant-suspend", h.handleSuspend},
	}
	for _, s := range subs {
		handler := middleware.Chain(s.handler, mw...)
		if _, err := nc.QueueSubscribe(s.subject, s.queue, handler); err != nil {
			return err
		}
	}
	return nil
}

// handleProvision creates a new tenant.
func (h *Handler) handleProvision(ctx context.Context, msg *gonats.Msg) {
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	result, err := h.tenantSvc.Provision(ctx, data)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

// handleGet retrieves a tenant by ID.
func (h *Handler) handleGet(ctx context.Context, msg *gonats.Msg) {
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	tenantID, _ := data["id"].(string)
	result, err := h.tenantSvc.Get(ctx, tenantID)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

// handleList returns paginated tenants.
func (h *Handler) handleList(ctx context.Context, msg *gonats.Msg) {
	data, _ := decodePayload(msg)
	page := toIntFromPayload(data["page"])
	pageSize := toIntFromPayload(data["page_size"])
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	result, err := h.tenantSvc.List(ctx, page, pageSize)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

// handleSuspend suspends a tenant.
func (h *Handler) handleSuspend(ctx context.Context, msg *gonats.Msg) {
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	tenantID, _ := data["id"].(string)
	if err := h.tenantSvc.Suspend(ctx, tenantID); err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, map[string]bool{"suspended": true})
}

func respondErr(msg *gonats.Msg, err error) {
	appErr, ok := err.(*errors.AppError)
	if !ok {
		appErr = errors.ErrInternal.WithCause(err)
	}
	natspkg.RespondError(msg, &natspkg.NATSError{Code: appErr.Code, Message: appErr.Message})
}

func decodePayload(msg *gonats.Msg) (map[string]interface{}, error) {
	var data map[string]interface{}
	if len(msg.Data) > 0 {
		if err := msgpack.Unmarshal(msg.Data, &data); err != nil {
			return nil, err
		}
	}
	if data == nil {
		data = make(map[string]interface{})
	}
	return data, nil
}

func toIntFromPayload(v interface{}) int {
	switch n := v.(type) {
	case int:
		return n
	case int8:
		return int(n)
	case int16:
		return int(n)
	case int32:
		return int(n)
	case int64:
		return int(n)
	case uint8:
		return int(n)
	case uint16:
		return int(n)
	case uint32:
		return int(n)
	case uint64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}
