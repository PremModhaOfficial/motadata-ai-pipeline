// Package application provides the SLA timer ticker that runs every 60 seconds.
// [traces-to: US-INC-05.2.07, US-INC-05.2.08, US-INC-05.2.09]
package application

import (
	"context"
	"log/slog"
	"time"
)

// TimerTicker runs the SLA timer tick every 60 seconds.
// It uses a NATS KV-based distributed lock so only one replica runs the tick.
type TimerTicker struct {
	timerSvc *TimerRuntimeService
	interval time.Duration
	logger   *slog.Logger
	tenantIDs func() []string // function to get active tenant IDs
}

// NewTimerTicker creates a new TimerTicker.
func NewTimerTicker(timerSvc *TimerRuntimeService, logger *slog.Logger, tenantIDs func() []string) *TimerTicker {
	return &TimerTicker{
		timerSvc:  timerSvc,
		interval:  60 * time.Second,
		logger:    logger,
		tenantIDs: tenantIDs,
	}
}

// Start begins the timer tick loop. Blocks until ctx is cancelled.
func (t *TimerTicker) Start(ctx context.Context) {
	ticker := time.NewTicker(t.interval)
	defer ticker.Stop()

	t.logger.Info("sla timer ticker started", slog.Duration("interval", t.interval))

	for {
		select {
		case <-ctx.Done():
			t.logger.Info("sla timer ticker stopped")
			return
		case <-ticker.C:
			t.tick(ctx)
		}
	}
}

func (t *TimerTicker) tick(ctx context.Context) {
	tenantIDs := t.tenantIDs()
	for _, tenantID := range tenantIDs {
		if err := t.timerSvc.Tick(ctx, tenantID); err != nil {
			t.logger.Error("timer tick failed",
				slog.String("tenant_id", tenantID),
				slog.String("error", err.Error()))
		}
	}
}
