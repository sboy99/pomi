package machine_test

import (
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

func TestPlanKittenFourLivesYieldsEightPhases(t *testing.T) {
	plan := machine.NewPlan(machine.DefaultSettings())

	var got []machine.Phase
	for i := 0; ; i++ {
		phase, ok := plan.Next(i)
		if !ok {
			break
		}
		got = append(got, phase)
	}

	want := []machine.Phase{
		{Kind: machine.PhaseFocus, Length: 25 * time.Minute, Life: 1},
		{Kind: machine.PhaseBreak, Length: 5 * time.Minute, Life: 1},
		{Kind: machine.PhaseFocus, Length: 25 * time.Minute, Life: 2},
		{Kind: machine.PhaseBreak, Length: 5 * time.Minute, Life: 2},
		{Kind: machine.PhaseFocus, Length: 25 * time.Minute, Life: 3},
		{Kind: machine.PhaseBreak, Length: 5 * time.Minute, Life: 3},
		{Kind: machine.PhaseFocus, Length: 25 * time.Minute, Life: 4},
		{Kind: machine.PhaseBreak, Length: 5 * time.Minute, Life: 4},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d phases, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("phase %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestPlanZeroLivesNeverEnds(t *testing.T) {
	s := machine.DefaultSettings()
	s.Lives = 0
	plan := machine.NewPlan(s)

	phase, ok := plan.Next(1000)

	if !ok {
		t.Fatal("Next(1000) ok = false, want true for unlimited lives")
	}
	if phase.Kind != machine.PhaseFocus || phase.Life != 501 {
		t.Errorf("phase = %+v, want focus life 501", phase)
	}
	if plan.Lives() != 0 {
		t.Errorf("Lives = %d, want 0", plan.Lives())
	}
}

func TestPlanRespectsCustomLengths(t *testing.T) {
	s := machine.DefaultSettings()
	s.Preset = machine.Preset{Name: "custom", Focus: 40 * time.Minute, Break: 7 * time.Minute}
	s.Lives = 2
	plan := machine.NewPlan(s)

	focus, _ := plan.Next(0)
	rest, _ := plan.Next(1)

	if focus.Length != 40*time.Minute || rest.Length != 7*time.Minute {
		t.Errorf("lengths = %v, %v", focus.Length, rest.Length)
	}
	if plan.Lives() != 2 {
		t.Errorf("Lives = %d, want 2", plan.Lives())
	}
}

func TestPlanNextRejectsNegativeIndex(t *testing.T) {
	plan := machine.NewPlan(machine.DefaultSettings())

	if _, ok := plan.Next(-1); ok {
		t.Error("Next(-1) ok = true, want false")
	}
}
