// Package domain — mutation-kill tests for SLA domain logic.
// Targets surviving mutants in models.go and escalation.go boundary conditions.
// [traces-to: US-INC-05.0.01, US-INC-05.1.01, US-INC-05.3.01]
package domain

import (
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// WorkingDay.Validate — boundary mutations
// ---------------------------------------------------------------------------

// TestWorkingDay_MutationKill_DayBoundaryExact kills > 6 → >= 6 mutant.
// Day=6 is Saturday (valid), Day=7 must be invalid.
func TestWorkingDay_MutationKill_DayBoundaryExact(t *testing.T) {
	t.Parallel()
	t.Run("day 6 is valid saturday", func(t *testing.T) {
		t.Parallel()
		wd := WorkingDay{Day: 6, Start: "09:00", End: "17:00"}
		if err := wd.Validate(); err != nil {
			t.Errorf("day=6 (Saturday) must be valid, got: %v", err)
		}
	})
	t.Run("day 7 is invalid", func(t *testing.T) {
		t.Parallel()
		wd := WorkingDay{Day: 7, Start: "09:00", End: "17:00"}
		if err := wd.Validate(); err == nil {
			t.Error("day=7 must be invalid (kills Day > 6 → Day >= 6 mutant)")
		}
	})
	t.Run("day 0 is valid sunday", func(t *testing.T) {
		t.Parallel()
		wd := WorkingDay{Day: 0, Start: "09:00", End: "17:00"}
		if err := wd.Validate(); err != nil {
			t.Errorf("day=0 (Sunday) must be valid, got: %v", err)
		}
	})
	t.Run("day -1 is invalid", func(t *testing.T) {
		t.Parallel()
		wd := WorkingDay{Day: -1, Start: "09:00", End: "17:00"}
		if err := wd.Validate(); err == nil {
			t.Error("day=-1 must be invalid (kills Day < 0 → Day <= 0 mutant)")
		}
	})
}

// TestWorkingDay_MutationKill_StartMustBeBeforeEnd kills >= → > boundary mutant.
// start == end must be invalid, start just before end must be valid.
func TestWorkingDay_MutationKill_StartMustBeBeforeEnd(t *testing.T) {
	t.Parallel()
	t.Run("equal start and end is invalid", func(t *testing.T) {
		t.Parallel()
		wd := WorkingDay{Day: 1, Start: "09:00", End: "09:00"}
		if err := wd.Validate(); err == nil {
			t.Error("start == end must be invalid (kills Start >= End → Start > End mutant)")
		}
	})
	t.Run("start one minute before end is valid", func(t *testing.T) {
		t.Parallel()
		wd := WorkingDay{Day: 1, Start: "09:00", End: "09:01"}
		if err := wd.Validate(); err != nil {
			t.Errorf("start one minute before end must be valid, got: %v", err)
		}
	})
	t.Run("start after end is invalid", func(t *testing.T) {
		t.Parallel()
		wd := WorkingDay{Day: 1, Start: "17:00", End: "09:00"}
		if err := wd.Validate(); err == nil {
			t.Error("start > end must be invalid")
		}
	})
}

// ---------------------------------------------------------------------------
// BusinessHoursSchedule.IsWithinHours — boundary mutations
// ---------------------------------------------------------------------------

// TestIsWithinHours_MutationKill_ClosingTimeBoundary kills hhmm >= End → hhmm > End mutant.
// At exactly End time the worker should NOT be within hours.
func TestIsWithinHours_MutationKill_ClosingTimeBoundary(t *testing.T) {
	t.Parallel()
	bhs := &BusinessHoursSchedule{
		Name:     "Test",
		Timezone: "UTC",
		WorkingDays: []WorkingDay{
			{Day: 1, Start: "09:00", End: "17:00"}, // Monday
		},
	}
	// Exactly at closing time: hhmm == "17:00" which is NOT < "17:00" → false
	atClose := time.Date(2026, 3, 30, 17, 0, 0, 0, time.UTC) // Monday 17:00 UTC
	if bhs.IsWithinHours(atClose) {
		t.Error("exactly at closing time must be outside hours (hhmm < End, not <=)")
	}
	// One minute before closing: 16:59 < 17:00 → true
	beforeClose := time.Date(2026, 3, 30, 16, 59, 0, 0, time.UTC)
	if !bhs.IsWithinHours(beforeClose) {
		t.Error("one minute before closing must be within hours")
	}
}

// TestIsWithinHours_MutationKill_OpeningTimeBoundary kills Start > hhmm → Start >= hhmm mutant.
// At exactly Start time the worker should be within hours.
func TestIsWithinHours_MutationKill_OpeningTimeBoundary(t *testing.T) {
	t.Parallel()
	bhs := &BusinessHoursSchedule{
		Name:     "Test",
		Timezone: "UTC",
		WorkingDays: []WorkingDay{
			{Day: 1, Start: "09:00", End: "17:00"},
		},
	}
	// Exactly at opening time: hhmm == "09:00" >= "09:00" → true
	atOpen := time.Date(2026, 3, 30, 9, 0, 0, 0, time.UTC)
	if !bhs.IsWithinHours(atOpen) {
		t.Error("exactly at opening time must be within hours (kills Start > hhmm mutant)")
	}
	// One minute before opening: 08:59 < 09:00 → false
	beforeOpen := time.Date(2026, 3, 30, 8, 59, 0, 0, time.UTC)
	if bhs.IsWithinHours(beforeOpen) {
		t.Error("one minute before opening must be outside hours")
	}
}

// TestIsWithinHours_MutationKill_WrongDayNotMatched kills day-check removal mutant.
func TestIsWithinHours_MutationKill_WrongDayNotMatched(t *testing.T) {
	t.Parallel()
	bhs := &BusinessHoursSchedule{
		Name:     "Test",
		Timezone: "UTC",
		WorkingDays: []WorkingDay{
			{Day: 3, Start: "09:00", End: "17:00"}, // Wednesday only
		},
	}
	// Monday (day 1) at 10:00 — not a working day
	monday := time.Date(2026, 3, 30, 10, 0, 0, 0, time.UTC) // Monday
	if bhs.IsWithinHours(monday) {
		t.Error("non-working day must return false even within time window (kills day-check mutant)")
	}
	// Wednesday (day 3) at 10:00 — working day
	wednesday := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC) // Wednesday
	if !bhs.IsWithinHours(wednesday) {
		t.Error("working day within hours must return true")
	}
}

