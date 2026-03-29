// Package application provides the SLA timer runtime engine.
// [traces-to: US-INC-05.2.01, US-INC-05.2.02, US-INC-05.2.03, US-INC-05.2.04]
// [traces-to: US-INC-05.2.05, US-INC-05.2.06, US-INC-05.2.07, US-INC-05.2.08]
// [traces-to: US-INC-05.2.09, US-INC-05.2.10]
package application

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/sla-service/internal/domain"
	"github.com/motadata/platform/services/sla-service/internal/ports"
)

// TimerRuntimeService manages SLA timer lifecycle and tick processing.
type TimerRuntimeService struct {
	timerRepo  ports.SLATimerRepository
	policyRepo ports.SLAPolicyRepository
	targetRepo ports.SLATargetRepository
	escRepo    ports.EscalationRepository
	pub        ports.EventPublisher
	natsClient *natspkg.Client
	logger     *slog.Logger
}

// NewTimerRuntimeService creates a new TimerRuntimeService.
func NewTimerRuntimeService(
	timerRepo ports.SLATimerRepository,
	policyRepo ports.SLAPolicyRepository,
	targetRepo ports.SLATargetRepository,
	escRepo ports.EscalationRepository,
	pub ports.EventPublisher,
	natsClient *natspkg.Client,
	logger *slog.Logger,
) *TimerRuntimeService {
	return &TimerRuntimeService{
		timerRepo:  timerRepo,
		policyRepo: policyRepo,
		targetRepo: targetRepo,
		escRepo:    escRepo,
		pub:        pub,
		natsClient: natsClient,
		logger:     logger,
	}
}

// HandleIncidentCreated starts SLA timers when an incident is created (CSC-002).
// It looks up the default SLA policy, finds targets for the incident priority,
// and creates response + resolution timers.
func (s *TimerRuntimeService) HandleIncidentCreated(ctx context.Context, data []byte) error {
	var event domain.IncidentCreatedEvent
	if err := msgpack.Unmarshal(data, &event); err != nil {
		return fmt.Errorf("unmarshal incident created: %w", err)
	}
	if event.IncidentID == "" || event.TenantID == "" {
		return nil // idempotent: skip incomplete events
	}

	// Check idempotency: if timers exist for this incident, skip
	existing, _ := s.timerRepo.GetByIncident(ctx, event.TenantID, event.IncidentID)
	if existing != nil {
		var res dal.Result
		if err := msgpack.Unmarshal(existing, &res); err == nil && res.Total > 0 {
			return nil // timers already exist, idempotent
		}
	}

	// Get default SLA policy
	policyResult, err := s.policyRepo.GetDefault(ctx, event.TenantID)
	if err != nil || policyResult == nil || len(policyResult) == 0 {
		return nil // no default policy, skip timer creation
	}

	var policyRes dal.Result
	if err := msgpack.Unmarshal(policyResult, &policyRes); err != nil || policyRes.Total == 0 {
		return nil
	}

	policyID := extractStringFromResult(&policyRes, "id")
	if policyID == "" {
		return nil
	}

	// Get targets for this priority
	priority := event.Priority
	if priority == "" {
		priority = "P3" // default priority
	}

	targetResult, err := s.targetRepo.GetByPolicyAndPriority(ctx, event.TenantID, policyID, priority)
	if err != nil || targetResult == nil {
		return nil // no target for this priority
	}

	var targetRes dal.Result
	if err := msgpack.Unmarshal(targetResult, &targetRes); err != nil || targetRes.Total == 0 {
		return nil
	}

	targetID := extractStringFromResult(&targetRes, "id")
	responseMin := extractIntFromResult(&targetRes, "response_time_minutes")
	resolutionMin := extractIntFromResult(&targetRes, "resolution_time_minutes")
	warningPct := extractIntFromResult(&targetRes, "warning_threshold_pct")
	if warningPct == 0 {
		warningPct = domain.DefaultWarningPct
	}

	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339)

	// Create response timer
	if responseMin > 0 {
		responseTimerID := uuid.New().String()
		timerData := map[string]interface{}{
			"id":               responseTimerID,
			"tenant_id":        event.TenantID,
			"incident_id":      event.IncidentID,
			"target_id":        targetID,
			"timer_type":       domain.TimerTypeResponse,
			"state":            domain.TimerRunning,
			"elapsed_minutes":  0,
			"target_minutes":   responseMin,
			"warning_pct":      warningPct,
			"warning_notified": false,
			"started_at":       nowStr,
			"version":          1,
			"is_deleted":       false,
			"created_at":       nowStr,
			"updated_at":       nowStr,
		}
		if _, err := s.timerRepo.Create(ctx, event.TenantID, timerData); err != nil {
			return fmt.Errorf("create response timer: %w", err)
		}
		s.publishTimerEvent(ctx, event.TenantID, "started", domain.TimerStartedEvent{
			TimerID: responseTimerID, IncidentID: event.IncidentID,
			TimerType: domain.TimerTypeResponse, TenantID: event.TenantID,
		})
	}

	// Create resolution timer
	if resolutionMin > 0 {
		resolutionTimerID := uuid.New().String()
		timerData := map[string]interface{}{
			"id":               resolutionTimerID,
			"tenant_id":        event.TenantID,
			"incident_id":      event.IncidentID,
			"target_id":        targetID,
			"timer_type":       domain.TimerTypeResolution,
			"state":            domain.TimerRunning,
			"elapsed_minutes":  0,
			"target_minutes":   resolutionMin,
			"warning_pct":      warningPct,
			"warning_notified": false,
			"started_at":       nowStr,
			"version":          1,
			"is_deleted":       false,
			"created_at":       nowStr,
			"updated_at":       nowStr,
		}
		if _, err := s.timerRepo.Create(ctx, event.TenantID, timerData); err != nil {
			return fmt.Errorf("create resolution timer: %w", err)
		}
		s.publishTimerEvent(ctx, event.TenantID, "started", domain.TimerStartedEvent{
			TimerID: resolutionTimerID, IncidentID: event.IncidentID,
			TimerType: domain.TimerTypeResolution, TenantID: event.TenantID,
		})
	}

	return nil
}

