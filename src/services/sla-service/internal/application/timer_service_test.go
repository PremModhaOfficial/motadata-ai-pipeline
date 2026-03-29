// Package application tests for TimerRuntimeService.
// [traces-to: US-INC-05.2.01/TS-02, US-INC-05.2.02/TS-02, US-INC-05.2.03/TS-02]
// [traces-to: US-INC-05.2.04/TS-02, US-INC-05.2.05/TS-02, US-INC-05.2.06/TS-02]
// [traces-to: US-INC-05.2.07/TS-02, US-INC-05.2.08/TS-02, US-INC-05.2.09/TS-02]
// [traces-to: US-INC-05.2.10/TS-02]
package application

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/services/sla-service/internal/domain"
)

// mockTimerRepo is a mock for SLATimerRepository
type mockTimerRepo struct {
	createFn       func(ctx context.Context, t string, d map[string]interface{}) ([]byte, error)
	getByIncFn     func(ctx context.Context, t, iid string) ([]byte, error)
	updateFn       func(ctx context.Context, t, id string, d map[string]interface{}, v int) ([]byte, error)
	listRunningFn  func(ctx context.Context, t string) ([]byte, error)
	lastCreateData map[string]interface{}
}

func (m *mockTimerRepo) Create(ctx context.Context, t string, d map[string]interface{}) ([]byte, error) {
	m.lastCreateData = d
	if m.createFn != nil {
		return m.createFn(ctx, t, d)
	}
	return emptyResult()
}
func (m *mockTimerRepo) GetByIncident(ctx context.Context, t, iid string) ([]byte, error) {
	if m.getByIncFn != nil {
		return m.getByIncFn(ctx, t, iid)
	}
	return emptyResult()
}
func (m *mockTimerRepo) Update(ctx context.Context, t, id string, d map[string]interface{}, v int) ([]byte, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, t, id, d, v)
	}
	return emptyResult()
}
func (m *mockTimerRepo) ListRunning(ctx context.Context, t string) ([]byte, error) {
	if m.listRunningFn != nil {
		return m.listRunningFn(ctx, t)
	}
	return emptyResult()
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func makeTimerRuntime(timerRepo *mockTimerRepo, policyRepo *mockPolicyRepo, targetRepo *mockTargetRepo, escRepo *mockEscRepo, pub *mockPublisher) *TimerRuntimeService {
	return NewTimerRuntimeService(timerRepo, policyRepo, targetRepo, escRepo, pub, nil, newTestLogger())
}

func TestTimerRuntime_HandleIncidentCreated_NoDefaultPolicy(t *testing.T) {
	// [traces-to: US-INC-05.2.01/TS-02]
	svc := makeTimerRuntime(&mockTimerRepo{}, &mockPolicyRepo{}, &mockTargetRepo{}, &mockEscRepo{}, &mockPublisher{})

	event := domain.IncidentCreatedEvent{
		IncidentID: "inc-1",
		Priority:   "P1",
		TenantID:   "tenant-1",
	}
	data, _ := msgpack.Marshal(event)

	err := svc.HandleIncidentCreated(context.Background(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestTimerRuntime_HandleIncidentCreated_CreatesTimers(t *testing.T) {
	// [traces-to: US-INC-05.2.01/TS-02, US-INC-05.2.02/TS-02, US-INC-05.2.10/TS-02]
	createCount := 0
	timerRepo := &mockTimerRepo{
		createFn: func(_ context.Context, _ string, _ map[string]interface{}) ([]byte, error) {
			createCount++
			return emptyResult()
		},
	}
	policyRepo := &mockPolicyRepo{
		getDefaultFn: func(_ context.Context, _ string) ([]byte, error) {
			return resultWithRow([]string{"id", "name", "is_active", "version"}, []interface{}{"pol-1", "Default", true, 1})
		},
	}
	targetRepo := &mockTargetRepo{
		getByPPFn: func(_ context.Context, _, _, _ string) ([]byte, error) {
			return resultWithRow(
				[]string{"id", "response_time_minutes", "resolution_time_minutes", "warning_threshold_pct", "version"},
				[]interface{}{"target-1", 30, 240, 80, 1},
			)
		},
	}
	pub := &mockPublisher{}
	svc := makeTimerRuntime(timerRepo, policyRepo, targetRepo, &mockEscRepo{}, pub)

	event := domain.IncidentCreatedEvent{
		IncidentID: "inc-1",
		Priority:   "P1",
		TenantID:   "tenant-1",
		CreatedAt:  time.Now().UTC().Format(time.RFC3339),
	}
	data, _ := msgpack.Marshal(event)

	err := svc.HandleIncidentCreated(context.Background(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should create 2 timers: response + resolution
	if createCount != 2 {
		t.Errorf("expected 2 timer creates, got %d", createCount)
	}
	// Should publish 2 started events
	if len(pub.events) != 2 {
		t.Errorf("expected 2 events, got %d", len(pub.events))
	}
}

func TestTimerRuntime_HandleIncidentCreated_Idempotent(t *testing.T) {
	// [traces-to: US-INC-05.2.01/TS-02]
	timerRepo := &mockTimerRepo{
		getByIncFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return resultWithRow([]string{"id"}, []interface{}{"existing-timer"})
		},
	}
	svc := makeTimerRuntime(timerRepo, &mockPolicyRepo{}, &mockTargetRepo{}, &mockEscRepo{}, &mockPublisher{})

	event := domain.IncidentCreatedEvent{
		IncidentID: "inc-1",
		Priority:   "P1",
		TenantID:   "tenant-1",
	}
	data, _ := msgpack.Marshal(event)

	err := svc.HandleIncidentCreated(context.Background(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should not create new timers because existing timers found
}

func TestTimerRuntime_HandleStatusChanged_PauseOnHold(t *testing.T) {
	// [traces-to: US-INC-05.2.04/TS-02, US-INC-05.2.05/TS-02]
	updated := false
	timerRepo := &mockTimerRepo{
		getByIncFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return resultWithRow(
				[]string{"id", "state", "version", "timer_type", "incident_id"},
				[]interface{}{"timer-1", domain.TimerRunning, 1, "response", "inc-1"},
			)
		},
		updateFn: func(_ context.Context, _, _ string, d map[string]interface{}, _ int) ([]byte, error) {
			if d["state"] == domain.TimerPaused {
				updated = true
			}
			return emptyResult()
		},
	}
	pub := &mockPublisher{}
	svc := makeTimerRuntime(timerRepo, &mockPolicyRepo{}, &mockTargetRepo{}, &mockEscRepo{}, pub)

	event := domain.IncidentStatusChangedEvent{
		IncidentID: "inc-1",
		OldStatus:  "open",
		NewStatus:  "on_hold",
		TenantID:   "tenant-1",
	}
	data, _ := msgpack.Marshal(event)

	err := svc.HandleStatusChanged(context.Background(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !updated {
		t.Error("expected timer to be paused")
	}
	if len(pub.events) < 1 {
		t.Error("expected pause event to be published")
	}
}

func TestTimerRuntime_HandleStatusChanged_ResumeFromHold(t *testing.T) {
	// [traces-to: US-INC-05.2.05/TS-02]
	resumed := false
	timerRepo := &mockTimerRepo{
		getByIncFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return resultWithRow(
				[]string{"id", "state", "version", "timer_type", "incident_id"},
				[]interface{}{"timer-1", domain.TimerPaused, 2, "response", "inc-1"},
			)
		},
		updateFn: func(_ context.Context, _, _ string, d map[string]interface{}, _ int) ([]byte, error) {
			if d["state"] == domain.TimerRunning {
				resumed = true
			}
			return emptyResult()
		},
	}
	pub := &mockPublisher{}
	svc := makeTimerRuntime(timerRepo, &mockPolicyRepo{}, &mockTargetRepo{}, &mockEscRepo{}, pub)

	event := domain.IncidentStatusChangedEvent{
		IncidentID: "inc-1",
		OldStatus:  "on_hold",
		NewStatus:  "open",
		TenantID:   "tenant-1",
	}
	data, _ := msgpack.Marshal(event)

	err := svc.HandleStatusChanged(context.Background(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resumed {
		t.Error("expected timer to be resumed")
	}
}

func TestTimerRuntime_HandleStatusChanged_CompleteOnResolved(t *testing.T) {
	// [traces-to: US-INC-05.2.09/TS-02]
	completed := false
	timerRepo := &mockTimerRepo{
		getByIncFn: func(_ context.Context, _, _ string) ([]byte, error) {
			return resultWithRow(
				[]string{"id", "state", "version", "timer_type", "incident_id"},
				[]interface{}{"timer-1", domain.TimerRunning, 1, "resolution", "inc-1"},
			)
		},
		updateFn: func(_ context.Context, _, _ string, d map[string]interface{}, _ int) ([]byte, error) {
			if d["state"] == domain.TimerCompleted {
				completed = true
			}
			return emptyResult()
		},
	}
	svc := makeTimerRuntime(timerRepo, &mockPolicyRepo{}, &mockTargetRepo{}, &mockEscRepo{}, &mockPublisher{})

	event := domain.IncidentStatusChangedEvent{
		IncidentID: "inc-1",
		OldStatus:  "open",
		NewStatus:  "resolved",
		TenantID:   "tenant-1",
	}
	data, _ := msgpack.Marshal(event)

	err := svc.HandleStatusChanged(context.Background(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !completed {
		t.Error("expected timer to be completed")
	}
}

func TestTimerRuntime_Tick_BreachDetection(t *testing.T) {
	// [traces-to: US-INC-05.2.07/TS-02]
	breached := false
	startedAt := time.Now().UTC().Add(-300 * time.Minute).Format(time.RFC3339)
	timerRepo := &mockTimerRepo{
		listRunningFn: func(_ context.Context, _ string) ([]byte, error) {
			res := dal.Result{
				Columns: []string{"id", "incident_id", "target_id", "timer_type", "state", "elapsed_minutes", "target_minutes", "started_at", "version", "warning_pct", "warning_notified"},
				Rows: [][]interface{}{
					{"timer-1", "inc-1", "target-1", "resolution", domain.TimerRunning, 200, 240, startedAt, 1, 80, false},
				},
				Total: 1,
			}
			data, _ := msgpack.Marshal(res)
			return data, nil
		},
		updateFn: func(_ context.Context, _, _ string, d map[string]interface{}, _ int) ([]byte, error) {
			if d["state"] == domain.TimerBreached {
				breached = true
			}
			return emptyResult()
		},
	}
	pub := &mockPublisher{}
	svc := makeTimerRuntime(timerRepo, &mockPolicyRepo{}, &mockTargetRepo{}, &mockEscRepo{}, pub)

	err := svc.Tick(context.Background(), "tenant-1")
	if err != nil {
		t.Fatalf("Tick() error: %v", err)
	}
	if !breached {
		t.Error("expected timer to be breached")
	}
}

func TestTimerRuntime_Tick_WarningThreshold(t *testing.T) {
	// [traces-to: US-INC-05.2.08/TS-02]
	// Timer with 192/240 minutes elapsed (80%) should trigger warning
	startedAt := time.Now().UTC().Add(-192 * time.Minute).Format(time.RFC3339)
	warningNotified := false
	timerRepo := &mockTimerRepo{
		listRunningFn: func(_ context.Context, _ string) ([]byte, error) {
			res := dal.Result{
				Columns: []string{"id", "incident_id", "target_id", "timer_type", "state", "elapsed_minutes", "target_minutes", "started_at", "version", "warning_pct", "warning_notified"},
				Rows: [][]interface{}{
					{"timer-1", "inc-1", "target-1", "resolution", domain.TimerRunning, 100, 240, startedAt, 1, 80, false},
				},
				Total: 1,
			}
			data, _ := msgpack.Marshal(res)
			return data, nil
		},
		updateFn: func(_ context.Context, _, _ string, d map[string]interface{}, _ int) ([]byte, error) {
			if wn, ok := d["warning_notified"]; ok && wn == true {
				warningNotified = true
			}
			return emptyResult()
		},
	}
	pub := &mockPublisher{}
	svc := makeTimerRuntime(timerRepo, &mockPolicyRepo{}, &mockTargetRepo{}, &mockEscRepo{}, pub)

	err := svc.Tick(context.Background(), "tenant-1")
	if err != nil {
		t.Fatalf("Tick() error: %v", err)
	}
	if !warningNotified {
		t.Error("expected warning_notified to be set")
	}
}

func TestTimerRuntime_HandleIncidentCreated_EmptyData(t *testing.T) {
	// [traces-to: US-INC-05.2.01/TS-02]
	svc := makeTimerRuntime(&mockTimerRepo{}, &mockPolicyRepo{}, &mockTargetRepo{}, &mockEscRepo{}, &mockPublisher{})
	// Empty event should be handled gracefully
	event := domain.IncidentCreatedEvent{}
	data, _ := msgpack.Marshal(event)
	err := svc.HandleIncidentCreated(context.Background(), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSLATimer_RemainingMinutes(t *testing.T) {
	// [traces-to: US-INC-05.2.06/TS-01]
	timer := &domain.SLATimer{TargetMinutes: 240, ElapsedMinutes: 100}
	if timer.RemainingMinutes() != 140 {
		t.Errorf("RemainingMinutes() = %d, want 140", timer.RemainingMinutes())
	}

	timer2 := &domain.SLATimer{TargetMinutes: 240, ElapsedMinutes: 300}
	if timer2.RemainingMinutes() != 0 {
		t.Errorf("RemainingMinutes() = %d, want 0", timer2.RemainingMinutes())
	}
}

func TestSLATimer_PercentElapsed(t *testing.T) {
	// [traces-to: US-INC-05.2.06/TS-01]
	timer := &domain.SLATimer{TargetMinutes: 240, ElapsedMinutes: 120}
	if timer.PercentElapsed() != 50 {
		t.Errorf("PercentElapsed() = %d, want 50", timer.PercentElapsed())
	}
}

func TestSLATimer_IsWarningThresholdReached(t *testing.T) {
	// [traces-to: US-INC-05.2.08/TS-01]
	timer := &domain.SLATimer{TargetMinutes: 240, ElapsedMinutes: 200, WarningPct: 80}
	if !timer.IsWarningThresholdReached() {
		t.Error("expected warning threshold to be reached at 83%")
	}

	timer2 := &domain.SLATimer{TargetMinutes: 240, ElapsedMinutes: 100, WarningPct: 80}
	if timer2.IsWarningThresholdReached() {
		t.Error("expected warning threshold NOT to be reached at 41%")
	}
}
