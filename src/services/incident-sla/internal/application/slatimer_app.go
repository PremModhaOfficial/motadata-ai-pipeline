// Package application provides SLA timer use case orchestration.
// [traces-to: US-INC-05.1.01]
// [traces-to: US-INC-05.1.02]
// [traces-to: US-INC-05.1.03]
// [traces-to: US-INC-05.1.04]
// [traces-to: US-INC-05.1.05]
// [traces-to: US-INC-05.1.06]
// [traces-to: US-INC-05.2.01]
// [traces-to: US-INC-05.2.02]
// [traces-to: US-INC-05.2.03]
// [traces-to: US-INC-05.2.04]
// [traces-to: US-INC-05.2.05]
// [traces-to: US-INC-05.2.06]
// [traces-to: US-INC-05.2.07]
// [traces-to: US-INC-05.2.08]
// [traces-to: US-INC-05.2.09]
// [traces-to: US-INC-05.2.10]
package application

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
	"github.com/motadata/platform/services/incident-sla/internal/ports"
)

// SLATimerAppService orchestrates SLA timer use cases including the ticker.
type SLATimerAppService struct {
	pool      *pgxpool.Pool
	timers    ports.SLATimerStorer
	targets   ports.SLATargetStorer
	schedules ports.BusinessHoursStorer
	holidays  ports.HolidayStorer
	escRules  ports.EscalationRuleStorer
	escLevels ports.EscalationLevelStorer
	publisher ports.EventPublisher
}

// NewSLATimerAppService creates a new SLATimerAppService.
func NewSLATimerAppService(
	pool *pgxpool.Pool,
	timers ports.SLATimerStorer,
	targets ports.SLATargetStorer,
	publisher ports.EventPublisher,
) *SLATimerAppService {
	return &SLATimerAppService{
		pool:      pool,
		timers:    timers,
		targets:   targets,
		publisher: publisher,
	}
}

// SetScheduleRepos sets the business hours and holiday repos for calculation.
func (s *SLATimerAppService) SetScheduleRepos(schedules ports.BusinessHoursStorer, holidays ports.HolidayStorer) {
	s.schedules = schedules
	s.holidays = holidays
}

// SetEscalationRepos sets the escalation repos for escalation execution.
func (s *SLATimerAppService) SetEscalationRepos(rules ports.EscalationRuleStorer, levels ports.EscalationLevelStorer) {
	s.escRules = rules
	s.escLevels = levels
}

// GetByIncident retrieves the SLA timer for an incident and type.
// [traces-to: US-INC-05.1.05]
func (s *SLATimerAppService) GetByIncident(ctx context.Context, schemaName string, incidentID uuid.UUID, slaType string) (*domain.SLATimer, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return nil, err
	}

	timer, err := s.timers.GetByIncident(ctx, tx, incidentID, slaType)
	if err != nil {
		return nil, err
	}

	tx.Commit(ctx)
	return timer, nil
}

// TimerStatusView contains timer status with indicator for API responses.
type TimerStatusView struct {
	*domain.SLATimer
	Indicator      string `json:"indicator"`
	PercentElapsed int    `json:"percent_elapsed"`
	RemainingSeconds int  `json:"remaining_seconds"`
}

