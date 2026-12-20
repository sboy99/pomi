package session

import "time"

// EndReason says how a session ended.
type EndReason int

const (
	// ReasonCompleted means the last break finished or was skipped.
	ReasonCompleted EndReason = iota
	// ReasonStopped means the session ended early.
	ReasonStopped
)

// String returns the lowercase name of the reason.
func (r EndReason) String() string {
	switch r {
	case ReasonCompleted:
		return "completed"
	case ReasonStopped:
		return "stopped"
	}
	return "unknown"
}

// Summary is the end-of-session report. Focus and Break are actual elapsed
// time, excluding paused time. A round counts only when its focus phase ran
// to its natural end.
type Summary struct {
	Rounds int
	Focus  time.Duration
	Break  time.Duration
	Reason EndReason
}

// withPhase returns a copy that includes a phase that ran for active time.
func (s Summary) withPhase(kind PhaseKind, active time.Duration, ranToCompletion bool) Summary {
	if kind == PhaseBreak {
		s.Break += active
		return s
	}
	s.Focus += active
	if ranToCompletion {
		s.Rounds++
	}
	return s
}

// withReason returns a copy carrying the end reason.
func (s Summary) withReason(r EndReason) Summary {
	s.Reason = r
	return s
}
