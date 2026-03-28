// Package application implements SLA timer operations.
// [traces-to: US-INC-05.2.01, US-INC-05.2.02, US-INC-05.2.03, US-INC-05.2.04, US-INC-05.2.05, US-INC-05.2.06, US-INC-05.2.07, US-INC-05.2.08, US-INC-05.2.09, US-INC-05.2.10]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
	"github.com/motadata/platform/services/incident-sla/internal/ports"
)

// SLATimerService orchestrates SLA timer lifecycle.
type SLATimerService struct {
	timerRepo  ports.SLATimerRepository
	targetRepo ports.SLATargetRepository
	bhRepo     ports.BusinessHoursRepository
	calculator *domain.BusinessHoursCalculator
	publisher  ports.SLAPublisher
}

// NewSLATimerService creates a new SLATimerService.
func NewSLATimerService(
	timerRepo ports.SLATimerRepository,
	targetRepo ports.SLATargetRepository,
	bhRepo ports.BusinessHoursRepository,
	publisher ports.SLAPublisher,
) *SLATimerService {
	return &SLATimerService{
		timerRepo:  timerRepo,
		targetRepo: targetRepo,
		bhRepo:     bhRepo,
		calculator: &domain.BusinessHoursCalculator{},
		publisher:  publisher,
	}
}

// CreateTimers creates response and resolution timers for a new incident.
// [traces-to: US-INC-05.2.01]
func (s *SLATimerService) CreateTimers(ctx context.Context, incidentID string, priority domain.Priority) error {
	tenantID, err := tenant.FromContext(ctx)
	if err != nil {
		return fmt.Errorf("create timers: %w", err)
	}

	target, err := s.targetRepo.GetByPriority(ctx, priority)
	if err != nil {
		return fmt.Errorf("create timers: no target for priority %s: %w", priority, err)
	}

	now := time.Now().UTC()

	for _, tt := range []struct {
		timerType domain.TimerType
		minutes   int
	}{
		{domain.TimerResponse, target.ResponseTimeMinutes},
		{domain.TimerResolution, target.ResolutionTimeMinutes},
	} {
		timer := &domain.SLATimer{
			ID:              uuid.New().String(),
			TenantID:        tenantID,
			IncidentID:      incidentID,
			TimerType:       tt.timerType,
			TargetMinutes:   tt.minutes,
			CalculationMode: target.CalculationMode,
			ScheduleID:      target.ScheduleID,
			State:           domain.TimerRunning,
			ElapsedMinutes:  0,
			StartedAt:       now,
			LastTickAt:      now,
			Version:         1,
			CreatedAt:       now,
			UpdatedAt:       now,
		}

		if err := s.timerRepo.Create(ctx, timer); err != nil {
			return fmt.Errorf("create timer %s: %w", tt.timerType, err)
		}

		if s.publisher != nil {
			_ = s.publisher.PublishTimerCreated(ctx, timer)
		}
	}

	return nil
}

// PauseTimers pauses all running timers for an incident.
// [traces-to: US-INC-05.2.03]
func (s *SLATimerService) PauseTimers(ctx context.Context, incidentID string) error {
	timers, err := s.timerRepo.GetByIncident(ctx, incidentID)
	if err != nil {
		return fmt.Errorf("pause timers: %w", err)
	}

	now := time.Now().UTC()
	for i := range timers {
		if timers[i].State != domain.TimerRunning {
			continue
		}
		timers[i].State = domain.TimerPaused
		timers[i].PausedAt = &now
		timers[i].UpdatedAt = now
		timers[i].Version++

		if err := s.timerRepo.Update(ctx, &timers[i]); err != nil {
			return fmt.Errorf("pause timer %s: %w", timers[i].ID, err)
		}

		if s.publisher != nil {
			_ = s.publisher.PublishTimerPaused(ctx, &timers[i])
		}
	}

	return nil
}

// ResumeTimers resumes all paused timers for an incident.
// [traces-to: US-INC-05.2.04]
func (s *SLATimerService) ResumeTimers(ctx context.Context, incidentID string) error {
	timers, err := s.timerRepo.GetByIncident(ctx, incidentID)
	if err != nil {
		return fmt.Errorf("resume timers: %w", err)
	}

	now := time.Now().UTC()
	for i := range timers {
		if timers[i].State != domain.TimerPaused {
			continue
		}
		timers[i].State = domain.TimerRunning
		timers[i].PausedAt = nil
		timers[i].LastTickAt = now
		timers[i].UpdatedAt = now
		timers[i].Version++

		if err := s.timerRepo.Update(ctx, &timers[i]); err != nil {
			return fmt.Errorf("resume timer %s: %w", timers[i].ID, err)
		}

		if s.publisher != nil {
			_ = s.publisher.PublishTimerResumed(ctx, &timers[i])
		}
	}

	return nil
}

