package view

import "github.com/sboy99/pomi/internal/machine"

// Controller is the session control surface the keys drive. It is satisfied
// by *machine.Machine.
type Controller interface {
	// Pause freezes the running phase.
	Pause() error
	// Resume continues a paused phase.
	Resume() error
	// Skip ends the current phase early.
	Skip() error
	// Stop ends the session and returns its final state.
	Stop() (machine.State, error)
	// State returns a snapshot of the session.
	State() (machine.State, error)
}

var _ Controller = (*machine.Machine)(nil)
