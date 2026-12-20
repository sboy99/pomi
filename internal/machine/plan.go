package machine

import "time"

// Phase is one focus or break stretch of a session.
type Phase struct {
	// Kind says whether this is focus or break.
	Kind PhaseKind
	// Length is how long the phase lasts.
	Length time.Duration
	// Life is the 1-based life this phase belongs to.
	Life int
}

// Plan is the immutable sequence of phases for a session. Life n is focus n
// followed by break n.
type Plan struct {
	focus, rest time.Duration
	lives       int
}

// NewPlan builds the plan for s. It does not validate s.
func NewPlan(s Settings) Plan {
	return Plan{focus: s.Preset.Focus, rest: s.Preset.Break, lives: s.Lives}
}

// Lives returns the number of lives; 0 means until stopped.
func (p Plan) Lives() int { return p.lives }

// Next returns the phase at zero-based position index. It reports false once
// all lives are done, and never when Lives is 0.
func (p Plan) Next(index int) (Phase, bool) {
	if index < 0 {
		return Phase{}, false
	}
	life := index/2 + 1
	if p.lives > 0 && life > p.lives {
		return Phase{}, false
	}
	if index%2 == 0 {
		return Phase{Kind: PhaseFocus, Length: p.focus, Life: life}, true
	}
	return Phase{Kind: PhaseBreak, Length: p.rest, Life: life}, true
}
