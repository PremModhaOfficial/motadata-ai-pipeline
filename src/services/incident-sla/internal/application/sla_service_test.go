// Package application tests for incident-sla operations.
// [traces-to: US-INC-05.0.01, US-INC-05.1.01, US-INC-05.1.02, US-INC-05.1.03, US-INC-05.1.05, US-INC-05.2.01, US-INC-05.2.03, US-INC-05.2.04, US-INC-05.2.06, US-INC-05.2.09, US-INC-05.3.01, US-INC-05.3.02, US-INC-05.3.03, US-INC-05.3.04]
package application

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-sla/internal/domain"
)

// --- Mock Business Hours Repo ---

type mockBHRepo struct {
	schedules map[string]*domain.BusinessHoursSchedule
	holidays  map[string][]domain.Holiday
}

func newMockBHRepo() *mockBHRepo {
	return &mockBHRepo{
		schedules: make(map[string]*domain.BusinessHoursSchedule),
		holidays:  make(map[string][]domain.Holiday),
	}
}

func (m *mockBHRepo) Create(_ context.Context, s *domain.BusinessHoursSchedule) error {
	m.schedules[s.ID] = s
	return nil
}
func (m *mockBHRepo) GetByID(_ context.Context, id string) (*domain.BusinessHoursSchedule, error) {
	s, ok := m.schedules[id]
	if !ok {
		return nil, apperrors.NewNotFound("schedule", id)
	}
	return s, nil
}
func (m *mockBHRepo) Update(_ context.Context, s *domain.BusinessHoursSchedule) error {
	m.schedules[s.ID] = s
	return nil
}
func (m *mockBHRepo) Delete(_ context.Context, id string) error {
	delete(m.schedules, id)
	return nil
}
func (m *mockBHRepo) List(_ context.Context) ([]domain.BusinessHoursSchedule, error) {
	var result []domain.BusinessHoursSchedule
	for _, s := range m.schedules {
		result = append(result, *s)
	}
	return result, nil
}
func (m *mockBHRepo) AddHoliday(_ context.Context, h *domain.Holiday) error {
	m.holidays[h.ScheduleID] = append(m.holidays[h.ScheduleID], *h)
	return nil
}
func (m *mockBHRepo) RemoveHoliday(_ context.Context, id string) error {
	return nil
}
func (m *mockBHRepo) ListHolidays(_ context.Context, scheduleID string) ([]domain.Holiday, error) {
	return m.holidays[scheduleID], nil
}

// --- Mock SLA Target Repo ---

type mockTargetRepo struct {
	targets    map[string]*domain.SLATarget
	byPriority map[domain.Priority]*domain.SLATarget
}

func newMockTargetRepo() *mockTargetRepo {
	return &mockTargetRepo{
		targets:    make(map[string]*domain.SLATarget),
		byPriority: make(map[domain.Priority]*domain.SLATarget),
	}
}

func (m *mockTargetRepo) Create(_ context.Context, t *domain.SLATarget) error {
	m.targets[t.ID] = t
	m.byPriority[t.Priority] = t
	return nil
}
func (m *mockTargetRepo) GetByID(_ context.Context, id string) (*domain.SLATarget, error) {
	t, ok := m.targets[id]
	if !ok {
		return nil, apperrors.NewNotFound("sla_target", id)
	}
	return t, nil
}
func (m *mockTargetRepo) GetByPriority(_ context.Context, p domain.Priority) (*domain.SLATarget, error) {
	t, ok := m.byPriority[p]
	if !ok {
		return nil, apperrors.NewNotFound("sla_target", string(p))
	}
	return t, nil
}
func (m *mockTargetRepo) Update(_ context.Context, t *domain.SLATarget) error {
	m.targets[t.ID] = t
	return nil
}
func (m *mockTargetRepo) Delete(_ context.Context, id string) error {
	delete(m.targets, id)
	return nil
}
func (m *mockTargetRepo) List(_ context.Context) ([]domain.SLATarget, error) {
	var result []domain.SLATarget
	for _, t := range m.targets {
		result = append(result, *t)
	}
	return result, nil
}

