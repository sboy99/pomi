package machine

import "time"

// Event is a transition published by the machine.
type Event struct {
	// Kind says which transition happened.
	Kind EventKind
	// Cue is the cue that fired; set only for EventCueFired.
	Cue CueKind
	// State is a copy of the machine state at publish time.
	State State
	// At is the clock's Now() when the event was published.
	At time.Time
}

// Droppable reports whether e may be shed by an overloaded subscriber. Only
// the per-second event is droppable. It is meant for the bus's droppable option.
func Droppable(e Event) bool { return e.Kind == EventSecondPassed }
