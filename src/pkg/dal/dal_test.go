// [traces-to: ALL]
package dal

import (
	"testing"

	"github.com/vmihailenco/msgpack/v5"
)

func TestNewSelect(t *testing.T) {
	qs := NewSelect("users", "id", "email", "name")
	if qs.Operation != "select" {
		t.Errorf("Operation = %q, want select", qs.Operation)
	}
	if qs.Table != "users" {
		t.Errorf("Table = %q, want users", qs.Table)
	}
	if len(qs.Columns) != 3 {
		t.Errorf("Columns count = %d, want 3", len(qs.Columns))
	}
}

func TestNewInsert(t *testing.T) {
	qs := NewInsert("users", map[string]interface{}{"email": "a@b.com", "name": "Alice"})
	if qs.Operation != "insert" {
		t.Errorf("Operation = %q, want insert", qs.Operation)
	}
	if qs.Data["email"] != "a@b.com" {
		t.Errorf("Data[email] = %v", qs.Data["email"])
	}
}

func TestNewUpdate(t *testing.T) {
	qs := NewUpdate("users", map[string]interface{}{"name": "Bob"})
	if qs.Operation != "update" {
		t.Errorf("Operation = %q, want update", qs.Operation)
	}
}

func TestNewSoftDelete(t *testing.T) {
	qs := NewSoftDelete("users")
	if qs.Operation != "update" {
		t.Errorf("Operation = %q, want update", qs.Operation)
	}
	if qs.Data["is_deleted"] != true {
		t.Error("expected is_deleted=true")
	}
	if qs.Data["deleted_at"] == nil {
		t.Error("expected deleted_at to be set")
	}
}

func TestNewCount(t *testing.T) {
	qs := NewCount("incidents")
	if qs.Operation != "count" {
		t.Errorf("Operation = %q, want count", qs.Operation)
	}
}

func TestQueryStruct_Where(t *testing.T) {
	qs := NewSelect("users", "id").
		Where("status", "eq", "active").
		Where("age", "gt", 18)
	if len(qs.Filters) != 2 {
		t.Fatalf("Filters count = %d, want 2", len(qs.Filters))
	}
	if qs.Filters[0].Field != "status" || qs.Filters[0].Operator != "eq" {
		t.Errorf("Filter[0] = %+v", qs.Filters[0])
	}
}

func TestQueryStruct_OrderBy(t *testing.T) {
	qs := NewSelect("users", "id").
		OrderByAsc("name").
		OrderByDesc("created_at")
	if len(qs.OrderByList) != 2 {
		t.Fatalf("OrderByList count = %d, want 2", len(qs.OrderByList))
	}
	if qs.OrderByList[0].Desc {
		t.Error("first OrderBy should be ascending")
	}
	if !qs.OrderByList[1].Desc {
		t.Error("second OrderBy should be descending")
	}
}

func TestQueryStruct_Page(t *testing.T) {
	tests := []struct {
		name       string
		page       int
		pageSize   int
		wantLimit  int
		wantOffset int
	}{
		{name: "normal page", page: 2, pageSize: 20, wantLimit: 20, wantOffset: 20},
		{name: "first page", page: 1, pageSize: 10, wantLimit: 10, wantOffset: 0},
		{name: "zero page", page: 0, pageSize: 20, wantLimit: 20, wantOffset: 0},
		{name: "large pageSize", page: 1, pageSize: 200, wantLimit: 100, wantOffset: 0},
		{name: "zero pageSize", page: 1, pageSize: 0, wantLimit: 20, wantOffset: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qs := NewSelect("t").Page(tt.page, tt.pageSize)
			if qs.Limit != tt.wantLimit {
				t.Errorf("Limit = %d, want %d", qs.Limit, tt.wantLimit)
			}
			if qs.Offset != tt.wantOffset {
				t.Errorf("Offset = %d, want %d", qs.Offset, tt.wantOffset)
			}
		})
	}
}

func TestQueryStruct_WithDuckDB(t *testing.T) {
	qs := NewSelect("events").WithDuckDB()
	if !qs.ForceDuckDB {
		t.Error("expected ForceDuckDB=true")
	}
}

func TestQueryStruct_MsgPackRoundTrip(t *testing.T) {
	qs := NewSelect("users", "id", "email").
		Where("status", "eq", "active").
		OrderByDesc("created_at").
		Page(1, 20).
		WithReturning("id")

	data, err := msgpack.Marshal(qs)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded QueryStruct
	if err := msgpack.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Operation != "select" {
		t.Errorf("Operation = %q, want select", decoded.Operation)
	}
	if decoded.Table != "users" {
		t.Errorf("Table = %q, want users", decoded.Table)
	}
	if len(decoded.Filters) != 1 {
		t.Errorf("Filters count = %d, want 1", len(decoded.Filters))
	}
	if decoded.Limit != 20 {
		t.Errorf("Limit = %d, want 20", decoded.Limit)
	}
}

func TestFilter_MsgPackRoundTrip(t *testing.T) {
	f := Filter{Field: "name", Operator: "like", Value: "%alice%"}
	data, err := msgpack.Marshal(f)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	var decoded Filter
	if err := msgpack.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if decoded.Field != "name" || decoded.Operator != "like" {
		t.Errorf("round-trip failed: %+v", decoded)
	}
}

func TestResult_MsgPackRoundTrip(t *testing.T) {
	r := Result{
		Columns: []string{"id", "name"},
		Rows:    [][]interface{}{{"1", "alice"}, {"2", "bob"}},
		Total:   2,
	}
	data, err := msgpack.Marshal(r)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	var decoded Result
	if err := msgpack.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if decoded.Total != 2 {
		t.Errorf("Total = %d, want 2", decoded.Total)
	}
}

func TestNewClient(t *testing.T) {
	// nil NATS client should not panic during creation
	c := NewClient(nil, WithTimeout(10000000000)) // 10s
	if c == nil {
		t.Error("NewClient returned nil")
	}
	if c.timeout != 10000000000 {
		t.Errorf("timeout not set correctly")
	}
}