// --- Mock SLA Timer Repo ---

type mockTimerRepo struct {
	timers map[string]*domain.SLATimer
}

func newMockTimerRepo() *mockTimerRepo {
	return &mockTimerRepo{timers: make(map[string]*domain.SLATimer)}
}

func (m *mockTimerRepo) Create(_ context.Context, t *domain.SLATimer) error {
	m.timers[t.ID] = t
	return nil
}
func (m *mockTimerRepo) GetByID(_ context.Context, id string) (*domain.SLATimer, error) {
	t, ok := m.timers[id]
	if !ok {
		return nil, apperrors.NewNotFound("sla_timer", id)
	}
	return t, nil
}
func (m *mockTimerRepo) Update(_ context.Context, t *domain.SLATimer) error {
	m.timers[t.ID] = t
	return nil
}
func (m *mockTimerRepo) GetByIncident(_ context.Context, incidentID string) ([]domain.SLATimer, error) {
	var result []domain.SLATimer
	for _, t := range m.timers {
		if t.IncidentID == incidentID {
			result = append(result, *t)
		}
	}
	return result, nil
}
func (m *mockTimerRepo) ListRunning(_ context.Context) ([]domain.SLATimer, error) {
	var result []domain.SLATimer
	for _, t := range m.timers {
		if t.State == domain.TimerRunning {
			result = append(result, *t)
		}
	}
	return result, nil
}

// --- Mock SLA Publisher ---

type mockSLAPublisher struct {
	timerCreated  int
	timerPaused   int
	timerResumed  int
	timerBreached int
	timerMet      int
	escalations   int
}

func (m *mockSLAPublisher) PublishTimerCreated(_ context.Context, _ *domain.SLATimer) error {
	m.timerCreated++
	return nil
}
func (m *mockSLAPublisher) PublishTimerPaused(_ context.Context, _ *domain.SLATimer) error {
	m.timerPaused++
	return nil
}
func (m *mockSLAPublisher) PublishTimerResumed(_ context.Context, _ *domain.SLATimer) error {
	m.timerResumed++
	return nil
}
func (m *mockSLAPublisher) PublishTimerBreached(_ context.Context, _ *domain.SLATimer) error {
	m.timerBreached++
	return nil
}
func (m *mockSLAPublisher) PublishTimerMet(_ context.Context, _ *domain.SLATimer) error {
	m.timerMet++
	return nil
}
func (m *mockSLAPublisher) PublishEscalationTriggered(_ context.Context, _, _, _, _ string) error {
	m.escalations++
	return nil
}

// --- Mock Escalation Repos ---

type mockEscalationRuleRepo struct {
	rules      map[string]*domain.EscalationRule
	byPriority map[domain.Priority]*domain.EscalationRule
	levels     map[string][]domain.EscalationLevel
}

func newMockEscalationRuleRepo() *mockEscalationRuleRepo {
	return &mockEscalationRuleRepo{
		rules:      make(map[string]*domain.EscalationRule),
		byPriority: make(map[domain.Priority]*domain.EscalationRule),
		levels:     make(map[string][]domain.EscalationLevel),
	}
}

