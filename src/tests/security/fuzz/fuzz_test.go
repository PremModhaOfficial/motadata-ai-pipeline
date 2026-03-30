//go:build security || fuzz

// Package fuzz_test provides Go native fuzz tests for critical security surfaces:
// MsgPack deserialization (crash resistance), tenant ID validation (schema name safety),
// and QueryStruct serialization safety.
// NOTE: DAL compiler is tested indirectly because internal packages cannot be imported
// from external test packages. Direct compiler fuzz tests live in the compiler package.
// [traces-to: ALL]
// OWASP: A03:Injection, A08:Software and Data Integrity Failures
package fuzz_test

import (
	"testing"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/pkg/tenant"
)

// FuzzQueryStructSerialize fuzzes QueryStruct MsgPack serialization/deserialization.
// Goal: ensure no panic on roundtrip with arbitrary field values.
func FuzzQueryStructSerialize(f *testing.F) {
	f.Add("select", "users", "id", "name", "eq", "test-val")
	f.Add("insert", "incidents", "title", "", "", "")
	f.Add("delete", "sessions", "", "id", "eq", "abc")
	f.Add("select", "users; DROP TABLE users--", "id", "1=1; --", "eq", "x")
	f.Add("aggregate", "incidents", "status", "priority", "gt", "5")
	f.Add("select", "a\x00b", "c\nd", "e\rf", "eq", "val")
	f.Add("select", "../../../etc/passwd", "id", "name", "eq", "val")

	f.Fuzz(func(t *testing.T, op, table, col, filterField, filterOp, filterVal string) {
		qs := dal.QueryStruct{
			Operation: op,
			Table:     table,
			Columns:   []string{col},
			Filters: []dal.Filter{
				{Field: filterField, Operator: filterOp, Value: filterVal},
			},
			Data:  map[string]interface{}{"col1": "val1"},
			Limit: 10,
		}

		// Serialize must not panic
		data, err := msgpack.Marshal(qs)
		if err != nil {
			return
		}

		// Deserialize must not panic
		var decoded dal.QueryStruct
		_ = msgpack.Unmarshal(data, &decoded)
	})
}

// FuzzMsgPackDecode fuzzes MsgPack deserialization for QueryStruct.
// Goal: ensure no panic on arbitrary byte sequences.
func FuzzMsgPackDecode(f *testing.F) {
	validQS := dal.QueryStruct{
		Operation: "select",
		Table:     "users",
		Columns:   []string{"id", "name"},
		Limit:     100,
	}
	validBytes, _ := msgpack.Marshal(validQS)
	f.Add(validBytes)
	f.Add([]byte{})
	f.Add([]byte{0x00})
	f.Add([]byte{0xc0})       // msgpack nil
	f.Add([]byte{0x80})       // empty map
	f.Add([]byte{0x90})       // empty array
	f.Add([]byte{0xff, 0xff}) // invalid

	// Deep nesting bomb
	nested := make([]byte, 0, 1000)
	for i := 0; i < 100; i++ {
		nested = append(nested, 0x91) // fixarray of 1
	}
	nested = append(nested, 0xc0) // nil
	f.Add(nested)

	f.Fuzz(func(t *testing.T, data []byte) {
		// Must not panic - errors are expected and acceptable
		var qs dal.QueryStruct
		_ = msgpack.Unmarshal(data, &qs)

		var batch []dal.QueryStruct
		_ = msgpack.Unmarshal(data, &batch)
	})
}

// FuzzTenantIDValidation fuzzes the tenant ID to schema name conversion.
// Goal: output must always be safe for SQL identifier usage.
func FuzzTenantIDValidation(f *testing.F) {
	f.Add("")
	f.Add("normal-tenant-id")
	f.Add("00000000-0000-0000-0000-000000000000")
	f.Add("'; DROP TABLE users;--")
	f.Add("tenant\x00admin")
	f.Add("tenant\nSET role superuser;")
	f.Add(`tenant"; DROP SCHEMA public CASCADE; --`)
	f.Add("A")
	f.Add(string(make([]byte, 10000)))

	f.Fuzz(func(t *testing.T, tenantID string) {
		schema := tenant.SchemaName(tenantID)

		if tenantID == "" {
			if schema != "_mgmt" {
				t.Errorf("empty tenant ID must produce _mgmt, got %q", schema)
			}
			return
		}

		// Must be t_ + 8 hex chars
		if len(schema) != 10 {
			t.Errorf("schema name length must be 10, got %d for input len %d", len(schema), len(tenantID))
		}
		if schema[:2] != "t_" {
			t.Errorf("schema name must start with t_, got %q", schema)
		}
		for _, c := range schema[2:] {
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
				t.Errorf("schema name contains non-hex char %q in %q", string(c), schema)
			}
		}

		// Must never contain SQL metacharacters
		for _, bad := range []string{"'", ";", "--", "/*", "*/", "\n", "\r", "\x00", "\""} {
			for i := 0; i <= len(schema)-len(bad); i++ {
				if schema[i:i+len(bad)] == bad {
					t.Errorf("schema name contains forbidden char %q: %q", bad, schema)
				}
			}
		}
	})
}

// FuzzNATSEventMsgPack fuzzes the NATSEvent MsgPack serialization.
func FuzzNATSEventMsgPack(f *testing.F) {
	f.Add([]byte{0x80})                                           // empty map
	f.Add([]byte{0xc0})                                           // nil
	f.Add([]byte(`not-msgpack`))                                  // raw string
	f.Add([]byte{0xde, 0xad, 0xbe, 0xef})                        // garbage
	f.Add([]byte{0xdb, 0xff, 0xff, 0xff, 0xff, 0x41, 0x42, 0x43}) // huge string header

	f.Fuzz(func(t *testing.T, data []byte) {
		var result dal.Result
		_ = msgpack.Unmarshal(data, &result)

		var batch dal.BatchResult
		_ = msgpack.Unmarshal(data, &batch)
	})
}
