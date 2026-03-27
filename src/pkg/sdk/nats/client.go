// [traces-to: sdk]
package nats

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	sdkerrors "github.com/motadata/platform/pkg/sdk/errors"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// NATSClient wraps nats.Conn and jetstream.JetStream for hybrid communication.
// Core NATS nc.Request() for synchronous RPC. JetStream js.PublishMsg() for domain events.
type NATSClient struct {
	nc  *nats.Conn
	js  jetstream.JetStream
	cfg *natsConfig
}

// NewNATSClient connects to NATS and initializes the JetStream context.
func NewNATSClient(ctx context.Context, opts ...NATSOption) (*NATSClient, error) {
	cfg := defaultConfig()
	for _, o := range opts {
		o(cfg)
	}

	natsOpts := []nats.Option{
		nats.ReconnectWait(cfg.reconnectWait),
		nats.MaxReconnects(cfg.maxReconnects),
		nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
			slog.Warn("NATS disconnected", "error", err)
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			slog.Info("NATS reconnected", "url", nc.ConnectedUrl())
		}),
		nats.ClosedHandler(func(nc *nats.Conn) {
			slog.Info("NATS connection closed")
		}),
	}

	if cfg.credentials != "" {
		natsOpts = append(natsOpts, nats.UserCredentials(cfg.credentials))
	}

	natsOpts = append(natsOpts, cfg.natsOptions...)

	nc, err := nats.Connect(cfg.url, natsOpts...)
	if err != nil {
		return nil, fmt.Errorf("nats connect to %s: %w", cfg.url, err)
	}

	js, err := jetstream.New(nc)
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("jetstream init: %w", err)
	}

	return &NATSClient{nc: nc, js: js, cfg: cfg}, nil
}

// Conn returns the underlying nats.Conn. Use sparingly.
func (c *NATSClient) Conn() *nats.Conn {
	return c.nc
}

// JetStream returns the JetStream context. Use sparingly.
func (c *NATSClient) JetStream() jetstream.JetStream {
	return c.js
}

// Request sends a synchronous request via core NATS nc.Request().
// Subject should be fully qualified: tenant.{tid}.{service}.{entity}.request.{action}.
func (c *NATSClient) Request(ctx context.Context, subject string, data []byte, opts ...RequestOption) ([]byte, error) {
	rcfg := &requestConfig{timeout: c.cfg.requestTimeout}
	for _, o := range opts {
		o(rcfg)
	}

	msg := &nats.Msg{
		Subject: subject,
		Data:    data,
	}

	resp, err := c.nc.RequestMsg(msg, rcfg.timeout)
	if err != nil {
		if err == nats.ErrTimeout || err == nats.ErrNoResponders {
			return nil, sdkerrors.Wrap(sdkerrors.ErrTimeout, "NATS_TIMEOUT",
				fmt.Sprintf("request to %s timed out", subject))
		}
		return nil, fmt.Errorf("nats request to %s: %w", subject, err)
	}

	return resp.Data, nil
}

// RequestMsg sends a synchronous request with pre-built message (for header injection).
func (c *NATSClient) RequestMsg(ctx context.Context, msg *nats.Msg, opts ...RequestOption) ([]byte, error) {
	rcfg := &requestConfig{timeout: c.cfg.requestTimeout}
	for _, o := range opts {
		o(rcfg)
	}

	resp, err := c.nc.RequestMsg(msg, rcfg.timeout)
	if err != nil {
		if err == nats.ErrTimeout || err == nats.ErrNoResponders {
			return nil, sdkerrors.Wrap(sdkerrors.ErrTimeout, "NATS_TIMEOUT",
				fmt.Sprintf("request to %s timed out", msg.Subject))
		}
		return nil, fmt.Errorf("nats request to %s: %w", msg.Subject, err)
	}

	return resp.Data, nil
}

// PublishEvent publishes a domain event via JetStream js.PublishMsg().
// Requires msgID for deduplication: {aggregate_id}-{event_type}-{version}.
// NEVER uses nc.Publish() -- that is forbidden.
func (c *NATSClient) PublishEvent(ctx context.Context, subject string, data []byte, msgID string) (*jetstream.PubAck, error) {
	if msgID == "" {
		return nil, sdkerrors.Wrap(sdkerrors.ErrValidation, "MISSING_MSG_ID",
			"message ID required for event deduplication")
	}

	msg := &nats.Msg{
		Subject: subject,
		Data:    data,
		Header:  make(nats.Header),
	}
	msg.Header.Set("Nats-Msg-Id", msgID)

	ack, err := c.js.PublishMsg(ctx, msg)
	if err != nil {
		return nil, fmt.Errorf("jetstream publish to %s: %w", subject, err)
	}

	return ack, nil
}

