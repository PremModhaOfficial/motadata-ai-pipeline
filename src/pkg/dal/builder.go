// Package dal — fluent QueryStruct builder DSL.
// [traces-to: ALL]
package dal

import "time"

// NewSelect creates a SELECT QueryStruct.
func NewSelect(table string, columns ...string) *QueryStruct {
	return &QueryStruct{
		Operation: "select",
		Table:     table,
		Columns:   columns,
	}
}

// NewInsert creates an INSERT QueryStruct.
func NewInsert(table string, data map[string]interface{}) *QueryStruct {
	return &QueryStruct{
		Operation: "insert",
		Table:     table,
		Data:      data,
	}
}

// NewUpdate creates an UPDATE QueryStruct.
func NewUpdate(table string, data map[string]interface{}) *QueryStruct {
	return &QueryStruct{
		Operation: "update",
		Table:     table,
		Data:      data,
	}
}

// NewSoftDelete creates an UPDATE setting is_deleted=true, deleted_at=NOW().
func NewSoftDelete(table string) *QueryStruct {
	return &QueryStruct{
		Operation: "update",
		Table:     table,
		Data: map[string]interface{}{
			"is_deleted": true,
			"deleted_at": time.Now().UTC().Format(time.RFC3339),
		},
	}
}

// NewCount creates a COUNT QueryStruct.
func NewCount(table string) *QueryStruct {
	return &QueryStruct{
		Operation: "count",
		Table:     table,
	}
}

// NewAggregate creates an AGGREGATE QueryStruct routed to DuckDB.
func NewAggregate(table string, aggregates ...Aggregate) *QueryStruct {
	return &QueryStruct{
		Operation:   "aggregate",
		Table:       table,
		Aggregates:  aggregates,
		ForceDuckDB: true,
	}
}

// Where adds a filter condition.
func (qs *QueryStruct) Where(field, op string, value interface{}) *QueryStruct {
	qs.Filters = append(qs.Filters, Filter{
		Field:    field,
		Operator: op,
		Value:    value,
	})
	return qs
}

// OrderByAsc adds ascending ordering on a field.
func (qs *QueryStruct) OrderByAsc(field string) *QueryStruct {
	qs.OrderByList = append(qs.OrderByList, OrderBy{Field: field, Desc: false})
	return qs
}

// OrderByDesc adds descending ordering on a field.
func (qs *QueryStruct) OrderByDesc(field string) *QueryStruct {
	qs.OrderByList = append(qs.OrderByList, OrderBy{Field: field, Desc: true})
	return qs
}

// Page adds limit/offset for pagination (1-based page number).
func (qs *QueryStruct) Page(page, pageSize int) *QueryStruct {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	qs.Limit = pageSize
	qs.Offset = (page - 1) * pageSize
	return qs
}

// WithLimit sets the limit directly.
func (qs *QueryStruct) WithLimit(n int) *QueryStruct {
	qs.Limit = n
	return qs
}

// WithOffset sets the offset directly.
func (qs *QueryStruct) WithOffset(n int) *QueryStruct {
	qs.Offset = n
	return qs
}

// WithReturning sets the RETURNING clause columns.
func (qs *QueryStruct) WithReturning(cols ...string) *QueryStruct {
	qs.Returning = cols
	return qs
}

// WithDuckDB routes the query to the DuckDB analytics engine.
func (qs *QueryStruct) WithDuckDB() *QueryStruct {
	qs.ForceDuckDB = true
	return qs
}

// WithGroupBy sets GROUP BY columns.
func (qs *QueryStruct) WithGroupBy(cols ...string) *QueryStruct {
	qs.GroupBy = cols
	return qs
}

// WithCrossJoin declares cross-entity references to resolve after the primary query.
// Entities listed here correspond to dotted column prefixes (e.g., "assignee" for "assignee.user_name").
func (qs *QueryStruct) WithCrossJoin(entities ...string) *QueryStruct {
	qs.CrossJoin = append(qs.CrossJoin, entities...)
	return qs
}
