package session

// EventType says what happened.
type EventType int

const (
	// EventSessionStarted opens the session.
	EventSessionStarted EventType = iota
	// EventPhaseStarted announces a new phase; its kind and round are in State.
	EventPhaseStarted
	// EventCueFired announces a cue; see Event.Cue.
	EventCueFired
	// EventPaused announces the timer was frozen.
	EventPaused
	// EventResumed announces the timer is running again.
	EventResumed
	// EventSkipped announces the current phase was cut short.
	EventSkipped
	// EventSessionEnded closes the session; see Event.Summary.
	EventSessionEnded
)

var eventNames = [...]string{
	"session-started", "phase-started", "cue-fired", "paused", "resumed", "skipped", "session-ended",
}

// String returns the kebab-case name of the type.
func (t EventType) String() string {
	if t < 0 || int(t) >= len(eventNames) {
		return "unknown"
	}
	return eventNames[t]
}

// Event is an immutable fact the runner announces. There is no phase-ended
// event: the next PhaseStarted or SessionEnded implies it.
type Event struct {
	Type  EventType
	State State
	// Cue is set for EventCueFired.
	Cue CueKind
	// Summary is set for EventSessionEnded.
	Summary Summary
}

// Listener receives events inline on the runner goroutine and must not block.
type Listener interface {
	OnEvent(Event)
}

// ListenerFunc adapts a function to Listener.
type ListenerFunc func(Event)

// OnEvent calls f.
func (f ListenerFunc) OnEvent(e Event) { f(e) }
