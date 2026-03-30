// Package handler provides NATS request handlers for DAL operations.
// [traces-to: ALL]
package handler

import (
	"context"
	"fmt"
	"strings"

	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/middleware"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/data-access-layer/internal/cache"
	"github.com/motadata/platform/services/data-access-layer/internal/compiler"
	"github.com/motadata/platform/services/data-access-layer/internal/crossjoin"
	"github.com/motadata/platform/services/data-access-layer/internal/encoding"
	"github.com/motadata/platform/services/data-access-layer/internal/executor"
	"github.com/motadata/platform/services/data-access-layer/internal/parser"
)

// DefaultAppDB is the default application database.
const DefaultAppDB = "motadata_app_db"

// Handler processes DAL query requests from NATS.
type Handler struct {
	router            *executor.Router
	l2Cache           *cache.DragonflyClient
	invalidator       *cache.Invalidator
	crossjoinResolver *crossjoin.Resolver
}

// NewHandler creates a new DAL request Handler.
func NewHandler(router *executor.Router, l2Cache *cache.DragonflyClient, invalidator *cache.Invalidator, cjResolver *crossjoin.Resolver) *Handler {
	return &Handler{router: router, l2Cache: l2Cache, invalidator: invalidator, crossjoinResolver: cjResolver}
}

// RegisterAll registers NATS request handlers for DAL operations.
func (h *Handler) RegisterAll(nc *natspkg.Client, mw ...natspkg.MiddlewareFunc) error {
	subs := []struct {
		subject string
		queue   string
		handler natspkg.HandlerFunc
	}{
		{"tenant.*.dal.query.request.execute", "dal-execute", h.handleExecute},
		{"tenant.*.dal.query.request.batch", "dal-batch", h.handleBatch},
	}
	for _, s := range subs {
		handler := middleware.Chain(s.handler, mw...)
		if _, err := nc.QueueSubscribe(s.subject, s.queue, handler); err != nil {
			return err
		}
	}
	return nil
}

// handleExecute processes a single query request.
func (h *Handler) handleExecute(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		respondError(msg, "UNAUTHORIZED", "tenant_id required")
		return
	}

	qs, err := parser.Parse(msg.Data)
	if err != nil {
		respondError(msg, "BAD_REQUEST", fmt.Sprintf("parse error: %v", err))
		return
	}

	// For select by ID, check L2 cache first
	if isGetByID(qs) {
		cached := h.checkL2Cache(ctx, tenantID, qs)
		if cached != nil {
			_ = msg.Respond(cached)
			return
		}
	}

	// Apply pagination for select/aggregate operations
	op := strings.ToLower(qs.Operation)
	if op == "select" || op == "aggregate" {
		compiler.EnforcePagination(qs)
	}

	cq, err := compiler.Compile(qs)
	if err != nil {
		respondError(msg, "BAD_REQUEST", fmt.Sprintf("compile error: %v", err))
		return
	}

	rows, columns, err := h.router.Execute(ctx, DefaultAppDB, tenantID, cq)
	if err != nil {
		respondError(msg, "INTERNAL_ERROR", fmt.Sprintf("execute error: %v", err))
		return
	}

	// Cross-join resolution: fetch referenced entities and merge into rows
	if len(cq.CrossJoins) > 0 && h.crossjoinResolver != nil {
		rows, columns, err = h.resolveCrossJoins(ctx, tenantID, cq, rows, columns)
		if err != nil {
			respondError(msg, "INTERNAL_ERROR", fmt.Sprintf("crossjoin error: %v", err))
			return
		}
	}

	result, err := encoding.EncodeColumnar(columns, rows, len(rows))
	if err != nil {
		respondError(msg, "INTERNAL_ERROR", fmt.Sprintf("encode error: %v", err))
		return
	}

	// Cache GET-by-ID results in L2
	if isGetByID(qs) && len(rows) > 0 {
		h.cacheL2(ctx, tenantID, qs, result)
	}

	// Invalidate cache on writes
	if isWriteOp(qs) {
		h.invalidateOnWrite(ctx, tenantID, qs)
	}

	_ = msg.Respond(result)
}

// handleBatch processes a batch of queries in a single transaction.
func (h *Handler) handleBatch(ctx context.Context, msg *gonats.Msg) {
	tenantID := extractTenantID(ctx, msg)
	if tenantID == "" {
		respondError(msg, "UNAUTHORIZED", "tenant_id required")
		return
	}

	ops, err := parser.ParseBatch(msg.Data)
	if err != nil {
		respondError(msg, "BAD_REQUEST", fmt.Sprintf("parse batch error: %v", err))
		return
	}

	// Apply pagination to select operations
	for i := range ops {
		op := strings.ToLower(ops[i].Operation)
		if op == "select" || op == "aggregate" {
			compiler.EnforcePagination(&ops[i])
		}
	}

	cqs, err := compiler.CompileBatch(ops)
	if err != nil {
		respondError(msg, "BAD_REQUEST", fmt.Sprintf("compile batch error: %v", err))
		return
	}

	allRows, allCols, err := h.router.ExecuteBatch(ctx, DefaultAppDB, tenantID, cqs)
	if err != nil {
		respondError(msg, "INTERNAL_ERROR", fmt.Sprintf("batch execute error: %v", err))
		return
	}

	// Encode each result as a columnar result
	type batchResult struct {
		Results []encoding.ColumnarResult `msgpack:"results"`
	}
	br := batchResult{Results: make([]encoding.ColumnarResult, len(allRows))}
	for i := range allRows {
		colData := make(map[string][]interface{}, len(allCols[i]))
		for _, col := range allCols[i] {
			colData[col] = make([]interface{}, 0, len(allRows[i]))
		}
		for _, row := range allRows[i] {
			for j, col := range allCols[i] {
				if j < len(row) {
					colData[col] = append(colData[col], row[j])
				} else {
					colData[col] = append(colData[col], nil)
				}
			}
		}
		br.Results[i] = encoding.ColumnarResult{
			Columns: allCols[i],
			Data:    colData,
			Total:   len(allRows[i]),
		}
	}

	data, err := msgpack.Marshal(br)
	if err != nil {
		respondError(msg, "INTERNAL_ERROR", fmt.Sprintf("encode batch error: %v", err))
		return
	}

	// Invalidate cache for write operations in the batch
	for _, op := range ops {
		if isWriteOp(&op) {
			h.invalidateOnWrite(ctx, tenantID, &op)
		}
	}

	_ = msg.Respond(data)
}