// HandleStatusChanged processes incident status changes (CSC-004).
// Pauses timers on OnHold, resumes on other statuses, completes on Resolved/Closed.
func (s *TimerRuntimeService) HandleStatusChanged(ctx context.Context, data []byte) error {
	var event domain.IncidentStatusChangedEvent
	if err := msgpack.Unmarshal(data, &event); err != nil {
		return fmt.Errorf("unmarshal status changed: %w", err)
	}
	if event.IncidentID == "" || event.TenantID == "" {
		return nil
	}

	timersBytes, err := s.timerRepo.GetByIncident(ctx, event.TenantID, event.IncidentID)
	if err != nil || timersBytes == nil {
		return nil
	}

	var timersRes dal.Result
	if err := msgpack.Unmarshal(timersBytes, &timersRes); err != nil || timersRes.Total == 0 {
		return nil
	}

	nowStr := time.Now().UTC().Format(time.RFC3339)

	for _, row := range timersRes.Rows {
		timerID, state, version := extractTimerFields(&timersRes, row)
		if timerID == "" {
			continue
		}

		switch {
		case event.NewStatus == "on_hold" && state == domain.TimerRunning:
			// Pause timer
			updateData := map[string]interface{}{
				"state":      domain.TimerPaused,
				"paused_at":  nowStr,
				"updated_at": nowStr,
			}
			if _, err := s.timerRepo.Update(ctx, event.TenantID, timerID, updateData, version); err != nil {
				s.logger.Error("pause timer failed", slog.String("timer_id", timerID), slog.String("error", err.Error()))
			}
			s.publishTimerEvent(ctx, event.TenantID, "paused", domain.TimerPausedEvent{
				TimerID: timerID, IncidentID: event.IncidentID, TenantID: event.TenantID,
			})

		case event.OldStatus == "on_hold" && event.NewStatus != "on_hold" && state == domain.TimerPaused:
			// Resume timer
			updateData := map[string]interface{}{
				"state":      domain.TimerRunning,
				"updated_at": nowStr,
			}
			if _, err := s.timerRepo.Update(ctx, event.TenantID, timerID, updateData, version); err != nil {
				s.logger.Error("resume timer failed", slog.String("timer_id", timerID), slog.String("error", err.Error()))
			}
			s.publishTimerEvent(ctx, event.TenantID, "resumed", domain.TimerResumedEvent{
				TimerID: timerID, IncidentID: event.IncidentID, TenantID: event.TenantID,
			})

		case (event.NewStatus == "resolved" || event.NewStatus == "closed"):
			if state == domain.TimerRunning || state == domain.TimerPaused {
				updateData := map[string]interface{}{
					"state":        domain.TimerCompleted,
					"completed_at": nowStr,
					"updated_at":   nowStr,
				}
				if _, err := s.timerRepo.Update(ctx, event.TenantID, timerID, updateData, version); err != nil {
					s.logger.Error("complete timer failed", slog.String("timer_id", timerID), slog.String("error", err.Error()))
				}
				s.publishTimerEvent(ctx, event.TenantID, "completed", domain.TimerCompletedEvent{
					TimerID: timerID, IncidentID: event.IncidentID, TenantID: event.TenantID,
				})
			}
		}
	}
	return nil
}