// GetTimerStatus returns an enriched timer status with indicator.
// [traces-to: US-INC-05.2.06]
func (s *SLATimerAppService) GetTimerStatus(ctx context.Context, schemaName string, incidentID uuid.UUID, slaType string) (*TimerStatusView, error) {
	timer, err := s.GetByIncident(ctx, schemaName, incidentID, slaType)
	if err != nil {
		return nil, err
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

	return &TimerStatusView{
		SLATimer:         timer,
		Indicator:        domain.StatusIndicator(elapsed, timer.TargetSeconds),
		PercentElapsed:   pctElapsed,
		RemainingSeconds: remaining,
	}, nil
}

// HandleIncidentCreated creates SLA timers for a newly created incident.
// Creates both response and resolution timers if targets are configured.
// [traces-to: US-INC-05.2.01]
func (s *SLATimerAppService) HandleIncidentCreated(ctx context.Context, schemaName, tenantID string, incidentID uuid.UUID, priority string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return err
	}

	now := time.Now().UTC()
	slaTypes := []string{domain.SLATypeResponse, domain.SLATypeResolution}

	for _, slaType := range slaTypes {
		target, err := s.targets.GetByPriorityAndType(ctx, tx, priority, slaType)
		if err != nil {
			slog.Debug("no SLA target configured", "priority", priority, "sla_type", slaType)
			continue
		}

		dueAt := now.Add(time.Duration(target.TargetSeconds) * time.Second)

		timer := &domain.SLATimer{
			ID:              uuid.New(),
			CreatedAt:       now,
			UpdatedAt:       now,
			CreatedBy:       uuid.Nil,
			UpdatedBy:       uuid.Nil,
			Version:         1,
			IncidentID:      incidentID,
			SLAType:         slaType,
			TargetSeconds:   target.TargetSeconds,
			ScheduleID:      target.ScheduleID,
			Priority:        priority,
			TimerStatus:     domain.TimerStatusRunning,
			ElapsedSeconds:  0,
			LastStartedAt:   &now,
			StartedAt:       &now,
			DueAt:           &dueAt,
		}

		if err := s.timers.Create(ctx, tx, timer); err != nil {
			return fmt.Errorf("create timer for %s: %w", slaType, err)
		}
	}

	return tx.Commit(ctx)
}

// HandleStatusChanged pauses/resumes timers based on incident status changes.
// [traces-to: US-INC-05.2.02]
func (s *SLATimerAppService) HandleStatusChanged(ctx context.Context, schemaName, tenantID string, incidentID uuid.UUID, newStatus string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return err
	}

	now := time.Now().UTC()
	slaTypes := []string{domain.SLATypeResponse, domain.SLATypeResolution}

	for _, slaType := range slaTypes {
		timer, err := s.timers.GetByIncident(ctx, tx, incidentID, slaType)
		if err != nil {
			continue // No timer for this type
		}

		// Terminal statuses: skip.
		if timer.TimerStatus == domain.TimerStatusMet || timer.TimerStatus == domain.TimerStatusBreached {
			continue
		}

		switch newStatus {
		case "pending", "waiting_on_customer", "waiting_on_vendor":
			// Pause the timer.
			if timer.TimerStatus == domain.TimerStatusRunning {
				elapsed := s.calculateCurrentElapsed(timer)
				timer.ElapsedSeconds = elapsed
				timer.TimerStatus = domain.TimerStatusPaused
				timer.PausedAt = &now
				timer.UpdatedAt = now
				if err := s.timers.Update(ctx, tx, timer); err != nil {
					return fmt.Errorf("pause timer: %w", err)
				}
			}

		case "in_progress", "open", "new":
			// Resume the timer.
			if timer.TimerStatus == domain.TimerStatusPaused {
				timer.TimerStatus = domain.TimerStatusRunning
				timer.LastStartedAt = &now
				timer.PausedAt = nil
				timer.UpdatedAt = now
				if err := s.timers.Update(ctx, tx, timer); err != nil {
					return fmt.Errorf("resume timer: %w", err)
				}
			}

		case "resolved", "closed":
			// Mark as met if not already breached.
			if timer.TimerStatus == domain.TimerStatusRunning || timer.TimerStatus == domain.TimerStatusPaused {
				elapsed := s.calculateCurrentElapsed(timer)
				timer.ElapsedSeconds = elapsed
				if elapsed >= timer.TargetSeconds {
					timer.TimerStatus = domain.TimerStatusBreached
					timer.BreachedAt = &now
				} else {
					timer.TimerStatus = domain.TimerStatusMet
					timer.MetAt = &now
				}
				timer.UpdatedAt = now
				if err := s.timers.Update(ctx, tx, timer); err != nil {
					return fmt.Errorf("close timer: %w", err)
				}
			}

		case "cancelled":
			// Cancel the timer - just mark it as met (cancelled = no longer relevant).
			timer.TimerStatus = domain.TimerStatusMet
			timer.MetAt = &now
			timer.UpdatedAt = now
			if err := s.timers.Update(ctx, tx, timer); err != nil {
				return fmt.Errorf("cancel timer: %w", err)
			}
		}
	}

	return tx.Commit(ctx)
}

