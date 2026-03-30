// Package domain provides domain entity types for the SLA service.
// [traces-to: US-INC-05.0.01, US-INC-05.0.02, US-INC-05.0.03, US-INC-05.0.04]
// [traces-to: US-INC-05.0.05, US-INC-05.0.06]
// [traces-to: US-INC-05.1.01, US-INC-05.1.02, US-INC-05.1.03, US-INC-05.1.04]
// [traces-to: US-INC-05.1.05, US-INC-05.1.06]
// [traces-to: US-INC-05.3.01, US-INC-05.3.02, US-INC-05.3.03, US-INC-05.3.04]
// [traces-to: US-INC-05.3.05, US-INC-05.3.06, US-INC-05.3.07, US-INC-05.3.08]
// [traces-to: US-INC-05.3.09]
package domain

import (
	"fmt"
	"time"
)

// WorkingDay defines working hours for a single day of the week.
type WorkingDay struct {
	Day   int    `msgpack:"day"`   // 0=Sun, 1=Mon, ..., 6=Sat
	Start string `msgpack:"start"` // "09:00" (HH:MM)
	End   string `msgpack:"end"`   // "17:00" (HH:MM)
}

// Validate checks the working day fields are valid.
func (wd *WorkingDay) Validate() error {
	if wd.Day < 0 || wd.Day > 6 {
		return fmt.Errorf("day must be 0-6, got %d", wd.Day)
	}
	if !isValidTimeHHMM(wd.Start) {
		return fmt.Errorf("invalid start time %q", wd.Start)
	}
	if !isValidTimeHHMM(wd.End) {
		return fmt.Errorf("invalid end time %q", wd.End)
	}
	if wd.Start >= wd.End {
		return fmt.Errorf("start %q must be before end %q", wd.Start, wd.End)
	}
	return nil
}

func isValidTimeHHMM(s string) bool {
	if len(s) != 5 || s[2] != ':' {
		return false
	}
	_, err := time.Parse("15:04", s)
	return err == nil
}

// BusinessHoursSchedule defines working hours for SLA calculations.
type BusinessHoursSchedule struct {
	ID          string       `msgpack:"id"`
	TenantID    string       `msgpack:"tenant_id"`
	Name        string       `msgpack:"name"`
	Timezone    string       `msgpack:"timezone"`
	WorkingDays []WorkingDay `msgpack:"working_days"`
	IsDefault   bool         `msgpack:"is_default"`
	Version     int          `msgpack:"version"`
	IsDeleted   bool         `msgpack:"is_deleted"`
	CreatedAt   time.Time    `msgpack:"created_at"`
	UpdatedAt   time.Time    `msgpack:"updated_at"`
}

// Validate checks that the business hours schedule is valid.
func (bhs *BusinessHoursSchedule) Validate() error {
	if bhs.Name == "" {
		return fmt.Errorf("name is required")
	}
	if bhs.Timezone == "" {
		return fmt.Errorf("timezone is required")
	}
	if _, err := time.LoadLocation(bhs.Timezone); err != nil {
		return fmt.Errorf("invalid timezone %q: %w", bhs.Timezone, err)
	}
	seen := make(map[int]bool)
	for _, wd := range bhs.WorkingDays {
		if err := wd.Validate(); err != nil {
			return fmt.Errorf("working_day[%d]: %w", wd.Day, err)
		}
		if seen[wd.Day] {
			return fmt.Errorf("duplicate working day %d", wd.Day)
		}
		seen[wd.Day] = true
	}
	return nil
}

// IsWithinHours checks if the given UTC time falls within business hours.
func (bhs *BusinessHoursSchedule) IsWithinHours(t time.Time) bool {
	loc, err := time.LoadLocation(bhs.Timezone)
	if err != nil {
		return false
	}
	localT := t.In(loc)
	weekday := int(localT.Weekday())
	hhmm := localT.Format("15:04")

	for _, wd := range bhs.WorkingDays {
		if wd.Day == weekday && hhmm >= wd.Start && hhmm < wd.End {
			return true
		}
	}
	return false
}

