// Package natsadapter contains NATS-specific adapters for the api-gateway.
//
// NOTE: The api-gateway uses the generic HTTP→NATS proxy in adapters/http/proxy.go
// which calls natsClient.ReplyRouter().Request() directly. This package exists
// for any gateway-specific NATS patterns beyond the proxy (e.g., event subscriptions).
//
// [traces-to: api-gateway]
package natsadapter
