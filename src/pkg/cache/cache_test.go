// Package cache tests.
// [traces-to: SDK]
package cache

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewL1Cache(t *testing.T) {
	c := NewL1Cache(1024 * 1024) // 1MB
	require.NotNil(t, c)
	assert.Equal(t, 60, c.ttl)
}

func TestNewL1Cache_WithTTL(t *testing.T) {
	c := NewL1Cache(1024*1024, WithTTL(120))
	assert.Equal(t, 120, c.ttl)
}

func TestKey(t *testing.T) {
	k := Key("tenant-1", "incidents", "uuid-123")
	assert.Equal(t, []byte("tenant-1:incidents:uuid-123"), k)
}

func TestSetAndGet(t *testing.T) {
	ctx := context.Background()
	c := NewL1Cache(1024 * 1024)

	err := c.Set(ctx, "t1", "incidents", "id1", []byte(`{"title":"test"}`))
	require.NoError(t, err)

	data, err := c.Get(ctx, "t1", "incidents", "id1")
	require.NoError(t, err)
	assert.Equal(t, `{"title":"test"}`, string(data))
}

func TestGet_NotFound(t *testing.T) {
	ctx := context.Background()
	c := NewL1Cache(1024 * 1024)

	data, err := c.Get(ctx, "t1", "incidents", "nonexistent")
	require.NoError(t, err)
	assert.Nil(t, data)
}

func TestInvalidate(t *testing.T) {
	ctx := context.Background()
	c := NewL1Cache(1024 * 1024)

	_ = c.Set(ctx, "t1", "incidents", "id1", []byte("data"))
	err := c.Invalidate(ctx, "t1", "incidents", "id1")
	require.NoError(t, err)

	data, err := c.Get(ctx, "t1", "incidents", "id1")
	require.NoError(t, err)
	assert.Nil(t, data)
}

func TestInvalidateTable(t *testing.T) {
	ctx := context.Background()
	c := NewL1Cache(1024 * 1024)

	_ = c.Set(ctx, "t1", "incidents", "id1", []byte("data1"))
	_ = c.Set(ctx, "t1", "incidents", "id2", []byte("data2"))

	err := c.InvalidateTable(ctx, "t1", "incidents")
	require.NoError(t, err)

	assert.Equal(t, int64(0), c.EntryCount())
}

func TestEntryCount(t *testing.T) {
	ctx := context.Background()
	c := NewL1Cache(1024 * 1024)

	assert.Equal(t, int64(0), c.EntryCount())
	_ = c.Set(ctx, "t1", "incidents", "id1", []byte("data"))
	assert.Equal(t, int64(1), c.EntryCount())
}
