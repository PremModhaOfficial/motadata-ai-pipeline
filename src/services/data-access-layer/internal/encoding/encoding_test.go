// Package encoding tests columnar encoding round-trip.
// [traces-to: ALL]
package encoding

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"
)

func TestEncodeColumnar_BasicRoundTrip(t *testing.T) {
	columns := []string{"id", "name", "status"}
	rows := [][]interface{}{
		{"role-1", "Admin", "active"},
		{"role-2", "Agent", "active"},
		{"role-3", "Requester", "active"},
	}

	data, err := EncodeColumnar(columns, rows, 3)
	require.NoError(t, err)
	assert.NotEmpty(t, data)

	// Decode back — verify columnar structure
	var result ColumnarResult
	err = msgpack.Unmarshal(data, &result)
	require.NoError(t, err)
	assert.Equal(t, columns, result.Columns)
	assert.Equal(t, 3, result.Total)

	// Verify column-oriented data
	require.Len(t, result.Data["id"], 3)
	require.Len(t, result.Data["name"], 3)
	require.Len(t, result.Data["status"], 3)
	assert.Equal(t, "Admin", result.Data["name"][0])
	assert.Equal(t, "role-2", result.Data["id"][1])
	assert.Equal(t, "active", result.Data["status"][2])
}

func TestEncodeColumnar_EmptyRows(t *testing.T) {
	columns := []string{"id", "name"}
	data, err := EncodeColumnar(columns, [][]interface{}{}, 0)
	require.NoError(t, err)

	var result ColumnarResult
	err = msgpack.Unmarshal(data, &result)
	require.NoError(t, err)
	assert.Equal(t, columns, result.Columns)
	assert.Empty(t, result.Data["id"])
	assert.Empty(t, result.Data["name"])
	assert.Equal(t, 0, result.Total)
}

func TestEncodeSingle_SingleRow(t *testing.T) {
	columns := []string{"id", "name", "is_seed"}
	row := []interface{}{"role-1", "Admin", true}

	data, err := EncodeSingle(columns, row)
	require.NoError(t, err)

	var result ColumnarResult
	err = msgpack.Unmarshal(data, &result)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Total)
	assert.Len(t, result.Data["id"], 1)
	assert.Equal(t, true, result.Data["is_seed"][0])
}

func TestEncodeSingle_EmptyRow(t *testing.T) {
	_, err := EncodeSingle([]string{"id"}, []interface{}{})
	assert.Error(t, err)
}

func TestEncodeEmpty(t *testing.T) {
	columns := []string{"id", "name"}
	data, err := EncodeEmpty(columns)
	require.NoError(t, err)

	var result ColumnarResult
	err = msgpack.Unmarshal(data, &result)
	require.NoError(t, err)
	assert.Equal(t, columns, result.Columns)
	assert.Empty(t, result.Data["id"])
	assert.Empty(t, result.Data["name"])
	assert.Equal(t, 0, result.Total)
}

func TestEncodeColumnar_MixedTypes(t *testing.T) {
	columns := []string{"id", "count", "active"}
	rows := [][]interface{}{
		{"item-1", int64(42), true},
		{"item-2", int64(0), false},
	}

	data, err := EncodeColumnar(columns, rows, 2)
	require.NoError(t, err)

	var result ColumnarResult
	err = msgpack.Unmarshal(data, &result)
	require.NoError(t, err)
	assert.Len(t, result.Data["id"], 2)
	assert.Equal(t, int64(42), result.Data["count"][0])
	assert.Equal(t, false, result.Data["active"][1])
}

func TestEncodeColumnar_TotalExceedsRows(t *testing.T) {
	columns := []string{"id"}
	rows := [][]interface{}{{"a"}, {"b"}}

	data, err := EncodeColumnar(columns, rows, 100)
	require.NoError(t, err)

	var result ColumnarResult
	err = msgpack.Unmarshal(data, &result)
	require.NoError(t, err)
	assert.Len(t, result.Data["id"], 2)
	assert.Equal(t, 100, result.Total)
}

func TestEncodeColumnar_VerifyColumnarLayout(t *testing.T) {
	columns := []string{"x", "y"}
	rows := [][]interface{}{
		{1, "a"},
		{2, "b"},
		{3, "c"},
	}

	data, err := EncodeColumnar(columns, rows, 3)
	require.NoError(t, err)

	var result ColumnarResult
	err = msgpack.Unmarshal(data, &result)
	require.NoError(t, err)

	// Data must be stored as map[column] → []values (column-oriented)
	// MsgPack decodes small ints as int8
	assert.Equal(t, []interface{}{int8(1), int8(2), int8(3)}, result.Data["x"])
	assert.Equal(t, []interface{}{"a", "b", "c"}, result.Data["y"])
}
