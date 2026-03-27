// Package domain tests for business hours calculation.
// [traces-to: US-INC-05.2.07]
// [traces-to: US-INC-05.2.08]
// [traces-to: US-INC-05.2.06]
package domain

import (
	"encoding/json"
	"testing"
	"time"
)

func TestCalculateBusinessSeconds_24x7_NoSchedule(t *testing.T) {
	// [traces-to: US-INC-05.2.08]
	start := time.Date(2026, 3, 23, 9, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 23, 10, 0, 0, 0, time.UTC) // 1 hour later

	got := CalculateBusinessSeconds(start, end, nil, nil)
	if got != 3600 {
		t.Errorf("expected 3600 seconds for 24/7, got %d", got)
	}
}

func TestCalculateBusinessSeconds_24x7_EmptySchedule(t *testing.T) {
	// [traces-to: US-INC-05.2.08]
	schedule := &BusinessHours{
		Timezone:     "UTC",
		WorkingHours: json.RawMessage(`[]`),
	}
	start := time.Date(2026, 3, 23, 9, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 23, 11, 0, 0, 0, time.UTC)

	got := CalculateBusinessSeconds(start, end, schedule, nil)
	if got != 7200 {
		t.Errorf("expected 7200 seconds for empty schedule (24/7 default), got %d", got)
	}
}

func TestCalculateBusinessSeconds_BusinessDaysOnly(t *testing.T) {
	// [traces-to: US-INC-05.2.07]
	// Schedule: Mon-Fri (1-5), 09:00-17:00
	entries := []WorkingHoursEntry{
		{Day: 1, Start: "09:00", End: "17:00"},
		{Day: 2, Start: "09:00", End: "17:00"},
		{Day: 3, Start: "09:00", End: "17:00"},
		{Day: 4, Start: "09:00", End: "17:00"},
		{Day: 5, Start: "09:00", End: "17:00"},
	}
	wh, _ := json.Marshal(entries)
	schedule := &BusinessHours{
		Timezone:     "UTC",
		WorkingHours: wh,
	}

	// Monday 9:00 to Monday 17:00 = 8 hours = 28800 seconds
	start := time.Date(2026, 3, 23, 9, 0, 0, 0, time.UTC)  // Monday
	end := time.Date(2026, 3, 23, 17, 0, 0, 0, time.UTC)    // Monday EOD

	got := CalculateBusinessSeconds(start, end, schedule, nil)
	if got != 28800 {
		t.Errorf("expected 28800 seconds for full Mon business day, got %d", got)
	}
}

func TestCalculateBusinessSeconds_SkipsWeekend(t *testing.T) {
	// [traces-to: US-INC-05.2.07]
	entries := []WorkingHoursEntry{
		{Day: 1, Start: "09:00", End: "17:00"},
		{Day: 2, Start: "09:00", End: "17:00"},
		{Day: 3, Start: "09:00", End: "17:00"},
		{Day: 4, Start: "09:00", End: "17:00"},
		{Day: 5, Start: "09:00", End: "17:00"},
	}
	wh, _ := json.Marshal(entries)
	schedule := &BusinessHours{
		Timezone:     "UTC",
		WorkingHours: wh,
	}

	// Friday 16:00 to Monday 10:00
	// Friday: 1 hour (16:00-17:00) = 3600
	// Saturday: 0
	// Sunday: 0
	// Monday: 1 hour (09:00-10:00) = 3600
	// Total: 7200
	start := time.Date(2026, 3, 27, 16, 0, 0, 0, time.UTC) // Friday
	end := time.Date(2026, 3, 30, 10, 0, 0, 0, time.UTC)   // Monday

	got := CalculateBusinessSeconds(start, end, schedule, nil)
	if got != 7200 {
		t.Errorf("expected 7200 seconds (skipping weekend), got %d", got)
	}
}

func TestCalculateBusinessSeconds_SkipsHoliday(t *testing.T) {
	// [traces-to: US-INC-05.2.07]
	entries := []WorkingHoursEntry{
		{Day: 1, Start: "09:00", End: "17:00"},
		{Day: 2, Start: "09:00", End: "17:00"},
		{Day: 3, Start: "09:00", End: "17:00"},
		{Day: 4, Start: "09:00", End: "17:00"},
		{Day: 5, Start: "09:00", End: "17:00"},
	}
	wh, _ := json.Marshal(entries)
	schedule := &BusinessHours{
		Timezone:     "UTC",
		WorkingHours: wh,
	}

	// Monday and Tuesday, but Tuesday is a holiday.
	holidays := []*Holiday{
		{HolidayDate: time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC)}, // Tuesday
	}

	// Monday 09:00 to Wednesday 09:00
	// Monday: 8 hours = 28800
	// Tuesday: holiday = 0
	// Wednesday: 0 (09:00 to 09:00 on Wed = no time in window)
	start := time.Date(2026, 3, 23, 9, 0, 0, 0, time.UTC)  // Monday
	end := time.Date(2026, 3, 25, 9, 0, 0, 0, time.UTC)    // Wednesday 9am

	got := CalculateBusinessSeconds(start, end, schedule, holidays)
	if got != 28800 {
		t.Errorf("expected 28800 seconds (skipping holiday), got %d", got)
	}
}

func TestCalculateBusinessSeconds_PartialDay(t *testing.T) {
	// [traces-to: US-INC-05.2.07]
	entries := []WorkingHoursEntry{
		{Day: 1, Start: "09:00", End: "17:00"},
	}
	wh, _ := json.Marshal(entries)
	schedule := &BusinessHours{
		Timezone:     "UTC",
		WorkingHours: wh,
	}

	// Monday 14:00 to Monday 16:00 = 2 hours within window
	start := time.Date(2026, 3, 23, 14, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 23, 16, 0, 0, 0, time.UTC)

	got := CalculateBusinessSeconds(start, end, schedule, nil)
	if got != 7200 {
		t.Errorf("expected 7200 seconds for partial day, got %d", got)
	}
}

func TestCalculateBusinessSeconds_EndBeforeStart(t *testing.T) {
	start := time.Date(2026, 3, 23, 10, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 23, 9, 0, 0, 0, time.UTC)

	got := CalculateBusinessSeconds(start, end, nil, nil)
	if got != 0 {
		t.Errorf("expected 0 for end before start, got %d", got)
	}
}

func TestStatusIndicator(t *testing.T) {
	// [traces-to: US-INC-05.2.06]
	tests := []struct {
		elapsed  int
		target   int
		expected string
	}{
		{0, 100, "green"},
		{50, 100, "green"},
		{74, 100, "green"},
		{75, 100, "yellow"},
		{89, 100, "yellow"},
		{100, 100, "red"},
		{150, 100, "red"},
		{0, 0, "red"},
	}

	for _, tt := range tests {
		got := StatusIndicator(tt.elapsed, tt.target)
		if got != tt.expected {
			t.Errorf("StatusIndicator(%d, %d) = %s, want %s", tt.elapsed, tt.target, got, tt.expected)
		}
	}
}
