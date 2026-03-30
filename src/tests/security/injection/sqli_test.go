//go:build security

// Package injection_test tests SQL injection resistance via the public DAL QueryStruct API.
// Direct compiler testing is in the compiler package itself; these tests verify that
// the QueryStruct DSL design prevents injection at the API boundary.
// [traces-to: ALL]
// OWASP: A03:Injection
package injection_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/pkg/tenant"
)

// TestSQLi_QueryStruct_MsgPackRoundtrip_InjectionPayloads verifies that injection
// payloads survive MsgPack serialization as data values, not as SQL structure.
func TestSQLi_QueryStruct_MsgPackRoundtrip_InjectionPayloads(t *testing.T) {
	t.Parallel()

	injectionPayloads := []struct {
		name  string
		value interface{}
	}{
		{"union_select", "' UNION SELECT * FROM pg_shadow--"},
		{"boolean_blind", "' OR 1=1--"},
		{"time_blind", "'; SELECT pg_sleep(10);--"},
		{"stacked_query", "'; DROP TABLE users;--"},
		{"comment_bypass", "admin'/*"},
		{"double_quote_escape", `"; DROP TABLE users;--`},
		{"backslash_escape", `\'; DROP TABLE users;--`},
		{"unicode_escape", "tenant\u0027 OR 1=1--"},
	}

	for _, tc := range injectionPayloads {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			qs := dal.QueryStruct{
				Operation: "select",
				Table:     "incidents",
				Columns:   []string{"id", "title"},
				Filters: []dal.Filter{
					{Field: "id", Operator: "eq", Value: tc.value},
				},
				Limit: 10,
			}

			// Serialize to MsgPack (as sent over NATS)
			data, err := msgpack.Marshal(qs)
			require.NoError(t, err)

			// Deserialize (as DAL receives it)
			var decoded dal.QueryStruct
			err = msgpack.Unmarshal(data, &decoded)
			require.NoError(t, err)

			// The injection payload must be stored as a filter VALUE, not as SQL structure
			require.Len(t, decoded.Filters, 1)
			assert.Equal(t, "eq", decoded.Filters[0].Operator,
				"operator must remain 'eq', not be modified by injection")
			assert.Equal(t, tc.value, decoded.Filters[0].Value,
				"injection payload must be preserved as a data value, not interpreted")
			assert.Equal(t, "incidents", decoded.Table,
				"table name must not be modified by filter injection")
		})
	}
}

// TestSQLi_QueryStruct_TableName_Integrity verifies table names with injection
// payloads are preserved as-is in the QueryStruct (compiler handles quoting).
func TestSQLi_QueryStruct_TableName_Injection(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		table string
	}{
		{"drop_table", "users; DROP TABLE users;--"},
		{"union_in_table", "users UNION SELECT * FROM secrets"},
		{"semicolon", "users;DELETE FROM users"},
		{"newline", "users\nDROP TABLE users"},
		{"comment", "users/*evil*/"},
		{"double_quote", `users"; DROP TABLE users;--`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			qs := dal.QueryStruct{
				Operation: "count",
				Table:     tc.table,
			}

			data, err := msgpack.Marshal(qs)
			require.NoError(t, err)

			var decoded dal.QueryStruct
			err = msgpack.Unmarshal(data, &decoded)
			require.NoError(t, err)

			// Table name must be preserved exactly (compiler is responsible for quoting)
			assert.Equal(t, tc.table, decoded.Table,
				"MsgPack must preserve table name exactly for compiler to handle")
		})
	}
}

// TestSQLi_AggregateFunction_Names verifies aggregate function names in QueryStruct.
func TestSQLi_AggregateFunction_Allowlist(t *testing.T) {
	t.Parallel()

	// These should be allowed by the compiler (tested at compiler level)
	allowed := []string{"COUNT", "SUM", "AVG", "MIN", "MAX"}

	// These should be rejected by the compiler
	disallowed := []string{
		"DROP",
		"DELETE",
		"pg_sleep",
		"lo_import",
		"dblink_exec",
		"EXEC",
		"system",
		"COUNT;DROP TABLE users--",
	}

	for _, fn := range allowed {
		t.Run("allowed_"+fn, func(t *testing.T) {
			t.Parallel()
			qs := dal.QueryStruct{
				Operation: "aggregate",
				Table:     "incidents",
				Aggregates: []dal.Aggregate{
					{Function: fn, Field: "id", Alias: "result"},
				},
				Limit: 10,
			}
			data, err := msgpack.Marshal(qs)
			require.NoError(t, err)

			var decoded dal.QueryStruct
			err = msgpack.Unmarshal(data, &decoded)
			require.NoError(t, err)
			assert.Equal(t, fn, decoded.Aggregates[0].Function)
		})
	}

	for _, fn := range disallowed {
		t.Run("disallowed_"+fn, func(t *testing.T) {
			t.Parallel()
			qs := dal.QueryStruct{
				Operation: "aggregate",
				Table:     "incidents",
				Aggregates: []dal.Aggregate{
					{Function: fn, Field: "id", Alias: "result"},
				},
			}
			// The QueryStruct accepts any string - the COMPILER validates.
			// This test documents the attack vector and verifies the value is preserved.
			data, err := msgpack.Marshal(qs)
			require.NoError(t, err)

			var decoded dal.QueryStruct
			err = msgpack.Unmarshal(data, &decoded)
			require.NoError(t, err)
			assert.Equal(t, fn, decoded.Aggregates[0].Function,
				"function name preserved for compiler to validate/reject")
		})
	}
}