// HandlePriorityChanged recalculates timers when incident priority changes.
// [traces-to: US-INC-05.2.09]
func (s *SLATimerAppService) HandlePriorityChanged(ctx context.Context, schemaName, tenantID string, incidentID uuid.UUID, newPriority string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return err
	}

	now := time.Now().UTC()
	slaTypes := []string{domain.SLATypeResponse, domain.SLATypeResolution}

	for _, slaType := range slaTypes {
		timer, err := s.timers.GetByIncident(ctx, tx, incidentID, slaType)
		if err != nil {
			continue
		}

		// Skip terminal states.
		if timer.TimerStatus == domain.TimerStatusMet || timer.TimerStatus == domain.TimerStatusBreached {
			continue
		}

		// Look up new target for the new priority.
		newTarget, err := s.targets.GetByPriorityAndType(ctx, tx, newPriority, slaType)
		if err != nil {
			slog.Debug("no SLA target for new priority", "priority", newPriority, "sla_type", slaType)
			continue
		}

		// Update the timer with new target, keeping elapsed time.
		elapsed := s.calculateCurrentElapsed(timer)
		timer.TargetSeconds = newTarget.TargetSeconds
		timer.ScheduleID = newTarget.ScheduleID
		timer.Priority = newPriority
		timer.ElapsedSeconds = elapsed
		timer.LastStartedAt = &now
		dueAt := now.Add(time.Duration(newTarget.TargetSeconds-elapsed) * time.Second)
		timer.DueAt = &dueAt
		timer.UpdatedAt = now

		if err := s.timers.Update(ctx, tx, timer); err != nil {
			return fmt.Errorf("recalculate timer: %w", err)
		}
	}

	return tx.Commit(ctx)
}

// Tick evaluates all running timers and processes breaches/escalations.
// Called by the ticker goroutine every 30 seconds.
// [traces-to: US-INC-05.2.04]
// [traces-to: US-INC-05.2.05]
// [traces-to: US-INC-05.4.01]
func (s *SLATimerAppService) Tick(ctx context.Context, schemaName, tenantID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := setSearchPath(ctx, tx, schemaName); err != nil {
		return err
	}

	timers, err := s.timers.ListRunning(ctx, tx)
	if err != nil {
		return fmt.Errorf("list running timers: %w", err)
	}

	now := time.Now().UTC()

	for _, timer := range timers {
		elapsed := s.calculateCurrentElapsed(timer)

		pctElapsed := 0
		if timer.TargetSeconds > 0 {
			pctElapsed = (elapsed * 100) / timer.TargetSeconds
		}

		// Check breach.
		if elapsed >= timer.TargetSeconds {
			timer.TimerStatus = domain.TimerStatusBreached
			timer.BreachedAt = &now
			timer.ElapsedSeconds = elapsed
			timer.UpdatedAt = now

			if err := s.timers.Update(ctx, tx, timer); err != nil {
				slog.Error("failed to update breached timer", "timer_id", timer.ID, "error", err)
				continue
			}

			// Publish breach event.
			if s.publisher != nil {
				_ = s.publisher.PublishSLABreached(ctx, tenantID, timer.IncidentID, timer.SLAType)
			}
			continue
		}

		// Check thresholds and publish warnings.
		if s.publisher != nil {
			if pctElapsed >= 90 {
				_ = s.publisher.PublishThresholdWarning(ctx, tenantID, timer.IncidentID, timer.SLAType, pctElapsed)
			} else if pctElapsed >= 75 {
				_ = s.publisher.PublishThresholdWarning(ctx, tenantID, timer.IncidentID, timer.SLAType, pctElapsed)
			}
		}
	}

	return tx.Commit(ctx)
}

// calculateCurrentElapsed computes total elapsed seconds for a timer,
// including time since last_started_at if the timer is currently running.
// [traces-to: US-INC-05.1.02]
func (s *SLATimerAppService) calculateCurrentElapsed(timer *domain.SLATimer) int {
	elapsed := timer.ElapsedSeconds
	if timer.TimerStatus == domain.TimerStatusRunning && timer.LastStartedAt != nil {
		additionalSeconds := int(time.Since(*timer.LastStartedAt).Seconds())
		if additionalSeconds < 0 {
			additionalSeconds = 0
		}
		elapsed += additionalSeconds
	}
	return elapsed
}