// NextBusinessTime returns the next moment within business hours at or after t.
func (bhs *BusinessHoursSchedule) NextBusinessTime(t time.Time) time.Time {
	if bhs.IsWithinHours(t) {
		return t
	}
	loc, err := time.LoadLocation(bhs.Timezone)
	if err != nil {
		return t
	}
	localT := t.In(loc)
	// Search up to 8 days ahead to handle any week configuration.
	for d := 0; d < 8; d++ {
		candidate := localT.AddDate(0, 0, d)
		weekday := int(candidate.Weekday())
		for _, wd := range bhs.WorkingDays {
			if wd.Day != weekday {
				continue
			}
			startH, startM := parseHHMM(wd.Start)
			startOfDay := time.Date(candidate.Year(), candidate.Month(), candidate.Day(),
				startH, startM, 0, 0, loc)
			if d == 0 && localT.After(startOfDay) {
				// Already past start today, skip
				continue
			}
			return startOfDay.UTC()
		}
	}
	return t
}

// CalculateBusinessMinutes calculates elapsed business minutes between start and end.
func (bhs *BusinessHoursSchedule) CalculateBusinessMinutes(start, end time.Time) int {
	if end.Before(start) {
		return 0
	}
	loc, err := time.LoadLocation(bhs.Timezone)
	if err != nil {
		return 0
	}
	total := 0
	cursor := start
	for cursor.Before(end) {
		localC := cursor.In(loc)
		weekday := int(localC.Weekday())
		found := false
		for _, wd := range bhs.WorkingDays {
			if wd.Day != weekday {
				continue
			}
			found = true
			startH, startM := parseHHMM(wd.Start)
			endH, endM := parseHHMM(wd.End)
			dayStart := time.Date(localC.Year(), localC.Month(), localC.Day(),
				startH, startM, 0, 0, loc).UTC()
			dayEnd := time.Date(localC.Year(), localC.Month(), localC.Day(),
				endH, endM, 0, 0, loc).UTC()
			// Clamp cursor and end to the business window
			effectiveStart := cursor
			if effectiveStart.Before(dayStart) {
				effectiveStart = dayStart
			}
			effectiveEnd := end
			if effectiveEnd.After(dayEnd) {
				effectiveEnd = dayEnd
			}
			if effectiveStart.Before(effectiveEnd) {
				total += int(effectiveEnd.Sub(effectiveStart).Minutes())
			}
			break
		}
		if !found {
			// Not a working day, skip to next day
		}
		// Advance to next day midnight
		nextDay := time.Date(localC.Year(), localC.Month(), localC.Day()+1,
			0, 0, 0, 0, loc).UTC()
		cursor = nextDay
	}
	return total
}

func parseHHMM(s string) (int, int) {
	t, _ := time.Parse("15:04", s)
	return t.Hour(), t.Minute()
}

// Holiday represents a non-working day.
type Holiday struct {
	ID              string    `msgpack:"id"`
	TenantID        string    `msgpack:"tenant_id"`
	BusinessHoursID string    `msgpack:"business_hours_id"`
	Name            string    `msgpack:"name"`
	Date            string    `msgpack:"date"` // YYYY-MM-DD
	Version         int       `msgpack:"version"`
	IsDeleted       bool      `msgpack:"is_deleted"`
	CreatedAt       time.Time `msgpack:"created_at"`
}

// Validate checks the holiday fields.
func (h *Holiday) Validate() error {
	if h.Name == "" {
		return fmt.Errorf("holiday name is required")
	}
	if h.Date == "" {
		return fmt.Errorf("holiday date is required")
	}
	if _, err := time.Parse("2006-01-02", h.Date); err != nil {
		return fmt.Errorf("invalid holiday date %q: %w", h.Date, err)
	}
	return nil
}

