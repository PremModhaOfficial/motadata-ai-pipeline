// Package domain tests for business hours, SLA policy, and SLA target models.
// [traces-to: US-INC-05.0.01/TS-01, US-INC-05.0.02/TS-01, US-INC-05.0.03/TS-01]
// [traces-to: US-INC-05.0.04/TS-01, US-INC-05.0.05/TS-01, US-INC-05.0.06/TS-01]
// [traces-to: US-INC-05.1.01/TS-01, US-INC-05.1.02/TS-01, US-INC-05.1.03/TS-01]
// [traces-to: US-INC-05.1.04/TS-01, US-INC-05.1.05/TS-01]
package domain

import (
	"testing"
	"time"
)

func TestWorkingDay_Validate(t *testing.T) {
	// [traces-to: US-INC-05.0.02/TS-01]
	tests := []struct {
		name    string
		wd      WorkingDay
		wantErr bool
	}{
		{"valid", WorkingDay{Day: 1, Start: "09:00", End: "17:00"}, false},
		{"invalid day -1", WorkingDay{Day: -1, Start: "09:00", End: "17:00"}, true},
		{"invalid day 7", WorkingDay{Day: 7, Start: "09:00", End: "17:00"}, true},
		{"invalid start", WorkingDay{Day: 1, Start: "25:00", End: "17:00"}, true},
		{"start >= end", WorkingDay{Day: 1, Start: "17:00", End: "09:00"}, true},
		{"same start and end", WorkingDay{Day: 1, Start: "09:00", End: "09:00"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.wd.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestBusinessHoursSchedule_Validate(t *testing.T) {
	// [traces-to: US-INC-05.0.01/TS-01]
	tests := []struct {
		name    string
		bhs     BusinessHoursSchedule
		wantErr bool
	}{
		{
			name: "valid schedule",
			bhs: BusinessHoursSchedule{
				Name:     "Standard",
				Timezone: "America/New_York",
				WorkingDays: []WorkingDay{
					{Day: 1, Start: "09:00", End: "17:00"},
					{Day: 2, Start: "09:00", End: "17:00"},
				},
			},
			wantErr: false,
		},
		{name: "empty name", bhs: BusinessHoursSchedule{Timezone: "UTC"}, wantErr: true},
		{name: "empty timezone", bhs: BusinessHoursSchedule{Name: "Test"}, wantErr: true},
		{name: "invalid timezone", bhs: BusinessHoursSchedule{Name: "Test", Timezone: "Invalid/Zone"}, wantErr: true},
		{
			name: "duplicate days",
			bhs: BusinessHoursSchedule{
				Name:     "Dup",
				Timezone: "UTC",
				WorkingDays: []WorkingDay{
					{Day: 1, Start: "09:00", End: "17:00"},
					{Day: 1, Start: "10:00", End: "18:00"},
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.bhs.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestBusinessHoursSchedule_IsWithinHours(t *testing.T) {
	// [traces-to: US-INC-05.0.05/TS-01]
	bhs := &BusinessHoursSchedule{
		Name:     "Standard",
		Timezone: "UTC",
		WorkingDays: []WorkingDay{
			{Day: 1, Start: "09:00", End: "17:00"}, // Monday
			{Day: 2, Start: "09:00", End: "17:00"}, // Tuesday
			{Day: 3, Start: "09:00", End: "17:00"}, // Wednesday
			{Day: 4, Start: "09:00", End: "17:00"}, // Thursday
			{Day: 5, Start: "09:00", End: "17:00"}, // Friday
		},
	}

	tests := []struct {
		name string
		t    time.Time
		want bool
	}{
		{"monday 10am", time.Date(2026, 3, 30, 10, 0, 0, 0, time.UTC), true},  // Monday
		{"monday 8am", time.Date(2026, 3, 30, 8, 0, 0, 0, time.UTC), false},   // Before hours
		{"monday 5pm", time.Date(2026, 3, 30, 17, 0, 0, 0, time.UTC), false},   // At closing
		{"sunday noon", time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC), false},  // Weekend
		{"saturday noon", time.Date(2026, 3, 28, 12, 0, 0, 0, time.UTC), false}, // Weekend
		{"friday 4:59pm", time.Date(2026, 3, 27, 16, 59, 0, 0, time.UTC), true}, // Within
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := bhs.IsWithinHours(tt.t)
			if got != tt.want {
				t.Errorf("IsWithinHours(%v) = %v, want %v", tt.t, got, tt.want)
			}
		})
	}
}

func TestBusinessHoursSchedule_IsWithinHours_Timezone(t *testing.T) {
	// [traces-to: US-INC-05.0.06/TS-01] — timezone awareness
	bhs := &BusinessHoursSchedule{
		Name:     "IST Schedule",
		Timezone: "Asia/Kolkata",
		WorkingDays: []WorkingDay{
			{Day: 1, Start: "09:00", End: "18:00"}, // Monday
		},
	}

	// Monday March 30 2026, 10:00 IST = 04:30 UTC
	utcTime := time.Date(2026, 3, 30, 4, 30, 0, 0, time.UTC)
	if !bhs.IsWithinHours(utcTime) {
		t.Error("expected 10:00 IST to be within hours")
	}

	// Monday March 30 2026, 03:00 UTC = 08:30 IST (before 09:00)
	utcEarly := time.Date(2026, 3, 30, 3, 0, 0, 0, time.UTC)
	if bhs.IsWithinHours(utcEarly) {
		t.Error("expected 08:30 IST to be outside hours")
	}
}

func TestBusinessHoursSchedule_NextBusinessTime(t *testing.T) {
	// [traces-to: US-INC-05.0.05/TS-01]
	bhs := &BusinessHoursSchedule{
		Name:     "Standard",
		Timezone: "UTC",
		WorkingDays: []WorkingDay{
			{Day: 1, Start: "09:00", End: "17:00"},
			{Day: 2, Start: "09:00", End: "17:00"},
			{Day: 3, Start: "09:00", End: "17:00"},
			{Day: 4, Start: "09:00", End: "17:00"},
			{Day: 5, Start: "09:00", End: "17:00"},
		},
	}

	// Saturday morning -> should return Monday 09:00
	sat := time.Date(2026, 3, 28, 10, 0, 0, 0, time.UTC)
	next := bhs.NextBusinessTime(sat)
	expected := time.Date(2026, 3, 30, 9, 0, 0, 0, time.UTC)
	if !next.Equal(expected) {
		t.Errorf("NextBusinessTime(%v) = %v, want %v", sat, next, expected)
	}

	// Monday 10am (already within) -> returns same time
	mon := time.Date(2026, 3, 30, 10, 0, 0, 0, time.UTC)
	next = bhs.NextBusinessTime(mon)
	if !next.Equal(mon) {
		t.Errorf("NextBusinessTime(%v) = %v, want %v (same time)", mon, next, mon)
	}
}

func TestBusinessHoursSchedule_CalculateBusinessMinutes(t *testing.T) {
	// [traces-to: US-INC-05.0.05/TS-01]
	bhs := &BusinessHoursSchedule{
		Name:     "Standard",
		Timezone: "UTC",
		WorkingDays: []WorkingDay{
			{Day: 1, Start: "09:00", End: "17:00"}, // Mon
			{Day: 2, Start: "09:00", End: "17:00"}, // Tue
		},
	}

	// Monday 09:00 to Monday 12:00 = 180 minutes
	start := time.Date(2026, 3, 30, 9, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 30, 12, 0, 0, 0, time.UTC)
	got := bhs.CalculateBusinessMinutes(start, end)
	if got != 180 {
		t.Errorf("CalculateBusinessMinutes = %d, want 180", got)
	}

	// Monday 09:00 to Tuesday 12:00 = 480 (Mon full) + 180 (Tue morning) = 660
	end2 := time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC)
	got2 := bhs.CalculateBusinessMinutes(start, end2)
	if got2 != 660 {
		t.Errorf("CalculateBusinessMinutes = %d, want 660", got2)
	}

	// End before start = 0
	got3 := bhs.CalculateBusinessMinutes(end, start)
	if got3 != 0 {
		t.Errorf("CalculateBusinessMinutes reverse = %d, want 0", got3)
	}
}

func TestHoliday_Validate(t *testing.T) {
	// [traces-to: US-INC-05.0.03/TS-01]
	tests := []struct {
		name    string
		h       Holiday
		wantErr bool
	}{
		{"valid", Holiday{Name: "New Year", Date: "2026-01-01"}, false},
		{"empty name", Holiday{Date: "2026-01-01"}, true},
		{"empty date", Holiday{Name: "Test"}, true},
		{"invalid date", Holiday{Name: "Test", Date: "not-a-date"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.h.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSLAPolicy_Validate(t *testing.T) {
	// [traces-to: US-INC-05.1.01/TS-01]
	tests := []struct {
		name    string
		p       SLAPolicy
		wantErr bool
	}{
		{"valid 24x7", SLAPolicy{Name: "Default", ScheduleType: ScheduleType24x7}, false},
		{"valid bh", SLAPolicy{Name: "BH", ScheduleType: ScheduleTypeBusinessHours, BusinessHoursID: "bh-1"}, false},
		{"empty name", SLAPolicy{ScheduleType: ScheduleType24x7}, true},
		{"invalid type", SLAPolicy{Name: "Bad", ScheduleType: "invalid"}, true},
		{"bh without id", SLAPolicy{Name: "BH", ScheduleType: ScheduleTypeBusinessHours}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.p.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSLATarget_Validate(t *testing.T) {
	// [traces-to: US-INC-05.1.01/TS-01, US-INC-05.1.02/TS-01]
	tests := []struct {
		name    string
		target  SLATarget
		wantErr bool
	}{
		{
			"valid", SLATarget{
				PolicyID: "pol-1", Priority: "P1",
				ResponseTimeMinutes: 30, ResolutionTimeMinutes: 240,
				WarningThresholdPct: 80, CriticalThresholdPct: 90,
			}, false,
		},
		{"invalid priority", SLATarget{PolicyID: "p", Priority: "P5", ResponseTimeMinutes: 30, ResolutionTimeMinutes: 240, WarningThresholdPct: 80, CriticalThresholdPct: 90}, true},
		{"zero response", SLATarget{PolicyID: "p", Priority: "P1", ResponseTimeMinutes: 0, ResolutionTimeMinutes: 240, WarningThresholdPct: 80, CriticalThresholdPct: 90}, true},
		{"response >= resolution", SLATarget{PolicyID: "p", Priority: "P1", ResponseTimeMinutes: 240, ResolutionTimeMinutes: 240, WarningThresholdPct: 80, CriticalThresholdPct: 90}, true},
		{"warning > critical", SLATarget{PolicyID: "p", Priority: "P1", ResponseTimeMinutes: 30, ResolutionTimeMinutes: 240, WarningThresholdPct: 95, CriticalThresholdPct: 90}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.target.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestIsValidPriority(t *testing.T) {
	// [traces-to: US-INC-05.1.01/TS-01]
	valid := []string{"P1", "P2", "P3", "P4"}
	for _, p := range valid {
		if !IsValidPriority(p) {
			t.Errorf("IsValidPriority(%q) = false, want true", p)
		}
	}
	invalid := []string{"P0", "P5", "high", ""}
	for _, p := range invalid {
		if IsValidPriority(p) {
			t.Errorf("IsValidPriority(%q) = true, want false", p)
		}
	}
}