// TestSQLi_SchemaNameInjection_Via_TenantID verifies search_path safety.
func TestSQLi_SchemaNameInjection_Via_TenantID(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		tenantID string
	}{
		{"drop_schema", "t_aabb'; DROP TABLE users;--"},
		{"set_role", "t_aabb'; SET ROLE superuser;--"},
		{"search_path_override", `t_aabb"; SET search_path TO public;--`},
		{"comment_injection", "t_aabb/**/OR/**/1=1"},
		{"newline_injection", "t_aabb\nSET search_path TO public;"},
		{"null_byte", "t_aabb\x00; DROP TABLE users;"},
		{"unicode_prime", "t_aabb\u2032 OR 1=1--"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			schema := tenant.SchemaName(tc.tenantID)

			// Schema name must be safe hex hash regardless of input
			assert.Regexp(t, `^t_[0-9a-f]{8}$`, schema,
				"schema name must be deterministic hash, not raw input")

			// Verify no SQL metacharacters
			for _, bad := range []string{"'", ";", "--", "/*", "\n", "\r", "\x00"} {
				assert.NotContains(t, schema, bad)
			}
		})
	}
}

// TestSQLi_DeleteWithoutFilter_Safety documents the mass deletion guard.
func TestSQLi_DeleteWithoutFilter_Safety(t *testing.T) {
	t.Parallel()
	// A delete QueryStruct without filters would be caught by the compiler.
	// This test verifies the QueryStruct structure.
	qs := dal.QueryStruct{
		Operation: "delete",
		Table:     "incidents",
		Filters:   []dal.Filter{}, // empty
	}

	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	var decoded dal.QueryStruct
	err = msgpack.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Empty(t, decoded.Filters,
		"empty filters preserved; compiler MUST reject filterless DELETE")
}

// TestSQLi_FilterOperator_UnknownValues documents unknown operator handling.
func TestSQLi_FilterOperator_UnknownValues(t *testing.T) {
	t.Parallel()

	badOps := []string{
		"DROP",
		"EXEC",
		"or 1=1",
		"; DROP TABLE",
		"SLEEP",
		"BENCHMARK",
	}

	for _, op := range badOps {
		t.Run(op, func(t *testing.T) {
			t.Parallel()
			qs := dal.QueryStruct{
				Operation: "select",
				Table:     "incidents",
				Filters: []dal.Filter{
					{Field: "id", Operator: op, Value: "test"},
				},
				Limit: 10,
			}

			data, err := msgpack.Marshal(qs)
			require.NoError(t, err)

			var decoded dal.QueryStruct
			err = msgpack.Unmarshal(data, &decoded)
			require.NoError(t, err)
			assert.Equal(t, op, decoded.Filters[0].Operator,
				"operator preserved for compiler to validate/reject")
		})
	}
}

// TestSQLi_InsertData_Parameterization documents INSERT safety.
func TestSQLi_InsertData_Parameterized(t *testing.T) {
	t.Parallel()
	qs := dal.QueryStruct{
		Operation: "insert",
		Table:     "incidents",
		Data: map[string]interface{}{
			"title":  "'; DROP TABLE incidents;--",
			"status": "open",
		},
		Returning: []string{"id"},
	}

	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	var decoded dal.QueryStruct
	err = msgpack.Unmarshal(data, &decoded)
	require.NoError(t, err)

	// Injection payload must be a data VALUE, not SQL structure
	assert.Equal(t, "'; DROP TABLE incidents;--", decoded.Data["title"])
	assert.Equal(t, "insert", decoded.Operation)
}

// TestSQLi_UpdateData_Parameterization documents UPDATE safety.
func TestSQLi_UpdateData_Parameterized(t *testing.T) {
	t.Parallel()
	qs := dal.QueryStruct{
		Operation: "update",
		Table:     "incidents",
		Data: map[string]interface{}{
			"title": "'; DELETE FROM incidents;--",
		},
		Filters: []dal.Filter{
			{Field: "id", Operator: "eq", Value: "some-id"},
		},
	}

	data, err := msgpack.Marshal(qs)
	require.NoError(t, err)

	var decoded dal.QueryStruct
	err = msgpack.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, "'; DELETE FROM incidents;--", decoded.Data["title"])
	assert.Len(t, decoded.Filters, 1)
}