// MarkMet marks a specific timer type as met for an incident.
// [traces-to: US-INC-05.2.06]
func (s *SLATimerService) MarkMet(ctx context.Context, incidentID string, timerType domain.TimerType) error {
	timers, err := s.timerRepo.GetByIncident(ctx, incidentID)
	if err != nil {
		return fmt.Errorf("mark met: %w", err)
	}

	now := time.Now().UTC()
	for i := range timers {
		if timers[i].TimerType != timerType || timers[i].State == domain.TimerMet || timers[i].State == domain.TimerBreached {
			continue
		}
		timers[i].State = domain.TimerMet
		timers[i].MetAt = &now
		timers[i].UpdatedAt = now
		timers[i].Version++

		if err := s.timerRepo.Update(ctx, &timers[i]); err != nil {
			return fmt.Errorf("mark met %s: %w", timers[i].ID, err)
		}

		if s.publisher != nil {
			_ = s.publisher.PublishTimerMet(ctx, &timers[i])
		}
	}

	return nil
}

// GetTimerStatus returns the current status of all timers for an incident.
// [traces-to: US-INC-05.2.09]
func (s *SLATimerService) GetTimerStatus(ctx context.Context, incidentID string) ([]domain.TimerStatus, error) {
	timers, err := s.timerRepo.GetByIncident(ctx, incidentID)
	if err != nil {
		return nil, fmt.Errorf("get timer status: %w", err)
	}

	statuses := make([]domain.TimerStatus, 0, len(timers))
	for _, t := range timers {
		remaining := t.TargetMinutes - t.ElapsedMinutes
		if remaining < 0 {
			remaining = 0
		}
		pct := float64(0)
		if t.TargetMinutes > 0 {
			pct = float64(t.ElapsedMinutes) / float64(t.TargetMinutes) * 100
		}

		statuses = append(statuses, domain.TimerStatus{
			TimerType:        t.TimerType,
			State:            t.State,
			TargetMinutes:    t.TargetMinutes,
			ElapsedMinutes:   t.ElapsedMinutes,
			RemainingMinutes: remaining,
			PercentElapsed:   pct,
			BreachedAt:       t.BreachedAt,
			MetAt:            t.MetAt,
		})
	}

	return statuses, nil
}

// Tick is called periodically to update all running timers.
// [traces-to: US-INC-05.2.05, US-INC-05.2.07]
func (s *SLATimerService) Tick(ctx context.Context) error {
	timers, err := s.timerRepo.ListRunning(ctx)
	if err != nil {
		return fmt.Errorf("tick: list running timers: %w", err)
	}

	now := time.Now().UTC()
	for i := range timers {
		timer := &timers[i]

		var schedule *domain.BusinessHoursSchedule
		var holidays []domain.Holiday
		if timer.CalculationMode == domain.CalcBusinessHours && timer.ScheduleID != "" {
			schedule, _ = s.bhRepo.GetByID(ctx, timer.ScheduleID)
			if schedule != nil {
				holidays, _ = s.bhRepo.ListHolidays(ctx, timer.ScheduleID)
			}
		}

		elapsed, err := s.calculator.CalculateElapsed(timer.StartedAt, now, timer.CalculationMode, schedule, holidays)
		if err != nil {
			continue
		}

		timer.ElapsedMinutes = elapsed
		timer.LastTickAt = now
		timer.UpdatedAt = now

		if timer.ElapsedMinutes >= timer.TargetMinutes && timer.State == domain.TimerRunning {
			timer.State = domain.TimerBreached
			timer.BreachedAt = &now
			timer.Version++

			if err := s.timerRepo.Update(ctx, timer); err != nil {
				continue
			}

			if s.publisher != nil {
				_ = s.publisher.PublishTimerBreached(ctx, timer)
			}
			continue
		}

		timer.Version++
		_ = s.timerRepo.Update(ctx, timer)
	}

	return nil
}
