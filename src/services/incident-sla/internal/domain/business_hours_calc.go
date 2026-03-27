// Package domain provides business hours calculation for SLA elapsed time.
// [traces-to: US-INC-05.2.07]
// [traces-to: US-INC-05.2.08]
package domain

import (
	"encoding/json"
	"time"
)

// CalculateBusinessSeconds calculates the number of business seconds between
// start and end, respecting the given schedule's working hours and holidays.
// If schedule is nil or has empty working hours, defaults to 24/7 (all seconds count).
func CalculateBusinessSeconds(start, end time.Time, schedule *BusinessHours, holidays []*Holiday) int {
	if end.Before(start) || end.Equal(start) {
		return 0
	}

	// Default 24/7 if no schedule provided.
	if schedule == nil || len(schedule.WorkingHours) == 0 || string(schedule.WorkingHours) == "[]" || string(schedule.WorkingHours) == "null" {
		return int(end.Sub(start).Seconds())
	}

	var entries []WorkingHoursEntry
	if err := json.Unmarshal(schedule.WorkingHours, &entries); err != nil || len(entries) == 0 {
		return int(end.Sub(start).Seconds())
	}

	loc, err := time.LoadLocation(schedule.Timezone)
	if err != nil {
		loc = time.UTC
	}

	// Convert to the schedule timezone.
	startLocal := start.In(loc)
	endLocal := end.In(loc)

	// Build holiday set for fast lookup (date string -> bool).
	holidaySet := make(map[string]bool, len(holidays))
	for _, h := range holidays {
		dateStr := h.HolidayDate.In(loc).Format("2006-01-02")
		holidaySet[dateStr] = true
	}

	// Build per-weekday working windows.
	// day 0=Sunday through 6=Saturday.
	type window struct {
		startMin int // minutes from midnight
		endMin   int
	}
	dayWindows := make(map[int][]window)
	for _, e := range entries {
		sh, sm := parseHourMin(e.Start)
		eh, em := parseHourMin(e.End)
		dayWindows[e.Day] = append(dayWindows[e.Day], window{
			startMin: sh*60 + sm,
			endMin:   eh*60 + em,
		})
	}

	totalSeconds := 0
	current := startLocal

	for current.Before(endLocal) {
		dateStr := current.Format("2006-01-02")
		weekday := int(current.Weekday())

		// Skip holidays.
		if holidaySet[dateStr] {
			current = nextDay(current)
			continue
		}

		windows, ok := dayWindows[weekday]
		if !ok || len(windows) == 0 {
			current = nextDay(current)
			continue
		}

		// Calculate overlap between current time range and each window for this day.
		dayEnd := endOfDay(current)
		if dayEnd.After(endLocal) {
			dayEnd = endLocal
		}

		for _, w := range windows {
			wStart := time.Date(current.Year(), current.Month(), current.Day(), w.startMin/60, w.startMin%60, 0, 0, loc)
			wEnd := time.Date(current.Year(), current.Month(), current.Day(), w.endMin/60, w.endMin%60, 0, 0, loc)

			// Clamp to [current, dayEnd].
			overlapStart := maxTime(current, wStart)
			overlapEnd := minTime(dayEnd, wEnd)

			if overlapStart.Before(overlapEnd) {
				totalSeconds += int(overlapEnd.Sub(overlapStart).Seconds())
			}
		}

		current = nextDay(current)
	}

	return totalSeconds
}

// StatusIndicator returns "green", "yellow", or "red" based on percent elapsed.
// [traces-to: US-INC-05.2.06]
func StatusIndicator(elapsedSeconds, targetSeconds int) string {
	if targetSeconds <= 0 {
		return "red"
	}
	pct := (elapsedSeconds * 100) / targetSeconds
	if pct >= 100 {
		return "red"
	}
	if pct >= 75 {
		return "yellow"
	}
	return "green"
}

func parseHourMin(s string) (int, int) {
	if len(s) != 5 {
		return 0, 0
	}
	h := int(s[0]-'0')*10 + int(s[1]-'0')
	m := int(s[3]-'0')*10 + int(s[4]-'0')
	return h, m
}

func nextDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
}

func endOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
