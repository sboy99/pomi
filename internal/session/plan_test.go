package session

import (
	"testing"
	"time"
)

func TestPlanPhases(t *testing.T) {
	const m = time.Minute
	tests := []struct {
		name        string
		focus, rest time.Duration
		rounds      int
		want        []Phase
	}{
		{"kitten", 25 * m, 5 * m, 4, []Phase{
			{PhaseFocus, 25 * m, 1}, {PhaseBreak, 5 * m, 1},
			{PhaseFocus, 25 * m, 2}, {PhaseBreak, 5 * m, 2},
			{PhaseFocus, 25 * m, 3}, {PhaseBreak, 5 * m, 3},
			{PhaseFocus, 25 * m, 4}, {PhaseBreak, 5 * m, 4},
		}},
		{"tiger", 50 * m, 10 * m, 4, []Phase{
			{PhaseFocus, 50 * m, 1}, {PhaseBreak, 10 * m, 1},
			{PhaseFocus, 50 * m, 2}, {PhaseBreak, 10 * m, 2},
			{PhaseFocus, 50 * m, 3}, {PhaseBreak, 10 * m, 3},
			{PhaseFocus, 50 * m, 4}, {PhaseBreak, 10 * m, 4},
		}},
		{"custom", 7 * m, 2 * m, 2, []Phase{
			{PhaseFocus, 7 * m, 1}, {PhaseBreak, 2 * m, 1},
			{PhaseFocus, 7 * m, 2}, {PhaseBreak, 2 * m, 2},
		}},
		{"single round", 20 * time.Second, 5 * time.Second, 1, []Phase{
			{PhaseFocus, 20 * time.Second, 1}, {PhaseBreak, 5 * time.Second, 1},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := NewPlan(tt.focus, tt.rest, tt.rounds)

			for n, want := range tt.want {
				got, ok := plan.Phase(n)
				if !ok || got != want {
					t.Errorf("Phase(%d) = %+v, %v; want %+v, true", n, got, ok, want)
				}
				if !plan.HasPhase(n) {
					t.Errorf("HasPhase(%d) = false, want true", n)
				}
			}
			end := len(tt.want)
			if got, ok := plan.Phase(end); ok {
				t.Errorf("Phase(%d) = %+v, true; want no phase after last break", end, got)
			}
			if plan.HasPhase(end) {
				t.Errorf("HasPhase(%d) = true, want false", end)
			}
		})
	}
}

func TestPlanUnbounded(t *testing.T) {
	plan := NewPlan(25*time.Minute, 5*time.Minute, 0)

	tests := []struct {
		n    int
		want Phase
	}{
		{0, Phase{PhaseFocus, 25 * time.Minute, 1}},
		{7, Phase{PhaseBreak, 5 * time.Minute, 4}},
		{8, Phase{PhaseFocus, 25 * time.Minute, 5}},
		{1_000_000, Phase{PhaseFocus, 25 * time.Minute, 500_001}},
	}
	for _, tt := range tests {
		got, ok := plan.Phase(tt.n)
		if !ok || got != tt.want {
			t.Errorf("Phase(%d) = %+v, %v; want %+v, true", tt.n, got, ok, tt.want)
		}
		if !plan.HasPhase(tt.n) {
			t.Errorf("HasPhase(%d) = false, want true for unbounded plan", tt.n)
		}
	}
}

func TestPlanRejectsNegativeIndex(t *testing.T) {
	plan := NewPlan(time.Minute, time.Minute, 0)

	if got, ok := plan.Phase(-1); ok {
		t.Errorf("Phase(-1) = %+v, true; want false", got)
	}
	if plan.HasPhase(-1) {
		t.Error("HasPhase(-1) = true, want false")
	}
}

func TestPlanRounds(t *testing.T) {
	if got := NewPlan(time.Minute, time.Minute, 3).Rounds(); got != 3 {
		t.Errorf("Rounds() = %d, want 3", got)
	}
	if got := NewPlan(time.Minute, time.Minute, 0).Rounds(); got != 0 {
		t.Errorf("Rounds() = %d, want 0", got)
	}
}

func TestPhaseKindString(t *testing.T) {
	tests := []struct {
		kind PhaseKind
		want string
	}{{PhaseFocus, "focus"}, {PhaseBreak, "break"}}
	for _, tt := range tests {
		if got := tt.kind.String(); got != tt.want {
			t.Errorf("%d.String() = %q, want %q", tt.kind, got, tt.want)
		}
	}
}
