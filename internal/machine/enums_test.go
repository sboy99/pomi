package machine_test

import (
	"testing"

	"github.com/sboy99/pomi/internal/machine"
)

func TestEnumIsValid(t *testing.T) {
	valid := map[string]bool{}
	for _, k := range []machine.PhaseKind{machine.PhaseFocus, machine.PhaseBreak} {
		valid["phase "+string(k)] = k.IsValid()
	}
	for _, k := range []machine.CueKind{machine.CueStart, machine.CueTick, machine.CueWarn, machine.CueCountdown, machine.CueEnd} {
		valid["cue "+string(k)] = k.IsValid()
	}
	for _, k := range []machine.Status{machine.StatusIdle, machine.StatusRunning, machine.StatusPaused, machine.StatusDone} {
		valid["status "+string(k)] = k.IsValid()
	}
	for _, k := range []machine.EventKind{
		machine.EventPhaseStarted, machine.EventCueFired, machine.EventPaused, machine.EventResumed,
		machine.EventSkipped, machine.EventSecondPassed, machine.EventSessionEnded,
	} {
		valid["event "+string(k)] = k.IsValid()
	}
	for name, ok := range valid {
		if !ok {
			t.Errorf("%s reported invalid", name)
		}
	}
	if len(valid) != 18 {
		t.Errorf("checked %d values, want 18", len(valid))
	}
}

func TestEnumValuesAreSpelledAsSpecified(t *testing.T) {
	got := []string{
		string(machine.PhaseFocus), string(machine.PhaseBreak),
		string(machine.CueStart), string(machine.CueTick), string(machine.CueWarn), string(machine.CueCountdown), string(machine.CueEnd),
		string(machine.StatusIdle), string(machine.StatusRunning), string(machine.StatusPaused), string(machine.StatusDone),
		string(machine.EventPhaseStarted), string(machine.EventCueFired), string(machine.EventPaused), string(machine.EventResumed),
		string(machine.EventSkipped), string(machine.EventSecondPassed), string(machine.EventSessionEnded),
	}
	want := []string{
		"focus", "break", "start", "tick", "warn", "countdown", "end",
		"idle", "running", "paused", "done",
		"phase_started", "cue_fired", "paused", "resumed", "skipped", "second_passed", "session_ended",
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("value %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestEnumIsValidRejectsUnknown(t *testing.T) {
	if machine.PhaseKind("nap").IsValid() || machine.CueKind("").IsValid() ||
		machine.Status("bogus").IsValid() || machine.EventKind("x").IsValid() {
		t.Fatal("unknown value reported valid")
	}
}

func TestSentinelErrorsAreDistinct(t *testing.T) {
	errs := []error{machine.ErrInvalidSettings, machine.ErrNotRunning, machine.ErrAlreadyPaused, machine.ErrNotPaused, machine.ErrAlreadyRunning}
	for i, a := range errs {
		if a == nil || a.Error() == "" {
			t.Fatalf("sentinel %d empty", i)
		}
		for j, b := range errs {
			if i != j && a == b {
				t.Fatalf("sentinels %d and %d identical", i, j)
			}
		}
	}
}
