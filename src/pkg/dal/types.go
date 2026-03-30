// Package dal provides the client SDK for entity services to send QueryStruct
// requests to the centralized data-access-layer service via NATS request-reply.
// Entity services NEVER import pgx/pgxpool -- all DB operations go through this client.
// DAL service NEVER imports this package -- MsgPack wire format is the contract.
// [traces-to: ALL]
package dal

// QueryStruct represents the DSL payload sent to DAL via NATS.
type QueryStruct struct {
	Operation   string                 `msgpack:"operation"`
	Table       string                 `msgpack:"table"`
	Columns     []string               `msgpack:"columns"`
	Filters     []Filter               `msgpack:"filters"`
	Data        map[string]interface{} `msgpack:"data"`
	OrderByList []OrderBy              `msgpack:"order_by"`
	Limit       int                    `msgpack:"limit"`
	Offset      int                    `msgpack:"offset"`
	Returning   []string               `msgpack:"returning"`
	ForceDuckDB bool                   `msgpack:"force_duckdb"`
	GroupBy     []string               `msgpack:"group_by"`
	Aggregates  []Aggregate            `msgpack:"aggregates"`
	CrossJoin   []string               `msgpack:"cross_join,omitempty"`
}

// Filter represents a WHERE condition.
type Filter struct {
	Field    string      `msgpack:"field"`
	Operator string      `msgpack:"operator"`
	Value    interface{} `msgpack:"value"`
}

// OrderBy specifies sort order for a column.
type OrderBy struct {
	Field string `msgpack:"field"`
	Desc  bool   `msgpack:"desc"`
}

// Aggregate specifies an aggregation function.
type Aggregate struct {
	Function string `msgpack:"function"`
	Field    string `msgpack:"field"`
	Alias    string `msgpack:"alias"`
}

// Result contains columnar MsgPack result from DAL.
type Result struct {
	Columns []string        `msgpack:"columns"`
	Rows    [][]interface{} `msgpack:"rows"`
	Total   int             `msgpack:"total"`
}

// BatchResult contains results from a batch operation.
type BatchResult struct {
	Results []Result `msgpack:"results"`
}
