package notify

import (
	"errors"
	"fmt"

	"github.com/sboy99/pomi/internal/machine"
)

// errUnknownPhase is wrapped by errors for a phase kind the wording does not cover.
var errUnknownPhase = errors.New("notify: unknown phase kind")

// unknownPhase returns an error naming the phase kind that has no wording.
func unknownPhase(kind machine.PhaseKind) error {
	return fmt.Errorf("%w: %q", errUnknownPhase, kind)
}
