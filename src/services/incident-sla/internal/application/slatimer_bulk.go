// Package application provides bulk SLA timer status queries.
// [traces-to: US-INC-05.2.10]
package application

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
)

// BulkTimerStatus returns status for multiple incidents' timers.
// [traces-to: US-INC-05.2.10]
func (s *SLATimerAppService) BulkTimerStatus(ctx context.Context, schemaName string, incidentIDs []uuid.UUID) ([]json.RawMessage, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	var results []json.RawMessage
	for _, incID := range incidentIDs {
		for _, slaType := range []string{domain.SLATypeResponse, domain.SLATypeResolution} {
			timer, err := s.timers.GetByIncident(ctx, tx, incID, slaType)
			if err != nil {
				continue
			}
			elapsed := s.calculateCurrentElapsed(timer)
			remaining := timer.TargetSeconds - elapsed
			if remaining < 0 {
				remaining = 0
			}
			pctElapsed := 0
			if timer.TargetSeconds > 0 {
				pctElapsed = (elapsed * 100) / timer.TargetSeconds
			}

			view := map[string]any{
				"incident_id":       timer.IncidentID,
				"sla_type":          timer.SLAType,
				"timer_status":      timer.TimerStatus,
				"indicator":         domain.StatusIndicator(elapsed, timer.TargetSeconds),
				"percent_elapsed":   pctElapsed,
				"remaining_seconds": remaining,
				"elapsed_seconds":   elapsed,
				"target_seconds":    timer.TargetSeconds,
			}
			data, _ := json.Marshal(view)
			results = append(results, data)
		}
	}

	tx.Commit(ctx)
	return results, nil
}
