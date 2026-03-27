// Package nats provides watchlist NATS request handlers.
// [traces-to: US-INC-04.3.01]
// [traces-to: US-INC-04.3.02]
// [traces-to: US-INC-04.3.03]
// [traces-to: US-INC-04.3.04]
// [traces-to: US-INC-04.3.05]
// [traces-to: US-INC-04.3.06]
package nats

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"

	"github.com/motadata/platform/pkg/sdk/response"
)

func (h *Handler) handleAddWatcher(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	var req struct {
		IncidentID string `json:"incident_id"`
		UserID     string `json:"user_id"`
		ActorID    string `json:"actor_id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondFail(msg, err)
		return
	}
	incidentID, err := uuid.Parse(req.IncidentID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	actorID := userID
	if req.ActorID != "" {
		actorID, err = uuid.Parse(req.ActorID)
		if err != nil {
			respondFail(msg, err)
			return
		}
	}
	ctx := context.Background()
	if err := h.watchlist.Add(ctx, schema, tenantID, incidentID, userID, actorID); err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(nil))
}

func (h *Handler) handleRemoveWatcher(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	var req struct {
		IncidentID string `json:"incident_id"`
		UserID     string `json:"user_id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondFail(msg, err)
		return
	}
	incidentID, err := uuid.Parse(req.IncidentID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	ctx := context.Background()
	if err := h.watchlist.Remove(ctx, schema, incidentID, userID); err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(nil))
}

func (h *Handler) handleListWatchers(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	var req struct {
		IncidentID string `json:"incident_id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondFail(msg, err)
		return
	}
	incidentID, err := uuid.Parse(req.IncidentID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	ctx := context.Background()
	result, err := h.watchlist.ListByIncident(ctx, schema, incidentID, msg.Data)
	if err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(json.RawMessage(result)))
}

// handleExistsWatcher checks if a user is watching an incident.
// [traces-to: US-INC-04.3.03]
func (h *Handler) handleExistsWatcher(msg *nats.Msg) {
	_, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	var req struct {
		IncidentID string `json:"incident_id"`
		UserID     string `json:"user_id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondFail(msg, err)
		return
	}
	incidentID, err := uuid.Parse(req.IncidentID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	ctx := context.Background()
	exists, err := h.watchlist.IsWatching(ctx, schema, incidentID, userID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	data, _ := json.Marshal(map[string]bool{"watching": exists})
	respond(msg, response.OK(json.RawMessage(data)))
}

// handleBulkAddWatchers adds multiple watchers at once.
// [traces-to: US-INC-04.3.05]
func (h *Handler) handleBulkAddWatchers(msg *nats.Msg) {
	tenantID, schema, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	var req struct {
		IncidentID string   `json:"incident_id"`
		UserIDs    []string `json:"user_ids"`
		ActorID    string   `json:"actor_id"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondFail(msg, err)
		return
	}
	incidentID, err := uuid.Parse(req.IncidentID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	actorID, err := uuid.Parse(req.ActorID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	userIDs := make([]uuid.UUID, 0, len(req.UserIDs))
	for _, uid := range req.UserIDs {
		id, err := uuid.Parse(uid)
		if err != nil {
			respondFail(msg, err)
			return
		}
		userIDs = append(userIDs, id)
	}
	ctx := context.Background()
	inserted, err := h.watchlist.BulkAdd(ctx, schema, tenantID, incidentID, userIDs, actorID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	data, _ := json.Marshal(map[string]int{"inserted": inserted})
	respond(msg, response.OK(json.RawMessage(data)))
}

// handleNotifyWatchers publishes watcher notification event.
// [traces-to: US-INC-04.3.06]
func (h *Handler) handleNotifyWatchers(msg *nats.Msg) {
	tenantID, _, err := extractTenantAndSchema(msg)
	if err != nil {
		respondFail(msg, err)
		return
	}
	var req struct {
		IncidentID string `json:"incident_id"`
		EventType  string `json:"event_type"`
	}
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondFail(msg, err)
		return
	}
	incidentID, err := uuid.Parse(req.IncidentID)
	if err != nil {
		respondFail(msg, err)
		return
	}
	ctx := context.Background()
	if err := h.watchlist.NotifyWatchers(ctx, tenantID, incidentID, req.EventType); err != nil {
		respondFail(msg, err)
		return
	}
	respond(msg, response.OK(nil))
}