// HandleIncidentResolved finalizes timers when an incident is resolved (CSC-007).
func (s *TimerRuntimeService) HandleIncidentResolved(ctx context.Context, data []byte) error {
	var event domain.IncidentResolvedEvent
	if err := msgpack.Unmarshal(data, &event); err != nil {
		return fmt.Errorf("unmarshal incident resolved: %w", err)
	}
	// Delegate to status changed with resolved status
	wrapped := domain.IncidentStatusChangedEvent{
		IncidentID: event.IncidentID,
		OldStatus:  "open",
		NewStatus:  "resolved",
		TenantID:   event.TenantID,
	}
	wrappedData, _ := msgpack.Marshal(wrapped)
	return s.HandleStatusChanged(ctx, wrappedData)
}

// Tick processes all running timers, checking for breach and warning thresholds.
// Called every 60 seconds by the timer ticker goroutine.
func (s *TimerRuntimeService) Tick(ctx context.Context, tenantID string) error {
	runningBytes, err := s.timerRepo.ListRunning(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("list running timers: %w", err)
	}
	if runningBytes == nil || len(runningBytes) == 0 {
		return nil
	}

	var timersRes dal.Result
	if err := msgpack.Unmarshal(runningBytes, &timersRes); err != nil || timersRes.Total == 0 {
		return nil
	}

	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339)

	for _, row := range timersRes.Rows {
		timerID, state, version := extractTimerFields(&timersRes, row)
		if timerID == "" || state != domain.TimerRunning {
			continue
		}

		elapsed := extractIntFromRow(&timersRes, row, "elapsed_minutes")
		target := extractIntFromRow(&timersRes, row, "target_minutes")
		incidentID := extractStringFromRow(&timersRes, row, "incident_id")
		timerType := extractStringFromRow(&timersRes, row, "timer_type")
		startedAtStr := extractStringFromRow(&timersRes, row, "started_at")

		// Calculate new elapsed minutes
		startedAt, _ := time.Parse(time.RFC3339, startedAtStr)
		if !startedAt.IsZero() {
			elapsed = int(now.Sub(startedAt).Minutes())
		} else {
			elapsed++ // fallback: increment by 1 minute per tick
		}

		updateData := map[string]interface{}{
			"elapsed_minutes": elapsed,
			"updated_at":      nowStr,
		}

		// Check breach
		if elapsed >= target && state == domain.TimerRunning {
			updateData["state"] = domain.TimerBreached
			updateData["breached_at"] = nowStr
			if _, err := s.timerRepo.Update(ctx, tenantID, timerID, updateData, version); err != nil {
				s.logger.Error("breach timer failed", slog.String("timer_id", timerID))
				continue
			}
			s.publishTimerEvent(ctx, tenantID, "breached", domain.TimerBreachedEvent{
				TimerID: timerID, IncidentID: incidentID,
				TimerType: timerType, TenantID: tenantID,
			})
			// Evaluate escalation rules on breach
			s.evaluateEscalation(ctx, tenantID, incidentID, timerType, 100)
			continue
		}

		// Check warning threshold
		warningPct := extractIntFromRow(&timersRes, row, "warning_pct")
		if warningPct == 0 {
			warningPct = domain.DefaultWarningPct
		}
		pctElapsed := 0
		if target > 0 {
			pctElapsed = (elapsed * 100) / target
		}

		if pctElapsed >= warningPct {
			// Check warning_notified column
			warningNotified := false
			if wIdx := colIndex(&timersRes, "warning_notified"); wIdx >= 0 && wIdx < len(row) {
				if b, ok := row[wIdx].(bool); ok {
					warningNotified = b
				}
			}
			if !warningNotified {
				updateData["warning_notified"] = true
				s.publishTimerEvent(ctx, tenantID, "warning", domain.TimerWarningEvent{
					TimerID: timerID, IncidentID: incidentID,
					TimerType: timerType, ElapsedMinutes: elapsed,
					TargetMinutes: target, ThresholdPct: warningPct, TenantID: tenantID,
				})
			}
			// Evaluate escalation rules on percentage threshold
			s.evaluateEscalation(ctx, tenantID, incidentID, timerType, pctElapsed)
		}

		// Update elapsed minutes
		if _, err := s.timerRepo.Update(ctx, tenantID, timerID, updateData, version); err != nil {
			s.logger.Error("update timer elapsed failed", slog.String("timer_id", timerID))
		}
	}
	return nil
}

