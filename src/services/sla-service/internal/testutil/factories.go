//go:build testing

// Package testutil provides typed factory functions for sla-service domain entities.
// Every factory returns a NEW object — never shared state.
// [traces-to: US-INC-05.0.01, US-INC-05.1.01, US-INC-05.3.01]
package testutil

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/motadata/platform/services/sla-service/internal/domain"
)

const (
	// TestTenantA is the primary test tenant.
	TestTenantA = "t_aabbccdd"
	// TestTenantB is the secondary test tenant for isolation tests.
	TestTenantB = "t_11223344"
)

func newRng(seed int64) *rand.Rand {
	//nolint:gosec
	return rand.New(rand.NewSource(seed))
}

func uuid(rng *rand.Rand) string {
	var b [16]byte
	rng.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%12x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// ─────────────────────────────────────────────────────────────────────────────
// SLAPolicy factories
// ─────────────────────────────────────────────────────────────────────────────

// PolicyOption is a functional option for SLAPolicy factory.
type PolicyOption func(*domain.SLAPolicy)

// WithTenantID overrides the tenant ID.
func WithTenantID(id string) PolicyOption {
	return func(p *domain.SLAPolicy) { p.TenantID = id }
}

// WithID overrides the policy ID.
func WithID(id string) PolicyOption {
	return func(p *domain.SLAPolicy) { p.ID = id }
}

// WithName overrides the policy name.
func WithName(name string) PolicyOption {
	return func(p *domain.SLAPolicy) { p.Name = name }
}

// WithSchedule overrides the schedule type and optional business hours ID.
func WithSchedule(scheduleType, businessHoursID string) PolicyOption {
	return func(p *domain.SLAPolicy) {
		p.ScheduleType = scheduleType
		p.BusinessHoursID = businessHoursID
	}
}

// WithDefault marks the policy as the default policy.
func WithDefault(v bool) PolicyOption {
	return func(p *domain.SLAPolicy) { p.IsDefault = v }
}

// NewSLAPolicy builds a valid SLAPolicy with sensible defaults.
func NewSLAPolicy(opts ...PolicyOption) *domain.SLAPolicy {
	rng := newRng(60)
	now := time.Now().UTC()
	p := &domain.SLAPolicy{
		ID:           uuid(rng),
		TenantID:     TestTenantA,
		Name:         "Standard SLA",
		Description:  "Default test SLA policy",
		ScheduleType: domain.ScheduleType24x7,
		IsDefault:    true,
		IsActive:     true,
		Version:      1,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	for _, o := range opts {
		o(p)
	}
	return p
}

// ─────────────────────────────────────────────────────────────────────────────
// SLATarget factories
// ─────────────────────────────────────────────────────────────────────────────

// TargetOption is a functional option for SLATarget factory.
type TargetOption func(*domain.SLATarget)

// WithTargetTenantID overrides the tenant ID.
func WithTargetTenantID(id string) TargetOption {
	return func(t *domain.SLATarget) { t.TenantID = id }
}

// WithTargetPriority overrides the priority.
func WithTargetPriority(priority string) TargetOption {
	return func(t *domain.SLATarget) { t.Priority = priority }
}

// WithTargetTimes overrides response and resolution times.
func WithTargetTimes(responseMins, resolutionMins int) TargetOption {
	return func(t *domain.SLATarget) {
		t.ResponseTimeMinutes = responseMins
		t.ResolutionTimeMinutes = resolutionMins
	}
}

// NewSLATarget builds a valid SLATarget that passes domain.Validate().
// responseMins must be < resolutionMins; both must be > 0.
func NewSLATarget(policyID string, opts ...TargetOption) *domain.SLATarget {
	rng := newRng(61)
	t := &domain.SLATarget{
		ID:                    uuid(rng),
		TenantID:              TestTenantA,
		PolicyID:              policyID,
		Priority:              "P2",
		ResponseTimeMinutes:   60,
		ResolutionTimeMinutes: 480,
		WarningThresholdPct:   domain.DefaultWarningPct,
		CriticalThresholdPct:  domain.DefaultCriticalPct,
		Version:               1,
	}
	for _, o := range opts {
		o(t)
	}
	return t
}

// ─────────────────────────────────────────────────────────────────────────────
// BusinessHoursSchedule factories
// ─────────────────────────────────────────────────────────────────────────────

// BHSOption is a functional option for BusinessHoursSchedule factory.
type BHSOption func(*domain.BusinessHoursSchedule)

// WithBHSTenantID overrides the tenant ID.
func WithBHSTenantID(id string) BHSOption {
	return func(b *domain.BusinessHoursSchedule) { b.TenantID = id }
}

// WithBHSTimezone overrides the timezone.
func WithBHSTimezone(tz string) BHSOption {
	return func(b *domain.BusinessHoursSchedule) { b.Timezone = tz }
}

// WithBHS247 sets the schedule to 24/7 by adding all 7 days with 00:00-23:59.
func WithBHS247() BHSOption {
	return func(b *domain.BusinessHoursSchedule) {
		b.WorkingDays = []domain.WorkingDay{
			{Day: 0, Start: "00:00", End: "23:59"},
			{Day: 1, Start: "00:00", End: "23:59"},
			{Day: 2, Start: "00:00", End: "23:59"},
			{Day: 3, Start: "00:00", End: "23:59"},
			{Day: 4, Start: "00:00", End: "23:59"},
			{Day: 5, Start: "00:00", End: "23:59"},
			{Day: 6, Start: "00:00", End: "23:59"},
		}
	}
}

// NewBusinessHours builds a valid BusinessHoursSchedule (Mon-Fri 09:00-17:00 UTC).
func NewBusinessHours(opts ...BHSOption) *domain.BusinessHoursSchedule {
	rng := newRng(62)
	now := time.Now().UTC()
	b := &domain.BusinessHoursSchedule{
		ID:       uuid(rng),
		TenantID: TestTenantA,
		Name:     "Standard Business Hours",
		Timezone: "UTC",
		WorkingDays: []domain.WorkingDay{
			{Day: 1, Start: "09:00", End: "17:00"},
			{Day: 2, Start: "09:00", End: "17:00"},
			{Day: 3, Start: "09:00", End: "17:00"},
			{Day: 4, Start: "09:00", End: "17:00"},
			{Day: 5, Start: "09:00", End: "17:00"},
		},
		IsDefault: true,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
	for _, o := range opts {
		o(b)
	}
	return b
}

// ─────────────────────────────────────────────────────────────────────────────
// Holiday factory
// ─────────────────────────────────────────────────────────────────────────────

// NewHoliday builds a valid Holiday for the given business hours schedule.
func NewHoliday(tenantID, businessHoursID string) *domain.Holiday {
	rng := newRng(63)
	return &domain.Holiday{
		ID:              uuid(rng),
		TenantID:        tenantID,
		BusinessHoursID: businessHoursID,
		Name:            "Test Holiday",
		Date:            "2026-12-25",
		Version:         1,
		CreatedAt:       time.Now().UTC(),
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// EscalationRule factory
// ─────────────────────────────────────────────────────────────────────────────

// NewEscalationRule builds a valid EscalationRule with one notify level at 80%.
// The rule passes domain.Validate() — it includes at least one EscalationLevel.
func NewEscalationRule(tenantID, policyID string) *domain.EscalationRule {
	rng := newRng(64)
	now := time.Now().UTC()
	ruleID := uuid(rng)
	return &domain.EscalationRule{
		ID:       ruleID,
		TenantID: tenantID,
		PolicyID: policyID,
		Priority: "P1",
		Name:     "P1 Escalation",
		Levels: []domain.EscalationLevel{
			{
				ID:            uuid(rng),
				RuleID:        ruleID,
				LevelOrder:    1,
				ThresholdType: domain.ThresholdTypePercentage,
				ThresholdPct:  80,
				ActionType:    domain.ActionTypeNotify,
				ActionTarget:  "assignee",
			},
		},
		IsActive:  true,
		SortOrder: 1,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