// ScheduleType defines SLA schedule modes.
const (
	ScheduleType24x7          = "24x7"
	ScheduleTypeBusinessHours = "business_hours"
)

// SLAPolicy represents a service level agreement policy.
type SLAPolicy struct {
	ID              string    `msgpack:"id"`
	TenantID        string    `msgpack:"tenant_id"`
	Name            string    `msgpack:"name"`
	Description     string    `msgpack:"description"`
	ScheduleType    string    `msgpack:"schedule_type"`
	BusinessHoursID string    `msgpack:"business_hours_id"`
	IsDefault       bool      `msgpack:"is_default"`
	IsActive        bool      `msgpack:"is_active"`
	Version         int       `msgpack:"version"`
	IsDeleted       bool      `msgpack:"is_deleted"`
	CreatedAt       time.Time `msgpack:"created_at"`
	UpdatedAt       time.Time `msgpack:"updated_at"`
}

// Validate checks the SLA policy fields.
func (p *SLAPolicy) Validate() error {
	if p.Name == "" {
		return fmt.Errorf("policy name is required")
	}
	if p.ScheduleType != ScheduleType24x7 && p.ScheduleType != ScheduleTypeBusinessHours {
		return fmt.Errorf("schedule_type must be %q or %q", ScheduleType24x7, ScheduleTypeBusinessHours)
	}
	if p.ScheduleType == ScheduleTypeBusinessHours && p.BusinessHoursID == "" {
		return fmt.Errorf("business_hours_id is required when schedule_type is business_hours")
	}
	return nil
}

// ValidPriorities are the supported incident priority levels.
var ValidPriorities = []string{"P1", "P2", "P3", "P4"}

// IsValidPriority checks if priority is valid.
func IsValidPriority(p string) bool {
	for _, vp := range ValidPriorities {
		if p == vp {
			return true
		}
	}
	return false
}

// SLATarget defines response/resolution time targets per priority.
type SLATarget struct {
	ID                    string `msgpack:"id"`
	TenantID              string `msgpack:"tenant_id"`
	PolicyID              string `msgpack:"policy_id"`
	Priority              string `msgpack:"priority"`
	ResponseTimeMinutes   int    `msgpack:"response_time_minutes"`
	ResolutionTimeMinutes int    `msgpack:"resolution_time_minutes"`
	WarningThresholdPct   int    `msgpack:"warning_threshold_pct"`
	CriticalThresholdPct  int    `msgpack:"critical_threshold_pct"`
	Version               int    `msgpack:"version"`
	IsDeleted             bool   `msgpack:"is_deleted"`
}

// Validate checks the SLA target fields.
func (t *SLATarget) Validate() error {
	if t.PolicyID == "" {
		return fmt.Errorf("policy_id is required")
	}
	if !IsValidPriority(t.Priority) {
		return fmt.Errorf("invalid priority %q", t.Priority)
	}
	if t.ResponseTimeMinutes <= 0 {
		return fmt.Errorf("response_time_minutes must be positive")
	}
	if t.ResolutionTimeMinutes <= 0 {
		return fmt.Errorf("resolution_time_minutes must be positive")
	}
	if t.ResponseTimeMinutes >= t.ResolutionTimeMinutes {
		return fmt.Errorf("response_time must be less than resolution_time")
	}
	if t.WarningThresholdPct < 1 || t.WarningThresholdPct > 99 {
		return fmt.Errorf("warning_threshold_pct must be 1-99")
	}
	if t.CriticalThresholdPct <= t.WarningThresholdPct || t.CriticalThresholdPct > 100 {
		return fmt.Errorf("critical_threshold_pct must be > warning and <= 100")
	}
	return nil
}

// DefaultWarningPct is the default SLA warning threshold.
const DefaultWarningPct = 80

// DefaultCriticalPct is the default SLA critical threshold.
const DefaultCriticalPct = 90
