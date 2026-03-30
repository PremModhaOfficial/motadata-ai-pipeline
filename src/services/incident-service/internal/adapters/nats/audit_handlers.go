// Package nats provides audit NATS request handlers.
// [traces-to: US-INC-03.1.05, US-INC-03.1.06]
// [traces-to: US-INC-01.4.01, US-INC-01.4.02, US-INC-01.4.03, US-INC-01.4.04, US-INC-01.4.05]
package nats

import (
	"context"

	gonats "github.com/nats-io/nats.go"

	"github.com/motadata/platform/pkg/errors"
)

// handleAuditList handles audit trail list requests.
func (h *Handler) handleAuditList(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx)
	data, err := decodePayload(msg)
	if err != nil {
		respondErr(msg, err)
		return
	}
	incidentID, _ := data["incident_id"].(string)
	if incidentID == "" {
		respondErr(msg, errors.ErrValidation.WithMessage("incident_id is required"))
		return
	}
	page := intFromMap(data, "page", 1)
	pageSize := intFromMap(data, "page_size", 20)

	filters := make(map[string]interface{})
	for _, key := range []string{"action", "actor_id", "field_name", "change_type"} {
		if v, ok := data[key]; ok {
			filters[key] = v
		}
	}

	result, err := h.auditSvc.ListByIncident(ctx, tenantID, incidentID, filters, page, pageSize)
	respondResult(msg, result, err)
}
