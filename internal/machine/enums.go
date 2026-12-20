package machine

// PhaseKind says whether a phase is focus time or a break.
type PhaseKind string

// Phase kinds.
const (
	PhaseFocus PhaseKind = "focus"
	PhaseBreak PhaseKind = "break"
)

// IsValid reports whether k is a known phase kind.
func (k PhaseKind) IsValid() bool { return k == PhaseFocus || k == PhaseBreak }

// CueKind names a cue fired during a phase.
type CueKind string

// Cue kinds.
const (
	CueStart     CueKind = "start"
	CueTick      CueKind = "tick"
	CueWarn      CueKind = "warn"
	CueCountdown CueKind = "countdown"
	CueEnd       CueKind = "end"
)

// IsValid reports whether k is a known cue kind.
func (k CueKind) IsValid() bool {
	switch k {
	case CueStart, CueTick, CueWarn, CueCountdown, CueEnd:
		return true
	}
	return false
}

// Status is the lifecycle status of a session.
type Status string

// Statuses.
const (
	StatusIdle    Status = "idle"
	StatusRunning Status = "running"
	StatusPaused  Status = "paused"
	StatusDone    Status = "done"
)

// IsValid reports whether s is a known status.
func (s Status) IsValid() bool {
	switch s {
	case StatusIdle, StatusRunning, StatusPaused, StatusDone:
		return true
	}
	return false
}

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
