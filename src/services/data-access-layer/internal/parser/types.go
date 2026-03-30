// Package parser provides MsgPack deserialization into internal QueryStruct types.
// DAL has its OWN internal types — it NEVER imports pkg/dal.
// [traces-to: ALL]
package parser

// QueryStruct is the DAL-internal representation of a query request.
// Deserialized from MsgPack bytes received via NATS.
type QueryStruct struct {
	Operation  string                 `msgpack:"operation"`
	Table      string                 `msgpack:"table"`
	Columns    []string               `msgpack:"columns"`
	Filters    []Filter               `msgpack:"filters"`
	Data       map[string]interface{} `msgpack:"data"`
	OrderBy    []OrderBy              `msgpack:"order_by"`
	Limit      int                    `msgpack:"limit"`
	Offset     int                    `msgpack:"offset"`
	Returning  []string               `msgpack:"returning"`
	ForceDuckDB bool                  `msgpack:"force_duckdb"`
	GroupBy    []string               `msgpack:"group_by"`
	Aggregates []Aggregate            `msgpack:"aggregates"`
	CrossJoin  []string               `msgpack:"cross_join,omitempty"`
}

// Filter represents a WHERE condition in internal representation.
type Filter struct {
	Field    string      `msgpack:"field"`
	Operator string      `msgpack:"operator"`
	Value    interface{} `msgpack:"value"`
}

// OrderBy represents sort order in internal representation.
type OrderBy struct {
	Field string `msgpack:"field"`
	Desc  bool   `msgpack:"desc"`
}

// Aggregate represents an aggregation function in internal representation.
type Aggregate struct {
	Function string `msgpack:"function"`
	Field    string `msgpack:"field"`
	Alias    string `msgpack:"alias"`
}
