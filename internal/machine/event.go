package machine

import "time"

// EventKind names a transition published by the machine.
type EventKind string

// Event kinds.
const (
	EventPhaseStarted EventKind = "phase_started"
	EventCueFired     EventKind = "cue_fired"
	EventPaused       EventKind = "paused"
	EventResumed      EventKind = "resumed"
	EventSkipped      EventKind = "skipped"
	EventSecondPassed EventKind = "second_passed"
	EventSessionEnded EventKind = "session_ended"
)

// IsValid reports whether k is a known event kind.
func (k EventKind) IsValid() bool {
	switch k {
	case EventPhaseStarted, EventCueFired, EventPaused, EventResumed,
		EventSkipped, EventSecondPassed, EventSessionEnded:
		return true
	}
	return false
}

// Event is a transition published by the machine.
type Event struct {
	// Kind says which transition happened.
	Kind EventKind
	// Cue is the cue that fired; set only for EventCueFired.
	Cue CueKind
	// Stopped is set on EventSessionEnded when the session was stopped or
	// cancelled rather than finishing its plan.
	Stopped bool
	// State is a copy of the machine state at publish time.
	State State
	// At is the clock's Now() when the event was published.
	At time.Time
}

// Droppable reports whether e may be shed by an overloaded subscriber. Only
// the per-second event is droppable. It is meant for the bus's droppable option.
func Droppable(e Event) bool { return e.Kind == EventSecondPassed }

// publish stamps e with a copy of the state and the clock's time, and sends it.
func (m *Machine) publish(e Event) {
	e.State = m.state
	e.At = m.clock.Now()
	m.bus.Publish(e)
}
