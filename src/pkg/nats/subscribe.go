// Package nats — subscription management for RPC and events.
// [traces-to: ALL]
package nats

import (
	"context"
	"fmt"
	"log/slog"

	gonats "github.com/nats-io/nats.go"
)

// HandlerFunc is a NATS request handler function.
type HandlerFunc func(ctx context.Context, msg *gonats.Msg)

// JetStreamHandlerFunc is a JetStream event handler function.
type JetStreamHandlerFunc func(ctx context.Context, msg *gonats.Msg) error

// MiddlewareFunc wraps a HandlerFunc with cross-cutting concerns.
type MiddlewareFunc func(HandlerFunc) HandlerFunc

// QueueSubscribe creates a core NATS queue subscription for RPC handlers.
// Uses nc.QueueSubscribe() for load balancing across replicas.
func (c *Client) QueueSubscribe(subject, queue string, handler HandlerFunc, mw ...MiddlewareFunc) (*gonats.Subscription, error) {
	// Apply middleware chain (last applied runs first)
	h := handler
	for i := len(mw) - 1; i >= 0; i-- {
		h = mw[i](h)
	}

	finalHandler := h
	sub, err := c.nc.QueueSubscribe(subject, queue, func(msg *gonats.Msg) {
		ctx := context.Background()
		finalHandler(ctx, msg)
	})
	if err != nil {
		return nil, fmt.Errorf("nats queue subscribe %s: %w", subject, err)
	}

	if c.logger != nil {
		c.logger.Info("subscribed",
			slog.String("subject", subject),
			slog.String("queue", queue),
			slog.String("type", "rpc"),
		)
	}
	return sub, nil
}

// JetStreamQueueSubscribe creates a durable JetStream queue subscription
// for event handlers. Uses js.QueueSubscribe() for durable event consumption.
func (c *Client) JetStreamQueueSubscribe(
	subject, queue string,
	handler JetStreamHandlerFunc,
	opts ...gonats.SubOpt,
) (*gonats.Subscription, error) {
	sub, err := c.js.QueueSubscribe(subject, queue, func(msg *gonats.Msg) {
		ctx := context.Background()
		if handleErr := handler(ctx, msg); handleErr != nil {
			if c.logger != nil {
				c.logger.Error("event handler error",
					slog.String("subject", msg.Subject),
					slog.String("error", handleErr.Error()),
				)
			}
			// NAK so the message is redelivered
			_ = msg.Nak()
			return
		}
		_ = msg.Ack()
	}, opts...)
	if err != nil {
		return nil, fmt.Errorf("nats jetstream subscribe %s: %w", subject, err)
	}

	if c.logger != nil {
		c.logger.Info("subscribed",
			slog.String("subject", subject),
			slog.String("queue", queue),
			slog.String("type", "event"),
		)
	}
	return sub, nil
}
