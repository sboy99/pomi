package machine_test

import (
	"testing"

	"github.com/sboy99/pomi/internal/machine"
)

func TestPhaseKindIsValid(t *testing.T) {
	for _, k := range []machine.PhaseKind{machine.PhaseFocus, machine.PhaseBreak} {
		if !k.IsValid() {
			t.Errorf("phase %q reported invalid", k)
		}
	}
	if machine.PhaseKind("nap").IsValid() {
		t.Error("unknown phase kind reported valid")
	}
}

func TestPhaseKindValuesAreSpelledAsSpecified(t *testing.T) {
	if machine.PhaseFocus != "focus" || machine.PhaseBreak != "break" {
		t.Errorf("got %q, %q", machine.PhaseFocus, machine.PhaseBreak)
	}
}
