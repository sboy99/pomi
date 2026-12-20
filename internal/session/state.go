package session

import "time"

// State is an immutable snapshot of a session at one instant.
type State struct {
	Phase  PhaseKind
	Round  int
	Rounds int // 0 means unbounded
	Paused bool
	// Remaining is the time left in the phase when the snapshot was taken.
	Remaining    time.Duration
	SessionStart time.Time
	// PhaseEnd is when the phase will end; zero while paused.
	PhaseEnd time.Time
}