// ---------------------------------------------------------------------------
// CalculateBusinessMinutes — boundary and arithmetic mutations
// ---------------------------------------------------------------------------

// TestCalculateBusinessMinutes_MutationKill_EndBeforeStartReturnsZero kills < → <= mutant.
func TestCalculateBusinessMinutes_MutationKill_EndBeforeStartReturnsZero(t *testing.T) {
	t.Parallel()
	bhs := &BusinessHoursSchedule{
		Name: "T", Timezone: "UTC",
		WorkingDays: []WorkingDay{{Day: 1, Start: "09:00", End: "17:00"}},
	}
	start := time.Date(2026, 3, 30, 10, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 30, 9, 0, 0, 0, time.UTC)
	got := bhs.CalculateBusinessMinutes(start, end)
	if got != 0 {
		t.Errorf("end before start must return 0, got %d", got)
	}
}

// TestCalculateBusinessMinutes_MutationKill_EqualStartEndReturnsZero kills < → <= mutant.
func TestCalculateBusinessMinutes_MutationKill_EqualStartEndReturnsZero(t *testing.T) {
	t.Parallel()
	bhs := &BusinessHoursSchedule{
		Name: "T", Timezone: "UTC",
		WorkingDays: []WorkingDay{{Day: 1, Start: "09:00", End: "17:00"}},
	}
	ts := time.Date(2026, 3, 30, 10, 0, 0, 0, time.UTC)
	got := bhs.CalculateBusinessMinutes(ts, ts)
	if got != 0 {
		t.Errorf("equal start and end must return 0, got %d", got)
	}
}

