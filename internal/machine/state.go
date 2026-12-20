package machine

import "time"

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

// State is a snapshot of the session. It is a plain value: the machine's
// goroutine is its only writer and every published copy is independent.
//
// Elapsed + Remaining always equals Phase.Length.
type State struct {
	// Status is the session lifecycle status.
	Status Status
	// Phase is the current phase.
	Phase Phase
	// Elapsed is run time in the current phase, excluding paused time.
	Elapsed time.Duration
	// Remaining is the time left in the current phase.
	Remaining time.Duration
	// Life is the 1-based life of the current phase.
	Life int
	// Lives is the configured number of lives; 0 means until stopped.
	Lives int
	// EndsAt is when the phase ends; zero while paused, idle or done.
	EndsAt time.Time
	// Warn is the configured length of the warning window at the end of a phase.
	Warn time.Duration
	// PausedAt is when the session was paused; zero unless paused.
	PausedAt time.Time

	// runningSince is when the current running stretch began.
	runningSince time.Time
}

// begin returns the state at the start of phase, running from now.
func (s State) begin(phase Phase, lives int, now time.Time) State {
	return State{
		Status:       StatusRunning,
		Phase:        phase,
		Remaining:    phase.Length,
		Life:         phase.Life,
		Lives:        lives,
		Warn:         s.Warn,
		EndsAt:       now.Add(phase.Length),
		runningSince: now,
	}
}

// advance returns the state with Elapsed and Remaining derived from now.
// It changes nothing unless the session is running.
func (s State) advance(now time.Time) State {
	if s.Status != StatusRunning {
		return s
	}
	elapsed := s.Elapsed + now.Sub(s.runningSince)
	elapsed = min(max(elapsed, 0), s.Phase.Length)
	s.Elapsed = elapsed
	s.Remaining = s.Phase.Length - elapsed
	s.runningSince = now
	return s
}

// pause returns the state frozen at now.
func (s State) pause(now time.Time) State {
	s = s.advance(now)
	s.Status = StatusPaused
	s.PausedAt = now
	s.EndsAt = time.Time{}
	return s
}

// resume returns the running state again from now.
func (s State) resume(now time.Time) State {
	s.Status = StatusRunning
	s.PausedAt = time.Time{}
	s.EndsAt = now.Add(s.Remaining)
	s.runningSince = now
	return s
}

// finish returns the state of a completed session.
func (s State) finish() State {
	s.Status = StatusDone
	s.EndsAt = time.Time{}
	s.PausedAt = time.Time{}
	return s
}
