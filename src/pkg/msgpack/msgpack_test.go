// [traces-to: ALL]
package msgpack

import (
	"testing"
)

func TestEncodeAndDecode(t *testing.T) {
	type sample struct {
		Name  string `msgpack:"name"`
		Value int    `msgpack:"value"`
	}
	original := sample{Name: "test", Value: 42}
	data, err := Encode(original)
	if err != nil {
		t.Fatalf("Encode() error: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Encode() returned empty bytes")
	}

	var decoded sample
	if err := Decode(data, &decoded); err != nil {
		t.Fatalf("Decode() error: %v", err)
	}
	if decoded.Name != original.Name || decoded.Value != original.Value {
		t.Errorf("round-trip failed: got %+v, want %+v", decoded, original)
	}
}

func TestDecode_InvalidData(t *testing.T) {
	var v struct{}
	err := Decode([]byte("not msgpack"), &v)
	if err == nil {
		t.Error("expected error for invalid data")
	}
}

func TestEncode_NilValue(t *testing.T) {
	data, err := Encode(nil)
	if err != nil {
		t.Fatalf("Encode(nil) error: %v", err)
	}
	if data == nil {
		t.Error("expected non-nil data for nil input")
	}
}

func TestDecodeResult(t *testing.T) {
	result := &ColumnarResult{
		Columns: []string{"id", "name"},
		Rows:    [][]interface{}{{"1", "alice"}, {"2", "bob"}},
		Total:   2,
	}
	data, err := Encode(result)
	if err != nil {
		t.Fatalf("Encode() error: %v", err)
	}
	decoded, err := DecodeResult(data)
	if err != nil {
		t.Fatalf("DecodeResult() error: %v", err)
	}
	if decoded.Total != 2 {
		t.Errorf("Total = %d, want 2", decoded.Total)
	}
	if len(decoded.Columns) != 2 {
		t.Errorf("Columns count = %d, want 2", len(decoded.Columns))
	}
	if len(decoded.Rows) != 2 {
		t.Errorf("Rows count = %d, want 2", len(decoded.Rows))
	}
}

func TestDecodeResult_InvalidData(t *testing.T) {
	_, err := DecodeResult([]byte("bad"))
	if err == nil {
		t.Error("expected error for invalid data")
	}
}

func TestParseRows(t *testing.T) {
	result := &ColumnarResult{
		Columns: []string{"id", "name", "age"},
		Rows: [][]interface{}{
			{"1", "alice", 30},
			{"2", "bob", 25},
		},
		Total: 2,
	}
	rows := ParseRows(result)
	if len(rows) != 2 {
		t.Fatalf("ParseRows() count = %d, want 2", len(rows))
	}
	if rows[0]["name"] != "alice" {
		t.Errorf("rows[0][name] = %v, want alice", rows[0]["name"])
	}
	if rows[1]["age"] != 25 {
		t.Errorf("rows[1][age] = %v, want 25", rows[1]["age"])
	}
}

func TestParseRows_NilResult(t *testing.T) {
	rows := ParseRows(nil)
	if rows != nil {
		t.Error("expected nil for nil result")
	}
}

func TestParseRows_EmptyColumns(t *testing.T) {
	result := &ColumnarResult{Columns: []string{}, Rows: [][]interface{}{{"a"}}}
	rows := ParseRows(result)
	if rows != nil {
		t.Error("expected nil for empty columns")
	}
}

func TestPageMeta_RoundTrip(t *testing.T) {
	meta := PageMeta{Page: 1, PageSize: 20, Total: 100, TotalPages: 5}
	data, err := Encode(meta)
	if err != nil {
		t.Fatalf("Encode() error: %v", err)
	}
	var decoded PageMeta
	if err := Decode(data, &decoded); err != nil {
		t.Fatalf("Decode() error: %v", err)
	}
	if decoded != meta {
		t.Errorf("round-trip failed: got %+v, want %+v", decoded, meta)
	}
}
