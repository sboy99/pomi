package sound

import (
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
)

// BellOptions configures a Bell.
type BellOptions struct {
	// Hush silences the Bell entirely.
	Hush bool
	// Switch, if set, is checked before each sound; off silences the Bell
	// until it is turned on again. Nil means always on.
	Switch config.Switch
	// OnError, if set, receives playback errors. They are never fatal.
	OnError func(error)
}

// Bell is a bus listener that plays sounds for machine events.
type Bell struct {
	player Player
	opts   BellOptions
}

// NewBell returns a Bell that plays through player.
func NewBell(player Player, opts BellOptions) *Bell {
	return &Bell{player: player, opts: opts}
}

// OnEvent plays the sound mapped to e, if any, unless the Bell is hushed or its
// switch is off.
func (b *Bell) OnEvent(e machine.Event) {
	if b.opts.Hush || !config.IsOn(b.opts.Switch) {
		return
	}
	s, ok := soundFor(e)
	if !ok {
		return
	}
	if err := b.player.Play(s); err != nil && b.opts.OnError != nil {
		b.opts.OnError(err)
	}
}

// soundFor is the single event-to-sound mapping.
func soundFor(e machine.Event) (Sound, bool) {
	switch e.Kind {
	case machine.EventCueFired:
		return soundForCue(e.Cue)
	case machine.EventPhaseStarted:
		if e.State.Phase.Kind == machine.PhaseBreak {
			return Ping, true
		}
	case machine.EventSessionEnded:
		return Ping, true
	}
	return "", false
}

func soundForCue(k machine.CueKind) (Sound, bool) {
	switch k {
	case machine.CueStart:
		return Chime, true
	case machine.CueWarn:
		return Ping, true
	case machine.CueCountdown:
		return Countdown, true
	}
	return "", false
}
