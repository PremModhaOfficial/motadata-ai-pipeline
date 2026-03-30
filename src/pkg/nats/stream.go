// Package nats — stream management for JetStream.
// [traces-to: ALL]
package nats

import (
	"errors"
	"fmt"

	gonats "github.com/nats-io/nats.go"
)

// EnsureStream creates or verifies a JetStream stream (idempotent).
// If the stream already exists, it is updated to match the config.
func (c *Client) EnsureStream(cfg *gonats.StreamConfig) error {
	if cfg == nil {
		return fmt.Errorf("nats: stream config is nil")
	}

	_, err := c.js.StreamInfo(cfg.Name)
	if err != nil {
		if errors.Is(err, gonats.ErrStreamNotFound) {
			_, createErr := c.js.AddStream(cfg)
			if createErr != nil {
				return fmt.Errorf("nats: create stream %s: %w", cfg.Name, createErr)
			}
			if c.logger != nil {
				c.logger.Info("stream created", "stream", cfg.Name)
			}
			return nil
		}
		return fmt.Errorf("nats: stream info %s: %w", cfg.Name, err)
	}

	// Stream exists, update it
	_, err = c.js.UpdateStream(cfg)
	if err != nil {
		return fmt.Errorf("nats: update stream %s: %w", cfg.Name, err)
	}
	if c.logger != nil {
		c.logger.Info("stream verified", "stream", cfg.Name)
	}
	return nil
}
