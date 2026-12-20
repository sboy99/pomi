package session

import "time"

const phasesPerRound = 2

// Plan is the lazy sequence of phases for a session: focus then break per
// round. Phases are computed from their index, so an unbounded plan costs
// nothing.
type Plan struct {
	focus, rest time.Duration
	rounds      int
}

// NewPlan builds a plan from plain values. rounds = 0 means unbounded.
func NewPlan(focus, rest time.Duration, rounds int) Plan {
	return Plan{focus: focus, rest: rest, rounds: rounds}
}

// Rounds returns the round count; 0 means unbounded.
func (p Plan) Rounds() int { return p.rounds }

// HasPhase reports whether phase n (0-based) exists.
func (p Plan) HasPhase(n int) bool {
	if n < 0 {
		return false
	}
	return p.rounds == 0 || n < p.rounds*phasesPerRound
}

// Phase returns phase n (0-based), or false when the plan has no such phase.
func (p Plan) Phase(n int) (Phase, bool) {
	if !p.HasPhase(n) {
		return Phase{}, false
	}
	round := n/phasesPerRound + 1
	if n%phasesPerRound == 0 {
		return Phase{Kind: PhaseFocus, Length: p.focus, Round: round}, true
	}
	return Phase{Kind: PhaseBreak, Length: p.rest, Round: round}, true
}
