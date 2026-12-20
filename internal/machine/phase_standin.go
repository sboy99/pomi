package machine

import "time"

// Phase is a minimal stand-in for the type issue #28 defines in plan.go.
// Delete this file when #28 merges.
type Phase struct {
	Kind   PhaseKind
	Length time.Duration
	Life   int
}