// QueueSubscribeRequest registers a core NATS queue subscription for RPC handlers.
// Queue group should be: {service}-{handler-name}.
func (c *NATSClient) QueueSubscribeRequest(subject string, queue string, handler nats.MsgHandler) (*nats.Subscription, error) {
	sub, err := c.nc.QueueSubscribe(subject, queue, handler)
	if err != nil {
		return nil, fmt.Errorf("queue subscribe request %s/%s: %w", subject, queue, err)
	}
	slog.Info("registered RPC handler", "subject", subject, "queue", queue)
	return sub, nil
}

// QueueSubscribeEvent registers a JetStream durable queue subscription for event handlers.
// Consumer config: durable, ack-explicit, MaxDeliver=5, AckWait=30s.
func (c *NATSClient) QueueSubscribeEvent(
	ctx context.Context,
	stream string,
	subject string,
	queue string,
	handler jetstream.MessageHandler,
) error {
	cons, err := c.js.CreateOrUpdateConsumer(ctx, stream, jetstream.ConsumerConfig{
		Durable:       queue,
		FilterSubject: subject,
		DeliverPolicy: jetstream.DeliverAllPolicy,
		AckPolicy:     jetstream.AckExplicitPolicy,
		MaxDeliver:    5,
		AckWait:       30_000_000_000, // 30s in nanoseconds
	})
	if err != nil {
		return fmt.Errorf("create consumer %s on %s: %w", queue, stream, err)
	}

	_, err = cons.Consume(handler)
	if err != nil {
		return fmt.Errorf("consume %s on %s: %w", queue, stream, err)
	}

	slog.Info("registered event handler", "stream", stream, "subject", subject, "consumer", queue)
	return nil
}

// EnsureStream creates or updates a JetStream stream (idempotent).
// Called on service startup. Config: WorkQueue retention, 7d max age, 3 replicas.
func (c *NATSClient) EnsureStream(ctx context.Context, cfg jetstream.StreamConfig) error {
	// Set mandatory defaults if not provided.
	if cfg.Retention == 0 {
		cfg.Retention = jetstream.WorkQueuePolicy
	}
	if cfg.MaxAge == 0 {
		cfg.MaxAge = 7 * 24 * 3600_000_000_000 // 7 days in nanoseconds
	}

	_, err := c.js.CreateOrUpdateStream(ctx, cfg)
	if err != nil {
		return fmt.Errorf("ensure stream %s: %w", cfg.Name, err)
	}

	slog.Info("ensured JetStream stream", "name", cfg.Name, "subjects", cfg.Subjects)
	return nil
}

// Drain gracefully drains the NATS connection during shutdown.
// Waits for in-flight messages to complete.
func (c *NATSClient) Drain() error {
	if c.nc == nil {
		return nil
	}
	return c.nc.Drain()
}

// IsConnected returns true if the NATS connection is active.
func (c *NATSClient) IsConnected() bool {
	return c.nc != nil && c.nc.IsConnected()
}

// BuildSubject constructs a NATS subject following the convention:
// tenant.{tenant_id}.{service}.{entity}.{type}.{action}
// where type is "request" or "event".
func BuildSubject(tenantID, service, entity, msgType, action string) string {
	return strings.Join([]string{"tenant", tenantID, service, entity, msgType, action}, ".")
}

// BuildEventSubject is a convenience for building event subjects.
func BuildEventSubject(tenantID, service, entity, action string) string {
	return BuildSubject(tenantID, service, entity, "event", action)
}

// BuildRequestSubject is a convenience for building request subjects.
func BuildRequestSubject(tenantID, service, entity, action string) string {
	return BuildSubject(tenantID, service, entity, "request", action)
}

// BuildStreamConfig creates a standard JetStream stream configuration for a service.
// Stream name should be UPPER_SNAKE_CASE (e.g., "INCIDENT_CORE").
// Subjects filter: tenant.*.{service}.*.event.>
func BuildStreamConfig(streamName, serviceName string) jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:      streamName,
		Subjects:  []string{fmt.Sprintf("tenant.*.%s.*.event.>", serviceName)},
		Retention: jetstream.WorkQueuePolicy,
		MaxAge:    7 * 24 * 3600_000_000_000, // 7 days
		Storage:   jetstream.FileStorage,
		Replicas:  3,
	}
}