// TestCalculateBusinessMinutes_MutationKill_ExactWindowEdges verifies clamping logic.
// Kills: mutant swapping effectiveStart and effectiveEnd.
func TestCalculateBusinessMinutes_MutationKill_ExactWindowEdges(t *testing.T) {
	t.Parallel()
	bhs := &BusinessHoursSchedule{
		Name: "T", Timezone: "UTC",
		WorkingDays: []WorkingDay{{Day: 1, Start: "09:00", End: "17:00"}}, // 480 min
	}
	// Start before business hours, end after: should clamp to full window (480 min)
	start := time.Date(2026, 3, 30, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 30, 23, 59, 0, 0, time.UTC)
	got := bhs.CalculateBusinessMinutes(start, end)
	if got != 480 {
		t.Errorf("full day clamp should give 480 min, got %d", got)
	}

	// Exactly the business window
	exactStart := time.Date(2026, 3, 30, 9, 0, 0, 0, time.UTC)
	exactEnd := time.Date(2026, 3, 30, 17, 0, 0, 0, time.UTC)
	got2 := bhs.CalculateBusinessMinutes(exactStart, exactEnd)
	if got2 != 480 {
		t.Errorf("exact window should give 480 min, got %d", got2)
	}
}

// ---------------------------------------------------------------------------
// SLATarget.Validate — threshold boundary mutations
// ---------------------------------------------------------------------------

// TestSLATarget_MutationKill_WarningThresholdBoundaries kills pct 1-99 boundary mutants.
func TestSLATarget_MutationKill_WarningThresholdBoundaries(t *testing.T) {
	t.Parallel()
	makeTarget := func(warn, crit int) *SLATarget {
		return &SLATarget{
			PolicyID: "p", Priority: "P1",
			ResponseTimeMinutes: 30, ResolutionTimeMinutes: 240,
			WarningThresholdPct: warn, CriticalThresholdPct: crit,
		}
	}
	// warning=1 is valid lower boundary
	if err := makeTarget(1, 2).Validate(); err != nil {
		t.Errorf("WarningThresholdPct=1 must be valid, got: %v", err)
	}
	// warning=0 is invalid (kills 1 → 0 lower boundary mutant)
	if err := makeTarget(0, 90).Validate(); err == nil {
		t.Error("WarningThresholdPct=0 must be invalid")
	}
	// warning=99 is valid upper boundary
	if err := makeTarget(99, 100).Validate(); err != nil {
		t.Errorf("WarningThresholdPct=99 must be valid, got: %v", err)
	}
	// warning=100 is invalid (kills 99 → 100 upper boundary mutant)
	if err := makeTarget(100, 100).Validate(); err == nil {
		t.Error("WarningThresholdPct=100 must be invalid")
	}
}

// TestSLATarget_MutationKill_CriticalMustExceedWarning kills <= → < boundary mutant.
func TestSLATarget_MutationKill_CriticalMustExceedWarning(t *testing.T) {
	t.Parallel()
	// critical == warning must be invalid
	target := SLATarget{
		PolicyID: "p", Priority: "P1",
		ResponseTimeMinutes: 30, ResolutionTimeMinutes: 240,
		WarningThresholdPct: 80, CriticalThresholdPct: 80, // equal — must fail
	}
	if err := target.Validate(); err == nil {
		t.Error("critical == warning must be invalid (kills > → >= mutant)")
	}
	// critical = warning+1 must be valid
	target.CriticalThresholdPct = 81
	if err := target.Validate(); err != nil {
		t.Errorf("critical = warning+1 must be valid, got: %v", err)
	}
}

// TestSLATarget_MutationKill_CriticalExactly100IsValid kills > 100 boundary mutant.
func TestSLATarget_MutationKill_CriticalExactly100IsValid(t *testing.T) {
	t.Parallel()
	target := SLATarget{
		PolicyID: "p", Priority: "P1",
		ResponseTimeMinutes: 30, ResolutionTimeMinutes: 240,
		WarningThresholdPct: 80, CriticalThresholdPct: 100,
	}
	if err := target.Validate(); err != nil {
		t.Errorf("CriticalThresholdPct=100 must be valid, got: %v", err)
	}
	// critical=101 must be invalid
	target.CriticalThresholdPct = 101
	if err := target.Validate(); err == nil {
		t.Error("CriticalThresholdPct=101 must be invalid (kills <= 100 → < 100 mutant)")
	}
}

