// Package session models a pomodoro session: its phases and plan.
package session

import "time"

// PhaseKind says whether a phase is for working or resting.
type PhaseKind int

const (
	// PhaseFocus is the working phase of a round.
	PhaseFocus PhaseKind = iota
	// PhaseBreak is the resting phase of a round.
	PhaseBreak
)

// String returns the lowercase name of the kind.
func (k PhaseKind) String() string {
	if k == PhaseBreak {
		return "break"
	}
	return "focus"
}

// Phase is a single timed stretch of a session.
type Phase struct {
	Kind   PhaseKind
	Length time.Duration
	// Round is the 1-based round the phase belongs to.
	Round int
}
