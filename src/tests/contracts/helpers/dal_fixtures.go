//go:build contract

// Package helpers — DAL contract fixture builders.
// Builds deterministic QueryStruct payloads for contract test assertions.
// [traces-to: ALL]
package helpers

import (
	"github.com/motadata/platform/pkg/dal"
)

// NewSelectQueryStruct returns a minimal SELECT QueryStruct for a table.
func NewSelectQueryStruct(table string, columns []string) *dal.QueryStruct {
	return &dal.QueryStruct{
		Operation: "select",
		Table:     table,
		Columns:   columns,
	}
}

// NewSelectByIDQueryStruct returns a SELECT by id QueryStruct.
func NewSelectByIDQueryStruct(table, id string) *dal.QueryStruct {
	return &dal.QueryStruct{
		Operation: "select",
		Table:     table,
		Columns:   []string{"*"},
		Filters: []dal.Filter{
			{Field: "id", Operator: "eq", Value: id},
		},
		Limit: 1,
	}
}

// NewInsertQueryStruct returns an INSERT QueryStruct.
func NewInsertQueryStruct(table string, data map[string]interface{}, returning []string) *dal.QueryStruct {
	return &dal.QueryStruct{
		Operation: "insert",
		Table:     table,
		Data:      data,
		Returning: returning,
	}
}

// NewUpdateQueryStruct returns an UPDATE QueryStruct.
func NewUpdateQueryStruct(table, id string, data map[string]interface{}, returning []string) *dal.QueryStruct {
	return &dal.QueryStruct{
		Operation: "update",
		Table:     table,
		Data:      data,
		Filters: []dal.Filter{
			{Field: "id", Operator: "eq", Value: id},
		},
		Returning: returning,
	}
}

// NewDeleteQueryStruct returns a DELETE QueryStruct.
func NewDeleteQueryStruct(table, id string) *dal.QueryStruct {
	return &dal.QueryStruct{
		Operation: "delete",
		Table:     table,
		Filters: []dal.Filter{
			{Field: "id", Operator: "eq", Value: id},
		},
	}
}

// NewCountQueryStruct returns a COUNT QueryStruct.
func NewCountQueryStruct(table string, filters []dal.Filter) *dal.QueryStruct {
	return &dal.QueryStruct{
		Operation: "count",
		Table:     table,
		Filters:   filters,
	}
}

// NewAnalyticsQueryStruct returns a SELECT with ForceDuckDB for analytics.
func NewAnalyticsQueryStruct(table string, groupBy []string, aggregates []dal.Aggregate) *dal.QueryStruct {
	return &dal.QueryStruct{
		Operation:   "select",
		Table:       table,
		GroupBy:     groupBy,
		Aggregates:  aggregates,
		ForceDuckDB: true,
	}
}

// DALQueryResponse is the columnar MsgPack response from DAL.
type DALQueryResponse struct {
	Columns      []string        `msgpack:"columns"`
	Rows         [][]interface{} `msgpack:"rows"`
	Total        int             `msgpack:"total"`
	AffectedRows int             `msgpack:"affected_rows"`
	Error        *NATSError      `msgpack:"error"`
}

// DALBatchResponse is the response for a batch DAL operation.
type DALBatchResponse struct {
	Results []DALQueryResponse `msgpack:"results"`
	Error   *NATSError         `msgpack:"error"`
}

// NewColumnarResponse builds a mock DAL columnar response.
func NewColumnarResponse(columns []string, rows [][]interface{}, total int) *DALQueryResponse {
	return &DALQueryResponse{
		Columns: columns,
		Rows:    rows,
		Total:   total,
	}
}

// NewErrorResponse builds a DAL error response.
func NewErrorResponse(code, message string) *DALQueryResponse {
	return &DALQueryResponse{
		Error: &NATSError{Code: code, Message: message},
	}
}
