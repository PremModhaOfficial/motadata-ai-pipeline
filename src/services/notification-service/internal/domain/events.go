// Package domain provides domain event types for the notification service.
// [traces-to: ALL]
package domain

// EmailSentEvent is emitted when an email is sent successfully.
type EmailSentEvent struct {
	DeliveryID string `msgpack:"delivery_id"`
	TenantID   string `msgpack:"tenant_id"`
	Recipient  string `msgpack:"recipient"`
}

// EmailFailedEvent is emitted when an email delivery fails.
type EmailFailedEvent struct {
	DeliveryID string `msgpack:"delivery_id"`
	TenantID   string `msgpack:"tenant_id"`
	Error      string `msgpack:"error"`
}
