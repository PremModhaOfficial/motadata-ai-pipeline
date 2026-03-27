// Package nats provides the hybrid NATS client for inter-service communication.
// Core NATS nc.Request() for synchronous RPC, JetStream js.PublishMsg() for domain events.
// nc.Publish() is FORBIDDEN.
// [traces-to: sdk]
package nats

import (
	"time"

	"github.com/nats-io/nats.go"
)

// NATSOption configures the NATSClient.
type NATSOption func(*natsConfig)

type natsConfig struct {
	url            string
	credentials    string
	tlsCert        string
	tlsKey         string
	reconnectWait  time.Duration
	maxReconnects  int
	natsOptions    []nats.Option
	requestTimeout time.Duration
}

func defaultConfig() *natsConfig {
	return &natsConfig{
		url:            nats.DefaultURL,
		reconnectWait:  2 * time.Second,
		maxReconnects:  60,
		requestTimeout: 5 * time.Second,
	}
}

// WithURL sets the NATS server URL.
func WithURL(url string) NATSOption {
	return func(c *natsConfig) {
		c.url = url
	}
}

// WithCredentials sets the credentials file path for NATS authentication.
func WithCredentials(path string) NATSOption {
	return func(c *natsConfig) {
		c.credentials = path
	}
}

// WithTLS sets TLS certificate and key paths.
func WithTLS(certPath, keyPath string) NATSOption {
	return func(c *natsConfig) {
		c.tlsCert = certPath
		c.tlsKey = keyPath
	}
}

// WithReconnectWait sets the wait time between reconnection attempts.
func WithReconnectWait(d time.Duration) NATSOption {
	return func(c *natsConfig) {
		c.reconnectWait = d
	}
}

// WithMaxReconnects sets the maximum number of reconnection attempts.
func WithMaxReconnects(n int) NATSOption {
	return func(c *natsConfig) {
		c.maxReconnects = n
	}
}

// WithRequestTimeout sets the default timeout for synchronous requests.
func WithRequestTimeout(d time.Duration) NATSOption {
	return func(c *natsConfig) {
		c.requestTimeout = d
	}
}

// WithNATSOptions appends raw nats.Option values for advanced configuration.
func WithNATSOptions(opts ...nats.Option) NATSOption {
	return func(c *natsConfig) {
		c.natsOptions = append(c.natsOptions, opts...)
	}
}

// RequestOption configures individual request calls.
type RequestOption func(*requestConfig)

type requestConfig struct {
	timeout time.Duration
}

// WithTimeout overrides the default request timeout for a single call.
func WithTimeout(d time.Duration) RequestOption {
	return func(c *requestConfig) {
		c.timeout = d
	}
}
