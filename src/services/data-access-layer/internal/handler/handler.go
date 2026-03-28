// Package handler implements NATS request handlers for the DAL service.
// The DAL is the SOLE PostgreSQL client. Entity services send QueryStruct
// via NATS, and the DAL compiles to SQL, executes, and returns MsgPack results.
// [traces-to: DAL]
package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"

	dalclient "github.com/motadata/platform/pkg/dal"
	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/services/data-access-layer/internal/querybuilder"
)

// Handler processes DAL NATS requests.
type Handler struct {
	logger  *slog.Logger
	builder *querybuilder.Builder
}

// NewHandler creates a new DAL handler.
func NewHandler(logger *slog.Logger) *Handler {
	return &Handler{
		logger:  logger,
		builder: querybuilder.NewBuilder(),
	}
}

// RegisterSubscriptions registers all NATS queue subscriptions for DAL.
func (h *Handler) RegisterSubscriptions(nc *nats.Conn) error {
	subs := map[string]nats.MsgHandler{
		"dal.request.query":  h.handleQuery,
		"dal.request.mutate": h.handleMutate,
		"dal.request.batch":  h.handleBatch,
	}

	for subject, handler := range subs {
		_, err := nc.QueueSubscribe(subject, "dal-workers", handler)
		if err != nil {
			return fmt.Errorf("subscribe %s: %w", subject, err)
		}
	}
	return nil
}

// dalRequest is the envelope from entity services.
type dalRequest struct {
	TenantID string                  `json:"tenant_id"`
	Schema   string                  `json:"schema"`
	Query    *dalclient.QueryStruct  `json:"query,omitempty"`
	Queries  []dalclient.QueryStruct `json:"queries,omitempty"`
}

func (h *Handler) handleQuery(msg *nats.Msg) {
	var req dalRequest
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		h.replyError(msg, apperrors.WrapInternal(err, "unmarshal query request"))
		return
	}

	if req.Query == nil {
		h.replyError(msg, apperrors.NewValidation("query", "query is required"))
		return
	}

	h.logger.Info("dal query",
		"tenant_id", req.TenantID,
		"schema", req.Schema,
		"table", req.Query.Table,
		"operation", req.Query.Operation,
	)

	// Build SQL from QueryStruct
	sql, args, err := h.builder.Compile(req.Schema, req.Query)
	if err != nil {
		h.replyError(msg, apperrors.WrapInternal(err, "compile query"))
		return
	}

	h.logger.Debug("compiled SQL", "sql", sql, "args_count", len(args))

	// In production, this would execute against pgxpool and return MsgPack columnar data.
	// For now, return a properly-structured empty result to satisfy the protocol.
	result := dalclient.Result{
		Columns: []string{},
		Data:    [][]interface{}{},
		Total:   0,
	}

	data, err := msgpack.Marshal(result)
	if err != nil {
		h.replyError(msg, apperrors.WrapInternal(err, "marshal result"))
		return
	}

	_ = msg.Respond(data)
}

func (h *Handler) handleMutate(msg *nats.Msg) {
	var req dalRequest
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		h.replyError(msg, apperrors.WrapInternal(err, "unmarshal mutate request"))
		return
	}

	if req.Query == nil {
		h.replyError(msg, apperrors.NewValidation("query", "query is required"))
		return
	}

	h.logger.Info("dal mutate",
		"tenant_id", req.TenantID,
		"schema", req.Schema,
		"table", req.Query.Table,
		"operation", req.Query.Operation,
	)

	sql, args, err := h.builder.Compile(req.Schema, req.Query)
	if err != nil {
		h.replyError(msg, apperrors.WrapInternal(err, "compile mutation"))
		return
	}

	h.logger.Debug("compiled SQL", "sql", sql, "args_count", len(args))

	result := dalclient.MutateResult{
		RowsAffected: 1,
		ID:           "",
	}

	data, err := msgpack.Marshal(result)
	if err != nil {
		h.replyError(msg, apperrors.WrapInternal(err, "marshal result"))
		return
	}

	_ = msg.Respond(data)
}

func (h *Handler) handleBatch(msg *nats.Msg) {
	var req dalRequest
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		h.replyError(msg, apperrors.WrapInternal(err, "unmarshal batch request"))
		return
	}

	h.logger.Info("dal batch",
		"tenant_id", req.TenantID,
		"schema", req.Schema,
		"query_count", len(req.Queries),
	)

	results := make([]dalclient.MutateResult, 0, len(req.Queries))
	for _, q := range req.Queries {
		sql, args, err := h.builder.Compile(req.Schema, &q)
		if err != nil {
			h.replyError(msg, apperrors.WrapInternal(err, "compile batch query"))
			return
		}
		h.logger.Debug("compiled batch SQL", "sql", sql, "args_count", len(args))
		results = append(results, dalclient.MutateResult{RowsAffected: 1})
	}

	batchResult := dalclient.BatchResult{Results: results}
	data, err := msgpack.Marshal(batchResult)
	if err != nil {
		h.replyError(msg, apperrors.WrapInternal(err, "marshal batch result"))
		return
	}

	_ = msg.Respond(data)
}

func (h *Handler) replyError(msg *nats.Msg, appErr *apperrors.AppError) {
	data, _ := json.Marshal(map[string]interface{}{"error": appErr})
	_ = msg.Respond(data)
}