func (m *mockEscalationRuleRepo) Create(_ context.Context, r *domain.EscalationRule) error {
	m.rules[r.ID] = r
	m.byPriority[r.Priority] = r
	return nil
}
func (m *mockEscalationRuleRepo) GetByID(_ context.Context, id string) (*domain.EscalationRule, error) {
	r, ok := m.rules[id]
	if !ok {
		return nil, apperrors.NewNotFound("escalation_rule", id)
	}
	return r, nil
}
func (m *mockEscalationRuleRepo) Update(_ context.Context, r *domain.EscalationRule) error {
	m.rules[r.ID] = r
	return nil
}
func (m *mockEscalationRuleRepo) Delete(_ context.Context, id string) error {
	delete(m.rules, id)
	return nil
}
func (m *mockEscalationRuleRepo) List(_ context.Context) ([]domain.EscalationRule, error) {
	var result []domain.EscalationRule
	for _, r := range m.rules {
		result = append(result, *r)
	}
	return result, nil
}
func (m *mockEscalationRuleRepo) GetByPriority(_ context.Context, p domain.Priority) (*domain.EscalationRule, error) {
	r, ok := m.byPriority[p]
	if !ok {
		return nil, apperrors.NewNotFound("escalation_rule", string(p))
	}
	return r, nil
}
func (m *mockEscalationRuleRepo) AddLevel(_ context.Context, l *domain.EscalationLevel) error {
	m.levels[l.RuleID] = append(m.levels[l.RuleID], *l)
	return nil
}
func (m *mockEscalationRuleRepo) UpdateLevel(_ context.Context, l *domain.EscalationLevel) error {
	return nil
}
func (m *mockEscalationRuleRepo) DeleteLevel(_ context.Context, _ string) error {
	return nil
}
func (m *mockEscalationRuleRepo) ListLevels(_ context.Context, ruleID string) ([]domain.EscalationLevel, error) {
	return m.levels[ruleID], nil
}

type mockExecRepo struct {
	executed map[string]bool
}

func newMockExecRepo() *mockExecRepo {
	return &mockExecRepo{executed: make(map[string]bool)}
}
func (m *mockExecRepo) Record(_ context.Context, e *domain.EscalationExecution) error {
	m.executed[e.RuleID+":"+e.LevelID+":"+e.IncidentID] = true
	return nil
}
func (m *mockExecRepo) HasExecuted(_ context.Context, ruleID, levelID, incidentID string) (bool, error) {
	return m.executed[ruleID+":"+levelID+":"+incidentID], nil
}

type mockCoreClient struct{}

func (m *mockCoreClient) GetIncident(_ context.Context, _ string) (map[string]interface{}, error) {
	return nil, nil
}
func (m *mockCoreClient) UpdateIncident(_ context.Context, _ string, _ map[string]interface{}) error {
	return nil
}

// --- Helpers ---