// TestSLATarget_MutationKill_ResponseMustBeLessThanResolution kills >= → > mutant.
func TestSLATarget_MutationKill_ResponseMustBeLessThanResolution(t *testing.T) {
	t.Parallel()
	// response == resolution must be invalid
	equal := SLATarget{
		PolicyID: "p", Priority: "P1",
		ResponseTimeMinutes: 240, ResolutionTimeMinutes: 240,
		WarningThresholdPct: 80, CriticalThresholdPct: 90,
	}
	if err := equal.Validate(); err == nil {
		t.Error("response == resolution must be invalid (kills >= → > mutant)")
	}
	// response = resolution - 1 must be valid
	valid := SLATarget{
		PolicyID: "p", Priority: "P1",
		ResponseTimeMinutes: 239, ResolutionTimeMinutes: 240,
		WarningThresholdPct: 80, CriticalThresholdPct: 90,
	}
	if err := valid.Validate(); err != nil {
		t.Errorf("response = resolution-1 must be valid, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// SLATimer — arithmetic mutations
// ---------------------------------------------------------------------------

// TestSLATimer_MutationKill_RemainingMinutesNoNegative kills < 0 → <= 0 mutant.
func TestSLATimer_MutationKill_RemainingMinutesNoNegative(t *testing.T) {
	t.Parallel()
	// elapsed > target: remaining must be 0, not negative
	timer := &SLATimer{TargetMinutes: 100, ElapsedMinutes: 150}
	got := timer.RemainingMinutes()
	if got != 0 {
		t.Errorf("RemainingMinutes() = %d, want 0 when elapsed > target", got)
	}
	// elapsed == target: remaining must be 0
	timer2 := &SLATimer{TargetMinutes: 100, ElapsedMinutes: 100}
	if timer2.RemainingMinutes() != 0 {
		t.Error("RemainingMinutes() must be 0 when elapsed == target")
	}
	// elapsed < target: remaining must be positive
	timer3 := &SLATimer{TargetMinutes: 100, ElapsedMinutes: 40}
	if timer3.RemainingMinutes() != 60 {
		t.Errorf("RemainingMinutes() = %d, want 60", timer3.RemainingMinutes())
	}
}

// TestSLATimer_MutationKill_PercentElapsedFormula kills arithmetic operator mutation.
// Kills: mutant changing * to / or changing 100 to another constant.
func TestSLATimer_MutationKill_PercentElapsedFormula(t *testing.T) {
	t.Parallel()
	tests := []struct {
		target, elapsed, want int
	}{
		{100, 0, 0},
		{100, 50, 50},
		{100, 100, 100},
		{100, 150, 150},  // over 100% when breached
		{200, 100, 50},
		{50, 25, 50},
	}
	for _, tt := range tests {
		timer := &SLATimer{TargetMinutes: tt.target, ElapsedMinutes: tt.elapsed}
		got := timer.PercentElapsed()
		if got != tt.want {
			t.Errorf("PercentElapsed() target=%d elapsed=%d = %d, want %d",
				tt.target, tt.elapsed, got, tt.want)
		}
	}
}

// TestSLATimer_MutationKill_PercentElapsedZeroTarget kills zero-target guard.
func TestSLATimer_MutationKill_PercentElapsedZeroTarget(t *testing.T) {
	t.Parallel()
	timer := &SLATimer{TargetMinutes: 0, ElapsedMinutes: 50}
	got := timer.PercentElapsed()
	if got != 100 {
		t.Errorf("PercentElapsed() with zero target = %d, want 100 (kills div-by-zero guard mutant)", got)
	}
}

// TestSLATimer_MutationKill_IsWarningThresholdReached kills >= → > boundary mutant.
func TestSLATimer_MutationKill_IsWarningThresholdReached(t *testing.T) {
	t.Parallel()
	// exactly at threshold — must be reached (>= not >)
	timer := &SLATimer{TargetMinutes: 100, ElapsedMinutes: 80, WarningPct: 80}
	if !timer.IsWarningThresholdReached() {
		t.Error("at exactly warning threshold must be reached (kills >= → > mutant)")
	}
	// one below threshold — must not be reached
	timer2 := &SLATimer{TargetMinutes: 100, ElapsedMinutes: 79, WarningPct: 80}
	if timer2.IsWarningThresholdReached() {
		t.Error("one below warning threshold must not be reached")
	}
	// zero warning pct guard — must return false
	timer3 := &SLATimer{TargetMinutes: 100, ElapsedMinutes: 100, WarningPct: 0}
	if timer3.IsWarningThresholdReached() {
		t.Error("WarningPct=0 must always return false (kills WarningPct <= 0 guard mutant)")
	}
}

// ---------------------------------------------------------------------------
// EscalationLevel.Validate — boundary mutations
// ---------------------------------------------------------------------------

// TestEscalationLevel_MutationKill_LevelOrderBoundaries kills 1-10 boundary mutants.
func TestEscalationLevel_MutationKill_LevelOrderBoundaries(t *testing.T) {
	t.Parallel()
	base := EscalationLevel{
		ThresholdType: ThresholdTypeOnBreach, ActionType: ActionTypeNotify,
	}
	// level_order=1 is valid lower bound
	base.LevelOrder = 1
	if err := base.Validate(); err != nil {
		t.Errorf("LevelOrder=1 must be valid, got: %v", err)
	}
	// level_order=0 is invalid (kills 1 → 0 lower boundary mutant)
	base.LevelOrder = 0
	if err := base.Validate(); err == nil {
		t.Error("LevelOrder=0 must be invalid")
	}
	// level_order=10 is valid upper bound
	base.LevelOrder = 10
	if err := base.Validate(); err != nil {
		t.Errorf("LevelOrder=10 must be valid, got: %v", err)
	}
	// level_order=11 is invalid (kills 10 → 11 upper boundary mutant)
	base.LevelOrder = 11
	if err := base.Validate(); err == nil {
		t.Error("LevelOrder=11 must be invalid")
	}
}

// TestEscalationLevel_MutationKill_ThresholdPctBoundaries kills percentage bounds mutants.
func TestEscalationLevel_MutationKill_ThresholdPctBoundaries(t *testing.T) {
	t.Parallel()
	base := EscalationLevel{
		LevelOrder: 1, ThresholdType: ThresholdTypePercentage, ActionType: ActionTypeNotify,
	}
	// pct=1 is valid lower bound
	base.ThresholdPct = 1
	if err := base.Validate(); err != nil {
		t.Errorf("ThresholdPct=1 must be valid, got: %v", err)
	}
	// pct=0 is invalid
	base.ThresholdPct = 0
	if err := base.Validate(); err == nil {
		t.Error("ThresholdPct=0 must be invalid for percentage type")
	}
	// pct=200 is valid upper bound
	base.ThresholdPct = 200
	if err := base.Validate(); err != nil {
		t.Errorf("ThresholdPct=200 must be valid, got: %v", err)
	}
	// pct=201 is invalid
	base.ThresholdPct = 201
	if err := base.Validate(); err == nil {
		t.Error("ThresholdPct=201 must be invalid (kills <= 200 → < 200 mutant)")
	}
}

// TestEscalationRule_MutationKill_LevelOrderMustIncrease kills ordering check mutant.
func TestEscalationRule_MutationKill_LevelOrderMustIncrease(t *testing.T) {
	t.Parallel()
	// Equal level orders must be rejected
	rule := EscalationRule{
		Name: "Test Rule", PolicyID: "p-1", Priority: "P1",
		Levels: []EscalationLevel{
			{LevelOrder: 1, ThresholdType: ThresholdTypeOnBreach, ActionType: ActionTypeNotify},
			{LevelOrder: 1, ThresholdType: ThresholdTypeOnBreach, ActionType: ActionTypeNotify}, // same order
		},
	}
	if err := rule.Validate(); err == nil {
		t.Error("duplicate level orders must be invalid (kills strictly-increasing check mutant)")
	}

	// Decreasing level orders must be rejected
	rule.Levels[1].LevelOrder = 0
	if err := rule.Validate(); err == nil {
		t.Error("decreasing level orders must be invalid")
	}

	// Strictly increasing must succeed
	rule.Levels[1].LevelOrder = 2
	if err := rule.Validate(); err != nil {
		t.Errorf("strictly increasing level orders must be valid, got: %v", err)
	}
}
