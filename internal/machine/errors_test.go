package machine_test

import (
	"testing"

	"github.com/sboy99/pomi/internal/machine"
)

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
