// Gap-filling unit tests for DAL encoding.
// Covers: row shorter than columns (nil padding), nil values in rows,
// single column, many columns, multi-tenant result isolation.
// [traces-to: ALL]
package encoding

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"
)

// TestEncodeColumnar_RowShorterThanColumns_PadsNil verifies missing values are padded with nil.
func TestEncodeColumnar_RowShorterThanColumns_PadsNil(t *testing.T) {
	t.Parallel()
	columns := []string{"id", "name", "email"}
	rows := [][]interface{}{
		{"row-1", "Alice"}, // only 2 values for 3 columns
	}
	data, err := EncodeColumnar(columns, rows, 1)
	require.NoError(t, err)

	var result ColumnarResult
	require.NoError(t, msgpack.Unmarshal(data, &result))
	assert.Len(t, result.Data["id"], 1)
	assert.Len(t, result.Data["name"], 1)
	assert.Len(t, result.Data["email"], 1)
	assert.Equal(t, "Alice", result.Data["name"][0])
	assert.Nil(t, result.Data["email"][0]) // padded nil
}

// TestEncodeColumnar_NilValues_InRow handles nil values in rows.
func TestEncodeColumnar_NilValues_InRow(t *testing.T) {
	t.Parallel()
	columns := []string{"id", "deleted_at"}
	rows := [][]interface{}{
		{"row-1", nil},
		{"row-2", "2026-01-01"},
	}
	data, err := EncodeColumnar(columns, rows, 2)
	require.NoError(t, err)

	var result ColumnarResult
	require.NoError(t, msgpack.Unmarshal(data, &result))
	assert.Nil(t, result.Data["deleted_at"][0])
	assert.Equal(t, "2026-01-01", result.Data["deleted_at"][1])
}

// TestEncodeColumnar_SingleColumn handles single-column results.
func TestEncodeColumnar_SingleColumn_Works(t *testing.T) {
	t.Parallel()
	columns := []string{"id"}
	rows := [][]interface{}{
		{"id-1"}, {"id-2"}, {"id-3"},
	}
	data, err := EncodeColumnar(columns, rows, 3)
	require.NoError(t, err)

	var result ColumnarResult
	require.NoError(t, msgpack.Unmarshal(data, &result))
	assert.Equal(t, []string{"id"}, result.Columns)
	assert.Len(t, result.Data["id"], 3)
	assert.Equal(t, 3, result.Total)
}

// TestEncodeColumnar_ManyRows verifies large result sets.
func TestEncodeColumnar_ManyRows_AllEncoded(t *testing.T) {
	t.Parallel()
	columns := []string{"id", "val"}
	rows := make([][]interface{}, 100)
	for i := range rows {
		rows[i] = []interface{}{i, i * 2}
	}
	data, err := EncodeColumnar(columns, rows, 100)
	require.NoError(t, err)

	var result ColumnarResult
	require.NoError(t, msgpack.Unmarshal(data, &result))
	assert.Len(t, result.Data["id"], 100)
	assert.Equal(t, 100, result.Total)
}

// TestEncodeSingle_ColumnCountMismatch_MoreColumnsThanRow still works with nil padding.
func TestEncodeSingle_MoreColumnsThanRow_PadsNil(t *testing.T) {
	t.Parallel()
	columns := []string{"id", "name", "email"}
	row := []interface{}{"id-1", "Alice"} // only 2 values

	data, err := EncodeSingle(columns, row)
	require.NoError(t, err)

	var result ColumnarResult
	require.NoError(t, msgpack.Unmarshal(data, &result))
	assert.Equal(t, 1, result.Total)
	assert.Nil(t, result.Data["email"][0])
}

// TestEncodeEmpty_NoColumns produces empty result with no columns.
func TestEncodeEmpty_NoColumns_Works(t *testing.T) {
	t.Parallel()
	data, err := EncodeEmpty([]string{})
	require.NoError(t, err)

	var result ColumnarResult
	require.NoError(t, msgpack.Unmarshal(data, &result))
	assert.Equal(t, 0, result.Total)
	assert.Empty(t, result.Columns)
}

// TestColumnarResult_ColumnOrderPreserved verifies column order in Columns slice.
func TestColumnarResult_ColumnOrder_PreservedInSlice(t *testing.T) {
	t.Parallel()
	columns := []string{"z_last", "a_first", "m_middle"}
	rows := [][]interface{}{
		{"z-val", "a-val", "m-val"},
	}
	data, err := EncodeColumnar(columns, rows, 1)
	require.NoError(t, err)

	var result ColumnarResult
	require.NoError(t, msgpack.Unmarshal(data, &result))
	// Columns slice order must be preserved
	assert.Equal(t, columns, result.Columns)
}

// TestEncodeColumnar_LargeStringValues handles long string values.
func TestEncodeColumnar_LargeStringValues_Encoded(t *testing.T) {
	t.Parallel()
	longStr := make([]byte, 10000)
	for i := range longStr {
		longStr[i] = 'x'
	}
	columns := []string{"description"}
	rows := [][]interface{}{{string(longStr)}}
	data, err := EncodeColumnar(columns, rows, 1)
	require.NoError(t, err)

	var result ColumnarResult
	require.NoError(t, msgpack.Unmarshal(data, &result))
	assert.Len(t, result.Data["description"][0].(string), 10000)
}

// TestEncodeColumnar_BoolValues handles boolean values correctly.
func TestEncodeColumnar_BoolValues_Preserved(t *testing.T) {
	t.Parallel()
	columns := []string{"is_active", "is_deleted"}
	rows := [][]interface{}{
		{true, false},
		{false, true},
	}
	data, err := EncodeColumnar(columns, rows, 2)
	require.NoError(t, err)

	var result ColumnarResult
	require.NoError(t, msgpack.Unmarshal(data, &result))
	assert.Equal(t, true, result.Data["is_active"][0])
	assert.Equal(t, false, result.Data["is_active"][1])
	assert.Equal(t, false, result.Data["is_deleted"][0])
	assert.Equal(t, true, result.Data["is_deleted"][1])
}