// resolveCrossJoins fetches referenced entities for each CrossJoinSpec and merges
// the fetched columns into the primary result rows.
func (h *Handler) resolveCrossJoins(
	ctx context.Context,
	tenantID string,
	cq *compiler.CompiledQuery,
	rows [][]interface{},
	columns []string,
) ([][]interface{}, []string, error) {
	for _, cj := range cq.CrossJoins {
		// 1. Find FK column index in current rows
		fkIdx := -1
		for i, col := range columns {
			if col == cj.FKField {
				fkIdx = i
				break
			}
		}
		if fkIdx < 0 {
			continue // FK not in result, skip
		}

		// 2. Collect unique FK IDs
		idSet := make(map[string]struct{})
		for _, row := range rows {
			if fkIdx < len(row) && row[fkIdx] != nil {
				idSet[fmt.Sprintf("%v", row[fkIdx])] = struct{}{}
			}
		}
		ids := make([]string, 0, len(idSet))
		for id := range idSet {
			ids = append(ids, id)
		}

		// 3. Batch fetch from referenced table
		refData, err := h.crossjoinResolver.ResolveBatch(ctx, DefaultAppDB, tenantID, cj.Table, cj.Columns, ids)
		if err != nil {
			return nil, nil, err
		}

		// 4. Merge into rows: append cross-join column values
		for i, row := range rows {
			fkVal := ""
			if fkIdx < len(row) && row[fkIdx] != nil {
				fkVal = fmt.Sprintf("%v", row[fkIdx])
			}
			if ref, ok := refData[fkVal]; ok {
				for _, col := range cj.Columns {
					rows[i] = append(rows[i], ref[col])
				}
			} else {
				// No match — append nils
				for range cj.Columns {
					rows[i] = append(rows[i], nil)
				}
			}
		}

		// 5. Extend column list with dotted names
		for _, col := range cj.Columns {
			columns = append(columns, cj.Entity+"."+col)
		}
	}

	return rows, columns, nil
}

// isGetByID checks if a query is a simple GET-by-ID (single eq filter on "id").
func isGetByID(qs *parser.QueryStruct) bool {
	if strings.ToLower(qs.Operation) != "select" {
		return false
	}
	if len(qs.Filters) != 1 {
		return false
	}
	f := qs.Filters[0]
	return f.Field == "id" && (strings.ToLower(f.Operator) == "eq" || f.Operator == "=")
}

// isWriteOp checks if a query modifies data.
func isWriteOp(qs *parser.QueryStruct) bool {
	op := strings.ToLower(qs.Operation)
	return op == "insert" || op == "update" || op == "delete"
}

// checkL2Cache looks up a GET-by-ID result in L2 cache.
func (h *Handler) checkL2Cache(ctx context.Context, tenantID string, qs *parser.QueryStruct) []byte {
	if h.l2Cache == nil {
		return nil
	}
	id, ok := qs.Filters[0].Value.(string)
	if !ok {
		return nil
	}
	key := cache.BuildKey(tenantID, qs.Table, id)
	data, err := h.l2Cache.Get(ctx, key)
	if err != nil || data == nil {
		return nil
	}
	return data
}

// cacheL2 stores a GET-by-ID result in L2 cache.
func (h *Handler) cacheL2(ctx context.Context, tenantID string, qs *parser.QueryStruct, data []byte) {
	if h.l2Cache == nil {
		return
	}
	id, ok := qs.Filters[0].Value.(string)
	if !ok {
		return
	}
	key := cache.BuildKey(tenantID, qs.Table, id)
	_ = h.l2Cache.Set(ctx, key, data, cache.DefaultL2TTL)
}

// invalidateOnWrite sends cache invalidation after a write operation.
func (h *Handler) invalidateOnWrite(ctx context.Context, tenantID string, qs *parser.QueryStruct) {
	if h.invalidator == nil {
		return
	}
	// Try to extract the ID from filters for targeted invalidation
	for _, f := range qs.Filters {
		if f.Field == "id" {
			if id, ok := f.Value.(string); ok {
				_ = h.invalidator.Invalidate(ctx, tenantID, qs.Table, id)
				return
			}
		}
	}
	// For inserts, try to extract ID from data
	if id, ok := qs.Data["id"].(string); ok {
		_ = h.invalidator.Invalidate(ctx, tenantID, qs.Table, id)
	}
}

// extractTenantID extracts the tenant ID from context or NATS message.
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

// respondError sends a MsgPack error response.
func respondError(msg *gonats.Msg, code, message string) {
	natspkg.RespondError(msg, &natspkg.NATSError{
		Code:    code,
		Message: message,
	})
}
