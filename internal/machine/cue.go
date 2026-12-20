package machine

import (
	"sort"
	"time"
)

// countdownLead is how long before a phase ends the countdown cue fires.
const countdownLead = 4 * time.Second

// tickInterval is the spacing between paw ticks.
const tickInterval = time.Second

// Cue is a sound or signal scheduled at an offset into a phase.
type Cue struct {
	Kind   CueKind
	Offset time.Duration
}

// rank orders cues that share an offset: start, tick, warn, countdown, end.
func (k CueKind) rank() int {
	switch k {
	case CueStart:
		return 0
	case CueTick:
		return 1
	case CueWarn:
		return 2
	case CueCountdown:
		return 3
	default:
		return 4
	}
}

// cuesFor returns the cues for a phase sorted by offset, ties ordered start,
// tick, warn, countdown, end. Cues with negative offsets are omitted.
func cuesFor(p Phase, s Settings) []Cue {
	var cues []Cue
	add := func(k CueKind, off time.Duration) {
		if off >= 0 {
			cues = append(cues, Cue{Kind: k, Offset: off})
		}
	}
	if p.Kind == PhaseFocus {
		add(CueStart, 0)
		for off := time.Duration(0); off < s.Ticks; off += tickInterval {
			add(CueTick, off)
		}
	}
	if s.Warn > 0 {
		add(CueWarn, p.Length-s.Warn)
	}
	add(CueCountdown, p.Length-countdownLead)
	add(CueEnd, p.Length)

	sort.SliceStable(cues, func(i, j int) bool {
		if cues[i].Offset != cues[j].Offset {
			return cues[i].Offset < cues[j].Offset
		}
		return cues[i].Kind.rank() < cues[j].Kind.rank()
	})
	return cues
}
