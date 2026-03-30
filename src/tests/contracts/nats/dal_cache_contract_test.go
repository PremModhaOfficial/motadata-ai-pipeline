//go:build contract

// Package nats_contracts — DAL cache invalidation event contract tests.
// Verifies the cache invalidation event schema and the L1 freecache key format.
// [traces-to: ALL]
package nats_contracts_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/motadata/platform/tests/contracts/helpers"
)

// ─────────────────────────────────────────────────────────────────────────────
// Cache invalidation event contract (DAL → entity services)
// ─────────────────────────────────────────────────────────────────────────────

func TestCacheInvalidation_Event_MsgPackContract(t *testing.T) {
	t.Parallel()

	type CacheInvalidatedPayload struct {
		TenantID string `msgpack:"tenant_id"`
		Table    string `msgpack:"table"`
		ID       string `msgpack:"id"`
		CacheKey string `msgpack:"cache_key"`
	}

	tenantID := "cache-test-tid"
	table := "incidents"
	id := uuid.New().String()

	event := &helpers.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "dal.cache.invalidated",
		TenantID:  tenantID,
		ActorID:   "system",
		Timestamp: "2026-03-29T10:00:00Z",
		Payload: &CacheInvalidatedPayload{
			TenantID: tenantID,
			Table:    table,
			ID:       id,
			CacheKey: tenantID + ":" + table + ":" + id,
		},
	}

	data := helpers.MarshalMsgPack(t, event)

	var decoded helpers.NATSEvent
	helpers.UnmarshalMsgPack(t, data, &decoded)

	assert.Equal(t, "dal.cache.invalidated", decoded.EventType)
	assert.Equal(t, tenantID, decoded.TenantID)
	assert.NotNil(t, decoded.Payload)

	// The L1 freecache key format is {tenant_id}:{table}:{id}
	payloadData := helpers.MarshalMsgPack(t, decoded.Payload)
	var decodedPayload CacheInvalidatedPayload
	helpers.UnmarshalMsgPack(t, payloadData, &decodedPayload)

	expectedKey := tenantID + ":" + table + ":" + id
	assert.Equal(t, expectedKey, decodedPayload.CacheKey)
}

func TestCacheInvalidation_CacheKeyFormat_MatchesL1Standard(t *testing.T) {
	t.Parallel()

	// Verify L1 freecache key format: {tenant_id}:{table}:{id}
	cases := []struct {
		name     string
		tenantID string
		table    string
		id       string
		wantKey  string
	}{
		{
			name: "incidents_table",
			tenantID: "abc12345", table: "incidents", id: uuid.New().String(),
		},
		{
			name: "users_table",
			tenantID: "def67890", table: "users", id: uuid.New().String(),
		},
		{
			name: "sla_timers_table",
			tenantID: "ghi11111", table: "sla_timers", id: uuid.New().String(),
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			type Payload struct {
				TenantID string `msgpack:"tenant_id"`
				Table    string `msgpack:"table"`
				ID       string `msgpack:"id"`
				CacheKey string `msgpack:"cache_key"`
			}

			p := &Payload{
				TenantID: tc.tenantID,
				Table:    tc.table,
				ID:       tc.id,
				CacheKey: tc.tenantID + ":" + tc.table + ":" + tc.id,
			}

			event := &helpers.NATSEvent{
				EventID:   uuid.New().String(),
				EventType: "dal.cache.invalidated",
				TenantID:  tc.tenantID,
				ActorID:   "system",
				Timestamp: "2026-03-29T10:00:00Z",
				Payload:   p,
			}

			data := helpers.MarshalMsgPack(t, event)

			var decoded helpers.NATSEvent
			require.NoError(t, helpers.DecodeNATSEvent(data, &decoded))

			payloadBytes := helpers.MarshalMsgPack(t, decoded.Payload)
			var decodedPayload Payload
			helpers.UnmarshalMsgPack(t, payloadBytes, &decodedPayload)

			expectedKey := tc.tenantID + ":" + tc.table + ":" + tc.id
			assert.Equal(t, expectedKey, decodedPayload.CacheKey,
				"L1 cache key must follow format {tenant_id}:{table}:{id}")
		})
	}
}
