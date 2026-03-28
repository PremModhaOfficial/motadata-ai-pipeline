// [traces-to: US-INC-05.0.01, US-INC-05.2.05]
package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBusinessHoursSchedule_Validate(t *testing.T) {
	tests := []struct {
		name    string
		sched   BusinessHoursSchedule
		wantErr bool
	}{
		{name: "valid", sched: BusinessHoursSchedule{TenantID: "t1", Name: "Default", Timezone: "UTC"}, wantErr: false},
		{name: "empty name", sched: BusinessHoursSchedule{TenantID: "t1", Timezone: "UTC"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.sched.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSLATarget_Validate(t *testing.T) {
	tests := []struct {
		name    string
		target  SLATarget
		wantErr bool
	}{
		{name: "valid", target: SLATarget{TenantID: "t1", ResponseTimeMinutes: 30, ResolutionTimeMinutes: 240}, wantErr: false},
		{name: "zero response", target: SLATarget{TenantID: "t1", ResolutionTimeMinutes: 240}, wantErr: true},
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

func TestBusinessHoursCalculator_TwentyFourSeven(t *testing.T) {
	calc := &BusinessHoursCalculator{}
	start := time.Date(2026, 3, 27, 10, 0, 0, 0, time.UTC)
	now := time.Date(2026, 3, 27, 12, 30, 0, 0, time.UTC)

	minutes, err := calc.CalculateElapsed(start, now, CalcTwentyFourSeven, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, 150, minutes)
}

func TestBusinessHoursCalculator_BusinessHours(t *testing.T) {
	calc := &BusinessHoursCalculator{}
	schedule := &BusinessHoursSchedule{
		Timezone: "UTC",
		WorkingDays: []WorkingDay{
			{DayOfWeek: 1, StartTime: "09:00", EndTime: "17:00"}, // Monday
			{DayOfWeek: 2, StartTime: "09:00", EndTime: "17:00"}, // Tuesday
			{DayOfWeek: 3, StartTime: "09:00", EndTime: "17:00"}, // Wednesday
			{DayOfWeek: 4, StartTime: "09:00", EndTime: "17:00"}, // Thursday
			{DayOfWeek: 5, StartTime: "09:00", EndTime: "17:00"}, // Friday
		},
	}

	// Start Monday 10am, end Monday 3pm = 5 hours = 300 minutes
	start := time.Date(2026, 3, 23, 10, 0, 0, 0, time.UTC) // Monday
	now := time.Date(2026, 3, 23, 15, 0, 0, 0, time.UTC)

	minutes, err := calc.CalculateElapsed(start, now, CalcBusinessHours, schedule, nil)
	require.NoError(t, err)
	assert.Equal(t, 300, minutes)
}

func TestEscalationRule_Validate(t *testing.T) {
	rule := EscalationRule{TenantID: "t1", Name: "P1 Escalation"}
	assert.NoError(t, rule.Validate())

	rule.Name = ""
	assert.Error(t, rule.Validate())
}
