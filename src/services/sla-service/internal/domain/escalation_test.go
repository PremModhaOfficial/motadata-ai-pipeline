// Package domain tests for escalation rule domain types.
// [traces-to: US-INC-05.3.01/TS-01, US-INC-05.3.02/TS-01, US-INC-05.3.03/TS-01]
// [traces-to: US-INC-05.3.04/TS-01, US-INC-05.3.05/TS-01, US-INC-05.3.06/TS-01]
package domain

import (
	"testing"
)

func TestEscalationLevel_Validate(t *testing.T) {
	// [traces-to: US-INC-05.3.02/TS-01]
	tests := []struct {
		name    string
		level   EscalationLevel
		wantErr bool
	}{
		{
			"valid percentage",
			EscalationLevel{LevelOrder: 1, ThresholdType: ThresholdTypePercentage, ThresholdPct: 75, ActionType: ActionTypeNotify},
			false,
		},
		{
			"valid on_breach",
			EscalationLevel{LevelOrder: 2, ThresholdType: ThresholdTypeOnBreach, ActionType: ActionTypeReassign},
			false,
		},
		{
			"valid post_breach",
			EscalationLevel{LevelOrder: 3, ThresholdType: ThresholdTypePostBreach, ActionType: ActionTypeNotifyManager},
			false,
		},
		{
			"level_order 0",
			EscalationLevel{LevelOrder: 0, ThresholdType: ThresholdTypePercentage, ThresholdPct: 50, ActionType: ActionTypeNotify},
			true,
		},
		{
			"level_order 11",
			EscalationLevel{LevelOrder: 11, ThresholdType: ThresholdTypePercentage, ThresholdPct: 50, ActionType: ActionTypeNotify},
			true,
		},
		{
			"empty threshold_type",
			EscalationLevel{LevelOrder: 1, ActionType: ActionTypeNotify},
			true,
		},
		{
			"invalid action_type",
			EscalationLevel{LevelOrder: 1, ThresholdType: ThresholdTypePercentage, ThresholdPct: 50, ActionType: "invalid"},
			true,
		},
		{
			"percentage out of range",
			EscalationLevel{LevelOrder: 1, ThresholdType: ThresholdTypePercentage, ThresholdPct: 0, ActionType: ActionTypeNotify},
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.level.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestEscalationRule_Validate(t *testing.T) {
	// [traces-to: US-INC-05.3.01/TS-01, US-INC-05.3.06/TS-01]
	validLevel := EscalationLevel{
		LevelOrder:    1,
		ThresholdType: ThresholdTypePercentage,
		ThresholdPct:  75,
		ActionType:    ActionTypeNotify,
	}

	tests := []struct {
		name    string
		rule    EscalationRule
		wantErr bool
	}{
		{
			"valid rule",
			EscalationRule{
				Name:     "P1 Escalation",
				PolicyID: "pol-1",
				Priority: "P1",
				Levels:   []EscalationLevel{validLevel},
			},
			false,
		},
		{
			"empty name",
			EscalationRule{PolicyID: "pol-1", Priority: "P1", Levels: []EscalationLevel{validLevel}},
			true,
		},
		{
			"empty policy",
			EscalationRule{Name: "Test", Priority: "P1", Levels: []EscalationLevel{validLevel}},
			true,
		},
		{
			"invalid priority",
			EscalationRule{Name: "Test", PolicyID: "pol-1", Priority: "P5", Levels: []EscalationLevel{validLevel}},
			true,
		},
		{
			"no levels",
			EscalationRule{Name: "Test", PolicyID: "pol-1", Priority: "P1"},
			true,
		},
		{
			"non-increasing levels",
			EscalationRule{
				Name: "Test", PolicyID: "pol-1", Priority: "P1",
				Levels: []EscalationLevel{
					{LevelOrder: 2, ThresholdType: ThresholdTypePercentage, ThresholdPct: 75, ActionType: ActionTypeNotify},
					{LevelOrder: 1, ThresholdType: ThresholdTypeOnBreach, ActionType: ActionTypeReassign},
				},
			},
			true,
		},
		{
			"multiple valid levels",
			EscalationRule{
				Name: "Multi", PolicyID: "pol-1", Priority: "P2",
				Levels: []EscalationLevel{
					{LevelOrder: 1, ThresholdType: ThresholdTypePercentage, ThresholdPct: 50, ActionType: ActionTypeNotify},
					{LevelOrder: 2, ThresholdType: ThresholdTypePercentage, ThresholdPct: 75, ActionType: ActionTypeReassign},
					{LevelOrder: 3, ThresholdType: ThresholdTypeOnBreach, ActionType: ActionTypeNotifyManager},
				},
			},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.rule.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestIsValidActionType(t *testing.T) {
	// [traces-to: US-INC-05.3.03/TS-01, US-INC-05.3.04/TS-01, US-INC-05.3.05/TS-01]
	for _, at := range ValidActionTypes {
		if !IsValidActionType(at) {
			t.Errorf("IsValidActionType(%q) = false, want true", at)
		}
	}
	if IsValidActionType("invalid") {
		t.Error("IsValidActionType(\"invalid\") = true, want false")
	}
}