// evaluateEscalation checks escalation rules and triggers matching levels.
func (s *TimerRuntimeService) evaluateEscalation(ctx context.Context, tenantID, incidentID, timerType string, pctElapsed int) {
	// Get escalation rules for the incident's priority
	// For simplicity, we list all active rules and check threshold
	rulesBytes, err := s.escRepo.ListByPolicy(ctx, tenantID, "", 1, 100)
	if err != nil || rulesBytes == nil {
		return
	}

	var rulesRes dal.Result
	if err := msgpack.Unmarshal(rulesBytes, &rulesRes); err != nil || rulesRes.Total == 0 {
		return
	}

	for _, row := range rulesRes.Rows {
		ruleID := extractStringFromRow(&rulesRes, row, "id")
		isActive := true
		if aIdx := colIndex(&rulesRes, "is_active"); aIdx >= 0 && aIdx < len(row) {
			if b, ok := row[aIdx].(bool); ok {
				isActive = b
			}
		}
		if !isActive || ruleID == "" {
			continue
		}

		// Check levels - we read the levels from the rule
		levelsBytes := extractBytesFromRow(&rulesRes, row, "levels")
		if levelsBytes == nil {
			continue
		}
		var levels []domain.EscalationLevel
		if err := msgpack.Unmarshal(levelsBytes, &levels); err != nil {
			continue
		}

		for _, level := range levels {
			shouldTrigger := false
			switch level.ThresholdType {
			case domain.ThresholdTypePercentage:
				shouldTrigger = pctElapsed >= level.ThresholdPct
			case domain.ThresholdTypeOnBreach:
				shouldTrigger = pctElapsed >= 100
			case domain.ThresholdTypePostBreach:
				shouldTrigger = pctElapsed > 100
			}

			if shouldTrigger {
				s.executeEscalationLevel(ctx, tenantID, incidentID, ruleID, level)
			}
		}
	}
}

// executeEscalationLevel executes a single escalation level action.
func (s *TimerRuntimeService) executeEscalationLevel(ctx context.Context, tenantID, incidentID, ruleID string, level domain.EscalationLevel) {
	// Publish escalation triggered event (CSC-008)
	subject := natspkg.BuildEventSubject(tenantID, "sla", "escalation", "triggered")
	_ = s.pub.PublishEvent(ctx, subject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "sla.escalation.triggered",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.EscalationTriggeredEvent{
			RuleID:       ruleID,
			IncidentID:   incidentID,
			TenantID:     tenantID,
			LevelOrder:   level.LevelOrder,
			ActionType:   level.ActionType,
			ActionTarget: level.ActionTarget,
		},
	})

	// Execute action based on type
	switch level.ActionType {
	case domain.ActionTypeReassign:
		// Send reassignment request to incident-service (CSC-009)
		s.sendReassignRequest(ctx, tenantID, incidentID, level)
	case domain.ActionTypeChangeField:
		// Send field change request to incident-service (CSC-010)
		s.sendFieldChangeRequest(ctx, tenantID, incidentID, level)
	}
}

