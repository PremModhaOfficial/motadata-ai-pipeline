// Package domain provides Batch 7 event types for filter presets.
// [traces-to: US-INC-01.3.06, US-INC-01.3.08]
package domain

// FilterPresetCreatedEvent is emitted when a filter preset is saved.
type FilterPresetCreatedEvent struct {
	PresetID string `msgpack:"preset_id"`
	TenantID string `msgpack:"tenant_id"`
	UserID   string `msgpack:"user_id"`
	Name     string `msgpack:"name"`
}

// FilterPresetDeletedEvent is emitted when a filter preset is deleted.
type FilterPresetDeletedEvent struct {
	PresetID string `msgpack:"preset_id"`
	TenantID string `msgpack:"tenant_id"`
	UserID   string `msgpack:"user_id"`
}

// IncidentExportedEvent is emitted when an incident export is created.
type IncidentExportedEvent struct {
	TenantID string `msgpack:"tenant_id"`
	UserID   string `msgpack:"user_id"`
	Format   string `msgpack:"format"`
	Count    int    `msgpack:"count"`
}
