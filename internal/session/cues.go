package session

import (
	"sort"
	"time"
)

// CueKind names a moment inside a phase that listeners may react to.
type CueKind int

const (
	// CueStart is the chime that opens a focus phase.
	CueStart CueKind = iota
	// CuePawTick is one of the per-second ticks after a focus phase starts.
	CuePawTick
	// CueWarning announces the phase is about to end.
	CueWarning
	// CueCountdown is the final countdown before the phase ends.
	CueCountdown
)

const (
	pawTickCount      = 10
	pawTickInterval   = time.Second
	countdownLead     = 4 * time.Second
	minCountdownPhase = countdownLead + time.Nanosecond
)

// String returns the lowercase name of the kind.
func (k CueKind) String() string {
	switch k {
	case CueStart:
		return "start"
	case CuePawTick:
		return "paw-tick"
	case CueWarning:
		return "warning"
	case CueCountdown:
		return "countdown"
	}
	return "unknown"
}

// Cue is a kind plus its offset from the phase start.
type Cue struct {
	Kind   CueKind
	Offset time.Duration
}

// Schedule returns the cues of a phase ordered by offset. For equal offsets
// the order is start, paw tick, warning, countdown. A cue is kept only when
// 0 <= offset < phase length. It ignores hush, no-paws and no-notify;
// listeners filter.
func Schedule(p Phase, warnLead time.Duration) []Cue {
	var cues []Cue
	if p.Kind == PhaseFocus {
		cues = append(cues, Cue{CueStart, 0})
		for i := 1; i <= pawTickCount; i++ {
			cues = append(cues, Cue{CuePawTick, time.Duration(i) * pawTickInterval})
		}
	}
	if warnLead > 0 && warnLead < p.Length {
		cues = append(cues, Cue{CueWarning, p.Length - warnLead})
	}
	if p.Length >= minCountdownPhase {
		cues = append(cues, Cue{CueCountdown, p.Length - countdownLead})
	}

	kept := make([]Cue, 0, len(cues))
	for _, c := range cues {
		if c.Offset >= 0 && c.Offset < p.Length {
			kept = append(kept, c)
		}
	}
	if len(kept) == 0 {
		return nil
	}
	sort.SliceStable(kept, func(i, j int) bool { return kept[i].Offset < kept[j].Offset })
	return kept
}
