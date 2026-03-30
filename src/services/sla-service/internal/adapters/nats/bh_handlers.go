// Package nats provides business hours NATS handlers.
// [traces-to: US-INC-05.0.01, US-INC-05.0.02, US-INC-05.0.03, US-INC-05.0.04]
// [traces-to: US-INC-05.0.05, US-INC-05.0.06]
package nats

import (
	"context"

	gonats "github.com/nats-io/nats.go"

	natspkg "github.com/motadata/platform/pkg/nats"
)

func (h *Handler) handleBHCreate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	result, err := h.bhSvc.Create(ctx, tenantID, data)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handleBHGet(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	scheduleID, _ := data["id"].(string)
	result, err := h.bhSvc.Get(ctx, tenantID, scheduleID)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handleBHUpdate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	scheduleID, _ := data["id"].(string)
	version := toIntFromPayload(data["version"])
	delete(data, "id")
	delete(data, "version")

	result, err := h.bhSvc.Update(ctx, tenantID, scheduleID, data, version)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handleBHDelete(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	scheduleID, _ := data["id"].(string)
	if err := h.bhSvc.Delete(ctx, tenantID, scheduleID); err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, map[string]bool{"deleted": true})
}

func (h *Handler) handleBHList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, _ := decodePayload(msg)
	page := toIntFromPayload(data["page"])
	pageSize := toIntFromPayload(data["page_size"])
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	result, err := h.bhSvc.List(ctx, tenantID, page, pageSize)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handleHolidayCreate(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	scheduleID, _ := data["schedule_id"].(string)
	result, err := h.bhSvc.AddHoliday(ctx, tenantID, scheduleID, data)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
}

func (h *Handler) handleHolidayList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(msg, ctx)
	data, _ := decodePayload(msg)
	scheduleID, _ := data["schedule_id"].(string)
	page := toIntFromPayload(data["page"])
	pageSize := toIntFromPayload(data["page_size"])
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	result, err := h.bhSvc.ListHolidays(ctx, tenantID, scheduleID, page, pageSize)
	if err != nil {
		respondErr(msg, err)
		return
	}
	_ = natspkg.RespondSuccess(msg, result)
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
