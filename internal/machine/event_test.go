package machine_test

import (
	"testing"

	"github.com/sboy99/pomi/internal/machine"
)

func TestEventKindIsValid(t *testing.T) {
	kinds := []machine.EventKind{
		machine.EventPhaseStarted, machine.EventCueFired, machine.EventPaused, machine.EventResumed,
		machine.EventSkipped, machine.EventSecondPassed, machine.EventSessionEnded,
	}
	for _, k := range kinds {
		if !k.IsValid() {
			t.Errorf("event %q reported invalid", k)
		}
	}
	if machine.EventKind("x").IsValid() {
		t.Error("unknown event kind reported valid")
	}
}

func TestEventKindValuesAreSpelledAsSpecified(t *testing.T) {
	got := []machine.EventKind{
		machine.EventPhaseStarted, machine.EventCueFired, machine.EventPaused, machine.EventResumed,
		machine.EventSkipped, machine.EventSecondPassed, machine.EventSessionEnded,
	}
	want := []string{"phase_started", "cue_fired", "paused", "resumed", "skipped", "second_passed", "session_ended"}
	for i := range want {
		if string(got[i]) != want[i] {
			t.Errorf("value %d = %q, want %q", i, got[i], want[i])
		}
	}
}