// sendReassignRequest sends a reassignment request via core NATS (CSC-009).
func (s *TimerRuntimeService) sendReassignRequest(ctx context.Context, tenantID, incidentID string, level domain.EscalationLevel) {
	subject := natspkg.BuildRequestSubject(tenantID, "incident", "incident", "assign")
	data, _ := msgpack.Marshal(map[string]interface{}{
		"incident_id": incidentID,
		"assignee_id": level.ActionTarget,
		"reason":      fmt.Sprintf("escalation L%d", level.LevelOrder),
		"tenant_id":   tenantID,
	})
	_, err := s.natsClient.Request(ctx, subject, data, 10*time.Second)
	if err != nil {
		s.logger.Error("escalation reassign failed",
			slog.String("incident_id", incidentID),
			slog.String("error", err.Error()))
	}
}

// sendFieldChangeRequest sends a field change request via core NATS (CSC-010).
func (s *TimerRuntimeService) sendFieldChangeRequest(ctx context.Context, tenantID, incidentID string, level domain.EscalationLevel) {
	subject := natspkg.BuildRequestSubject(tenantID, "incident", "incident", "update")
	data, _ := msgpack.Marshal(map[string]interface{}{
		"incident_id":   incidentID,
		"field_changes": map[string]interface{}{"priority": level.ActionTarget},
		"reason":        fmt.Sprintf("escalation L%d field change", level.LevelOrder),
		"tenant_id":     tenantID,
	})
	_, err := s.natsClient.Request(ctx, subject, data, 10*time.Second)
	if err != nil {
		s.logger.Error("escalation field change failed",
			slog.String("incident_id", incidentID),
			slog.String("error", err.Error()))
	}
}

func (s *TimerRuntimeService) publishTimerEvent(ctx context.Context, tenantID, action string, payload interface{}) {
	subject := natspkg.BuildEventSubject(tenantID, "sla", "timer", action)
	_ = s.pub.PublishEvent(ctx, subject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: fmt.Sprintf("sla.timer.%s", action),
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   payload,
	})
}

// Helper functions for extracting values from dal.Result

func colIndex(res *dal.Result, col string) int {
	for i, c := range res.Columns {
		if c == col {
			return i
		}
	}
	return -1
}

func extractStringFromResult(res *dal.Result, col string) string {
	idx := colIndex(res, col)
	if idx < 0 || len(res.Rows) == 0 || idx >= len(res.Rows[0]) {
		return ""
	}
	if s, ok := res.Rows[0][idx].(string); ok {
		return s
	}
	return ""
}

func extractIntFromResult(res *dal.Result, col string) int {
	idx := colIndex(res, col)
	if idx < 0 || len(res.Rows) == 0 || idx >= len(res.Rows[0]) {
		return 0
	}
	return toInt(res.Rows[0][idx])
}

func extractStringFromRow(res *dal.Result, row []interface{}, col string) string {
	idx := colIndex(res, col)
	if idx < 0 || idx >= len(row) {
		return ""
	}
	if s, ok := row[idx].(string); ok {
		return s
	}
	return ""
}

func extractIntFromRow(res *dal.Result, row []interface{}, col string) int {
	idx := colIndex(res, col)
	if idx < 0 || idx >= len(row) {
		return 0
	}
	return toInt(row[idx])
}

func extractBytesFromRow(res *dal.Result, row []interface{}, col string) []byte {
	idx := colIndex(res, col)
	if idx < 0 || idx >= len(row) {
		return nil
	}
	if b, ok := row[idx].([]byte); ok {
		return b
	}
	return nil
}

func extractTimerFields(res *dal.Result, row []interface{}) (string, string, int) {
	timerID := extractStringFromRow(res, row, "id")
	state := extractStringFromRow(res, row, "state")
	version := extractIntFromRow(res, row, "version")
	return timerID, state, version
}
