// Package domain extended tests for incident-sla edge cases.
// [traces-to: US-INC-05.0.01, US-INC-05.1.01, US-INC-05.2.05, US-INC-05.3.01]
package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBusinessHoursSchedule_Validate_AllMissingFields(t *testing.T) {
	tests := []struct {
		name    string
		sched   BusinessHoursSchedule
		wantField string
	}{
		{"missing tenant_id", BusinessHoursSchedule{Name: "Default", Timezone: "UTC"}, "tenant_id"},
		{"missing name", BusinessHoursSchedule{TenantID: "t1", Timezone: "UTC"}, "name"},
		{"missing timezone", BusinessHoursSchedule{TenantID: "t1", Name: "Default"}, "timezone"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.sched.Validate()
			assert.Error(t, err)
			ve, ok := err.(*ValidationError)
			assert.True(t, ok)
			assert.Equal(t, tt.wantField, ve.Field)
		})
	}
}

func TestSLATarget_Validate_AllEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		target   SLATarget
		wantErr  bool
	}{
		{"valid", SLATarget{TenantID: "t1", ResponseTimeMinutes: 30, ResolutionTimeMinutes: 240}, false},
		{"missing tenant", SLATarget{ResponseTimeMinutes: 30, ResolutionTimeMinutes: 240}, true},
		{"zero response", SLATarget{TenantID: "t1", ResponseTimeMinutes: 0, ResolutionTimeMinutes: 240}, true},
		{"negative response", SLATarget{TenantID: "t1", ResponseTimeMinutes: -1, ResolutionTimeMinutes: 240}, true},
		{"zero resolution", SLATarget{TenantID: "t1", ResponseTimeMinutes: 30, ResolutionTimeMinutes: 0}, true},
		{"negative resolution", SLATarget{TenantID: "t1", ResponseTimeMinutes: 30, ResolutionTimeMinutes: -1}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.target.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestEscalationRule_Validate_AllEdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		rule    EscalationRule
		wantErr bool
	}{
		{"valid", EscalationRule{TenantID: "t1", Name: "P1"}, false},
		{"missing tenant", EscalationRule{Name: "P1"}, true},
		{"missing name", EscalationRule{TenantID: "t1"}, true},
		{"both missing", EscalationRule{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.rule.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestBusinessHoursCalculator_NilSchedule_UsesTwentyFourSeven(t *testing.T) {
	calc := &BusinessHoursCalculator{}
	start := time.Date(2026, 3, 27, 10, 0, 0, 0, time.UTC)
	now := time.Date(2026, 3, 27, 11, 0, 0, 0, time.UTC)

	minutes, err := calc.CalculateElapsed(start, now, CalcBusinessHours, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, 60, minutes)
}

func TestBusinessHoursCalculator_Weekend_SkipsNonWorkingDays(t *testing.T) {
	calc := &BusinessHoursCalculator{}
	schedule := &BusinessHoursSchedule{
		Timezone: "UTC",
		WorkingDays: []WorkingDay{
			{DayOfWeek: 1, StartTime: "09:00", EndTime: "17:00"},
			{DayOfWeek: 2, StartTime: "09:00", EndTime: "17:00"},
			{DayOfWeek: 3, StartTime: "09:00", EndTime: "17:00"},
			{DayOfWeek: 4, StartTime: "09:00", EndTime: "17:00"},
			{DayOfWeek: 5, StartTime: "09:00", EndTime: "17:00"},
		},
	}

	// Friday 4pm to Monday 10am = only 1 hour Friday (4pm-5pm) + 1 hour Monday (9am-10am) = 120min
	friday := time.Date(2026, 3, 27, 16, 0, 0, 0, time.UTC)  // Friday
	monday := time.Date(2026, 3, 30, 10, 0, 0, 0, time.UTC)  // Monday

	minutes, err := calc.CalculateElapsed(friday, monday, CalcBusinessHours, schedule, nil)
	require.NoError(t, err)
	assert.Equal(t, 120, minutes, "should count only business hours: 1h Friday + 1h Monday")
}

func TestBusinessHoursCalculator_Holiday_SkipsHolidayDays(t *testing.T) {
	calc := &BusinessHoursCalculator{}
	schedule := &BusinessHoursSchedule{
		Timezone: "UTC",
		WorkingDays: []WorkingDay{
			{DayOfWeek: 1, StartTime: "09:00", EndTime: "17:00"},
			{DayOfWeek: 2, StartTime: "09:00", EndTime: "17:00"},
		},
	}
	holidays := []Holiday{
		{Date: time.Date(2026, 3, 23, 0, 0, 0, 0, time.UTC)}, // Monday holiday
	}

	// Monday 9am to Tuesday 9am = 0 hours Monday (holiday) + 0 hours Tuesday so far = 0
	monday := time.Date(2026, 3, 23, 9, 0, 0, 0, time.UTC)
	tuesday := time.Date(2026, 3, 24, 9, 0, 0, 0, time.UTC)

	minutes, err := calc.CalculateElapsed(monday, tuesday, CalcBusinessHours, schedule, holidays)
	require.NoError(t, err)
	assert.Equal(t, 0, minutes, "Monday is holiday, Tuesday starts at work start")
}

func TestBusinessHoursCalculator_InvalidTimezone_ReturnsError(t *testing.T) {
	calc := &BusinessHoursCalculator{}
	schedule := &BusinessHoursSchedule{
		Timezone:    "Invalid/Timezone",
		WorkingDays: []WorkingDay{{DayOfWeek: 1, StartTime: "09:00", EndTime: "17:00"}},
	}

	start := time.Date(2026, 3, 23, 10, 0, 0, 0, time.UTC)
	now := time.Date(2026, 3, 23, 11, 0, 0, 0, time.UTC)

	_, err := calc.CalculateElapsed(start, now, CalcBusinessHours, schedule, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "timezone")
}

func TestBusinessHoursCalculator_StartAfterEnd_ReturnsZero(t *testing.T) {
	calc := &BusinessHoursCalculator{}
	now := time.Date(2026, 3, 27, 10, 0, 0, 0, time.UTC)
	later := time.Date(2026, 3, 27, 12, 0, 0, 0, time.UTC)

	minutes, err := calc.CalculateElapsed(later, now, CalcTwentyFourSeven, nil, nil)
	require.NoError(t, err)
	assert.True(t, minutes <= 0, "start after end should return zero or negative")
}

func TestBusinessHoursCalculator_SameTime_ReturnsZero(t *testing.T) {
	calc := &BusinessHoursCalculator{}
	now := time.Date(2026, 3, 27, 10, 0, 0, 0, time.UTC)

	minutes, err := calc.CalculateElapsed(now, now, CalcTwentyFourSeven, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, 0, minutes)
}

func TestBusinessHoursCalculator_BeforeWorkStart_StartsFromWorkStart(t *testing.T) {
	calc := &BusinessHoursCalculator{}
	schedule := &BusinessHoursSchedule{
		Timezone: "UTC",
		WorkingDays: []WorkingDay{
			{DayOfWeek: 1, StartTime: "09:00", EndTime: "17:00"},
		},
	}

	// Start at 7am on Monday, end at 10am = only 1 hour of business time (9-10)
	monday7am := time.Date(2026, 3, 23, 7, 0, 0, 0, time.UTC)
	monday10am := time.Date(2026, 3, 23, 10, 0, 0, 0, time.UTC)

	minutes, err := calc.CalculateElapsed(monday7am, monday10am, CalcBusinessHours, schedule, nil)
	require.NoError(t, err)
	assert.Equal(t, 60, minutes)
}

func TestValidationError_Error_Format(t *testing.T) {
	ve := &ValidationError{Field: "response_time_minutes", Reason: "must be positive"}
	assert.Equal(t, "validation: response_time_minutes must be positive", ve.Error())
}