func slaTestCtx() context.Context {
	ctx := context.Background()
	ctx = tenant.WithTenantID(ctx, "a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	ctx = tenant.WithUserID(ctx, "user-001")
	return ctx
}

// --- Business Hours Service Tests ---

// TestBusinessHoursCreate_HappyPath verifies schedule creation.
// [traces-to: US-INC-05.0.01]
func TestBusinessHoursCreate_HappyPath(t *testing.T) {
	repo := newMockBHRepo()
	svc := NewBusinessHoursService(repo, nil)

	schedule := &domain.BusinessHoursSchedule{
		Name:     "Default Working Hours",
		Timezone: "America/New_York",
		WorkingDays: []domain.WorkingDay{
			{DayOfWeek: 1, StartTime: "09:00", EndTime: "17:00"},
			{DayOfWeek: 2, StartTime: "09:00", EndTime: "17:00"},
		},
	}

	result, err := svc.Create(slaTestCtx(), schedule)
	require.NoError(t, err)
	assert.NotEmpty(t, result.ID)
	assert.Equal(t, "Default Working Hours", result.Name)
	assert.Equal(t, 1, result.Version)
}

// TestBusinessHoursCreate_MissingName verifies validation.
// [traces-to: US-INC-05.0.01]
func TestBusinessHoursCreate_MissingName(t *testing.T) {
	repo := newMockBHRepo()
	svc := NewBusinessHoursService(repo, nil)

	schedule := &domain.BusinessHoursSchedule{Timezone: "UTC"}
	_, err := svc.Create(slaTestCtx(), schedule)
	require.Error(t, err)
	assert.True(t, apperrors.Is(err, apperrors.ErrValidation))
}

// TestBusinessHoursUpdate_HappyPath verifies schedule update.
// [traces-to: US-INC-05.0.02]
func TestBusinessHoursUpdate_HappyPath(t *testing.T) {
	repo := newMockBHRepo()
	svc := NewBusinessHoursService(repo, nil)

	schedule := &domain.BusinessHoursSchedule{Name: "Old", Timezone: "UTC"}
	created, err := svc.Create(slaTestCtx(), schedule)
	require.NoError(t, err)

	updated, err := svc.Update(slaTestCtx(), created.ID, &domain.BusinessHoursSchedule{
		Name:     "New Name",
		Timezone: "Asia/Kolkata",
	})
	require.NoError(t, err)
	assert.Equal(t, "New Name", updated.Name)
	assert.Equal(t, "Asia/Kolkata", updated.Timezone)
	assert.Equal(t, 2, updated.Version)
}

// TestBusinessHoursAddHoliday verifies holiday addition.
// [traces-to: US-INC-05.0.04]
func TestBusinessHoursAddHoliday(t *testing.T) {
	repo := newMockBHRepo()
	svc := NewBusinessHoursService(repo, nil)

	schedule := &domain.BusinessHoursSchedule{Name: "Default", Timezone: "UTC"}
	created, err := svc.Create(slaTestCtx(), schedule)
	require.NoError(t, err)

	holiday, err := svc.AddHoliday(slaTestCtx(), created.ID, "Christmas", time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	assert.NotEmpty(t, holiday.ID)
	assert.Equal(t, "Christmas", holiday.Name)
}

// --- SLA Target Service Tests ---

// TestSLATargetCreate_HappyPath verifies target creation.
// [traces-to: US-INC-05.1.01]
func TestSLATargetCreate_HappyPath(t *testing.T) {
	repo := newMockTargetRepo()
	svc := NewSLATargetService(repo, nil)

	target := &domain.SLATarget{
		Priority:              domain.PriorityP1,
		ResponseTimeMinutes:   15,
		ResolutionTimeMinutes: 60,
		CalculationMode:       domain.CalcTwentyFourSeven,
	}

	result, err := svc.Create(slaTestCtx(), target)
	require.NoError(t, err)
	assert.NotEmpty(t, result.ID)
	assert.Equal(t, 15, result.ResponseTimeMinutes)
	assert.Equal(t, 60, result.ResolutionTimeMinutes)
}

// TestSLATargetCreate_ZeroResponseTime verifies validation.
// [traces-to: US-INC-05.1.01]
func TestSLATargetCreate_ZeroResponseTime(t *testing.T) {
	repo := newMockTargetRepo()
	svc := NewSLATargetService(repo, nil)

	target := &domain.SLATarget{
		Priority:              domain.PriorityP1,
		ResponseTimeMinutes:   0,
		ResolutionTimeMinutes: 60,
	}

	_, err := svc.Create(slaTestCtx(), target)
	require.Error(t, err)
	assert.True(t, apperrors.Is(err, apperrors.ErrValidation))
}

// TestSLATargetUpdate_HappyPath verifies target update.
// [traces-to: US-INC-05.1.02]
func TestSLATargetUpdate_HappyPath(t *testing.T) {
	repo := newMockTargetRepo()
	svc := NewSLATargetService(repo, nil)

	target := &domain.SLATarget{
		Priority:              domain.PriorityP2,
		ResponseTimeMinutes:   30,
		ResolutionTimeMinutes: 120,
		CalculationMode:       domain.CalcTwentyFourSeven,
	}
	created, err := svc.Create(slaTestCtx(), target)
	require.NoError(t, err)

	updated, err := svc.Update(slaTestCtx(), created.ID, &domain.SLATarget{
		ResponseTimeMinutes:   20,
		ResolutionTimeMinutes: 90,
		CalculationMode:       domain.CalcBusinessHours,
	})
	require.NoError(t, err)
	assert.Equal(t, 20, updated.ResponseTimeMinutes)
	assert.Equal(t, 90, updated.ResolutionTimeMinutes)
	assert.Equal(t, domain.CalcBusinessHours, updated.CalculationMode)
}

// TestSLATargetDelete verifies target deletion.
// [traces-to: US-INC-05.1.03]
func TestSLATargetDelete(t *testing.T) {
	repo := newMockTargetRepo()
	svc := NewSLATargetService(repo, nil)

	target := &domain.SLATarget{
		Priority:              domain.PriorityP3,
		ResponseTimeMinutes:   60,
		ResolutionTimeMinutes: 240,
		CalculationMode:       domain.CalcTwentyFourSeven,
	}
	created, err := svc.Create(slaTestCtx(), target)
	require.NoError(t, err)

	err = svc.Delete(slaTestCtx(), created.ID)
	require.NoError(t, err)
}

// TestSLATargetList verifies listing all targets.
// [traces-to: US-INC-05.1.05]
func TestSLATargetList(t *testing.T) {
	repo := newMockTargetRepo()
	svc := NewSLATargetService(repo, nil)

	target := &domain.SLATarget{
		Priority:              domain.PriorityP4,
		ResponseTimeMinutes:   120,
		ResolutionTimeMinutes: 480,
		CalculationMode:       domain.CalcTwentyFourSeven,
	}
	_, err := svc.Create(slaTestCtx(), target)
	require.NoError(t, err)

	targets, err := svc.List(slaTestCtx())
	require.NoError(t, err)
	assert.Len(t, targets, 1)
}

// --- SLA Timer Service Tests ---

// TestSLATimerCreateTimers_HappyPath verifies two timers created for incident.
// [traces-to: US-INC-05.2.01]
func TestSLATimerCreateTimers_HappyPath(t *testing.T) {
	targetRepo := newMockTargetRepo()
	timerRepo := newMockTimerRepo()
	bhRepo := newMockBHRepo()
	pub := &mockSLAPublisher{}

	// Setup target
	target := &domain.SLATarget{
		Priority:              domain.PriorityP1,
		ResponseTimeMinutes:   15,
		ResolutionTimeMinutes: 60,
		CalculationMode:       domain.CalcTwentyFourSeven,
	}
	target.ID = "target-p1"
	target.TenantID = "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	targetRepo.targets[target.ID] = target
	targetRepo.byPriority[domain.PriorityP1] = target

	svc := NewSLATimerService(timerRepo, targetRepo, bhRepo, pub)

	err := svc.CreateTimers(slaTestCtx(), "inc-001", domain.PriorityP1)
	require.NoError(t, err)

	assert.Equal(t, 2, pub.timerCreated) // response + resolution
	assert.Len(t, timerRepo.timers, 2)

	// Verify timer types
	hasResponse := false
	hasResolution := false
	for _, timer := range timerRepo.timers {
		if timer.TimerType == domain.TimerResponse {
			hasResponse = true
			assert.Equal(t, 15, timer.TargetMinutes)
		}
		if timer.TimerType == domain.TimerResolution {
			hasResolution = true
			assert.Equal(t, 60, timer.TargetMinutes)
		}
		assert.Equal(t, domain.TimerRunning, timer.State)
	}
	assert.True(t, hasResponse)
	assert.True(t, hasResolution)
}

// TestSLATimerPauseTimers verifies pausing running timers.
// [traces-to: US-INC-05.2.03]
func TestSLATimerPauseTimers(t *testing.T) {
	timerRepo := newMockTimerRepo()
	pub := &mockSLAPublisher{}
	svc := NewSLATimerService(timerRepo, newMockTargetRepo(), newMockBHRepo(), pub)

	// Create a running timer directly
	timer := &domain.SLATimer{
		ID:         "timer-1",
		IncidentID: "inc-001",
		TimerType:  domain.TimerResponse,
		State:      domain.TimerRunning,
		Version:    1,
	}
	timerRepo.timers[timer.ID] = timer

	err := svc.PauseTimers(slaTestCtx(), "inc-001")
	require.NoError(t, err)
	assert.Equal(t, domain.TimerPaused, timerRepo.timers["timer-1"].State)
	assert.NotNil(t, timerRepo.timers["timer-1"].PausedAt)
	assert.Equal(t, 1, pub.timerPaused)
}

// TestSLATimerResumeTimers verifies resuming paused timers.
// [traces-to: US-INC-05.2.04]
func TestSLATimerResumeTimers(t *testing.T) {
	timerRepo := newMockTimerRepo()
	pub := &mockSLAPublisher{}
	svc := NewSLATimerService(timerRepo, newMockTargetRepo(), newMockBHRepo(), pub)

	now := time.Now().UTC()
	timer := &domain.SLATimer{
		ID:         "timer-1",
		IncidentID: "inc-001",
		TimerType:  domain.TimerResponse,
		State:      domain.TimerPaused,
		PausedAt:   &now,
		Version:    2,
	}
	timerRepo.timers[timer.ID] = timer

	err := svc.ResumeTimers(slaTestCtx(), "inc-001")
	require.NoError(t, err)
	assert.Equal(t, domain.TimerRunning, timerRepo.timers["timer-1"].State)
	assert.Nil(t, timerRepo.timers["timer-1"].PausedAt)
	assert.Equal(t, 1, pub.timerResumed)
}

// TestSLATimerMarkMet verifies marking a timer as met.
// [traces-to: US-INC-05.2.06]
func TestSLATimerMarkMet(t *testing.T) {
	timerRepo := newMockTimerRepo()
	pub := &mockSLAPublisher{}
	svc := NewSLATimerService(timerRepo, newMockTargetRepo(), newMockBHRepo(), pub)

	timer := &domain.SLATimer{
		ID:         "timer-1",
		IncidentID: "inc-001",
		TimerType:  domain.TimerResponse,
		State:      domain.TimerRunning,
		Version:    1,
	}
	timerRepo.timers[timer.ID] = timer

	err := svc.MarkMet(slaTestCtx(), "inc-001", domain.TimerResponse)
	require.NoError(t, err)
	assert.Equal(t, domain.TimerMet, timerRepo.timers["timer-1"].State)
	assert.NotNil(t, timerRepo.timers["timer-1"].MetAt)
	assert.Equal(t, 1, pub.timerMet)
}

// TestSLATimerMarkMet_AlreadyBreached verifies that breached timers are not marked met.
// [traces-to: US-INC-05.2.06]
func TestSLATimerMarkMet_AlreadyBreached(t *testing.T) {
	timerRepo := newMockTimerRepo()
	svc := NewSLATimerService(timerRepo, newMockTargetRepo(), newMockBHRepo(), nil)

	now := time.Now().UTC()
	timer := &domain.SLATimer{
		ID:         "timer-1",
		IncidentID: "inc-001",
		TimerType:  domain.TimerResponse,
		State:      domain.TimerBreached,
		BreachedAt: &now,
		Version:    3,
	}
	timerRepo.timers[timer.ID] = timer

	err := svc.MarkMet(slaTestCtx(), "inc-001", domain.TimerResponse)
	require.NoError(t, err)
	// Should still be breached
	assert.Equal(t, domain.TimerBreached, timerRepo.timers["timer-1"].State)
}

// TestSLATimerGetTimerStatus verifies status computation.
// [traces-to: US-INC-05.2.09]
func TestSLATimerGetTimerStatus(t *testing.T) {
	timerRepo := newMockTimerRepo()
	svc := NewSLATimerService(timerRepo, newMockTargetRepo(), newMockBHRepo(), nil)

	timer := &domain.SLATimer{
		ID:             "timer-1",
		IncidentID:     "inc-001",
		TimerType:      domain.TimerResponse,
		State:          domain.TimerRunning,
		TargetMinutes:  60,
		ElapsedMinutes: 30,
	}
	timerRepo.timers[timer.ID] = timer

	statuses, err := svc.GetTimerStatus(slaTestCtx(), "inc-001")
	require.NoError(t, err)
	require.Len(t, statuses, 1)
	assert.Equal(t, 30, statuses[0].RemainingMinutes)
	assert.InDelta(t, 50.0, statuses[0].PercentElapsed, 0.1)
}

// --- Escalation Service Tests ---

// TestEscalationCreateRule_HappyPath verifies rule creation.
// [traces-to: US-INC-05.3.01]
func TestEscalationCreateRule_HappyPath(t *testing.T) {
	ruleRepo := newMockEscalationRuleRepo()
	svc := NewEscalationService(ruleRepo, newMockExecRepo(), &mockCoreClient{}, nil)

	rule := &domain.EscalationRule{
		Priority: domain.PriorityP1,
		Name:     "P1 Escalation",
	}

	result, err := svc.CreateRule(slaTestCtx(), rule)
	require.NoError(t, err)
	assert.NotEmpty(t, result.ID)
	assert.True(t, result.IsActive)
	assert.Equal(t, 1, result.Version)
}

// TestEscalationCreateRule_MissingName verifies validation.
// [traces-to: US-INC-05.3.01]
func TestEscalationCreateRule_MissingName(t *testing.T) {
	ruleRepo := newMockEscalationRuleRepo()
	svc := NewEscalationService(ruleRepo, newMockExecRepo(), nil, nil)

	rule := &domain.EscalationRule{Priority: domain.PriorityP1}
	_, err := svc.CreateRule(slaTestCtx(), rule)
	require.Error(t, err)
	assert.True(t, apperrors.Is(err, apperrors.ErrValidation))
}

// TestEscalationUpdateRule verifies rule update.
// [traces-to: US-INC-05.3.02]
func TestEscalationUpdateRule(t *testing.T) {
	ruleRepo := newMockEscalationRuleRepo()
	svc := NewEscalationService(ruleRepo, newMockExecRepo(), nil, nil)

	rule := &domain.EscalationRule{Priority: domain.PriorityP1, Name: "Old"}
	created, err := svc.CreateRule(slaTestCtx(), rule)
	require.NoError(t, err)

	updated, err := svc.UpdateRule(slaTestCtx(), created.ID, map[string]interface{}{
		"name":      "New Name",
		"is_active": false,
	})
	require.NoError(t, err)
	assert.Equal(t, "New Name", updated.Name)
	assert.False(t, updated.IsActive)
}

// TestEscalationDeleteRule verifies rule deletion.
// [traces-to: US-INC-05.3.03]
func TestEscalationDeleteRule(t *testing.T) {
	ruleRepo := newMockEscalationRuleRepo()
	svc := NewEscalationService(ruleRepo, newMockExecRepo(), nil, nil)

	rule := &domain.EscalationRule{Priority: domain.PriorityP2, Name: "To delete"}
	created, err := svc.CreateRule(slaTestCtx(), rule)
	require.NoError(t, err)

	err = svc.DeleteRule(slaTestCtx(), created.ID)
	require.NoError(t, err)
}

// TestEscalationAddLevel verifies adding escalation levels.
// [traces-to: US-INC-05.3.04]
func TestEscalationAddLevel(t *testing.T) {
	ruleRepo := newMockEscalationRuleRepo()
	svc := NewEscalationService(ruleRepo, newMockExecRepo(), nil, nil)

	rule := &domain.EscalationRule{Priority: domain.PriorityP1, Name: "P1 Rule"}
	created, err := svc.CreateRule(slaTestCtx(), rule)
	require.NoError(t, err)

	level := &domain.EscalationLevel{
		RuleID:         created.ID,
		LevelNumber:    1,
		ThresholdType:  domain.ThresholdPercentage,
		ThresholdValue: 80,
		Actions: []domain.EscalationAction{
			{ActionType: domain.ActionNotifyUser, TargetID: "manager-001"},
		},
	}

	result, err := svc.AddLevel(slaTestCtx(), level)
	require.NoError(t, err)
	assert.NotEmpty(t, result.ID)
	assert.Len(t, result.Actions, 1)
	assert.NotEmpty(t, result.Actions[0].ID)
}
