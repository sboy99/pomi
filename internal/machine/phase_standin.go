package machine

import "time"

// Phase is a temporary stand-in for the type issue #28 defines. Delete this
// file when that lands.
type Phase struct {
	Kind   PhaseKind
	Length time.Duration
	Life   int
}
