// Package wording holds Pomi's session phrasing shared by the command line
// and the attached view, so one state is worded the same way everywhere.
package wording

import (
	"fmt"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

const (
	// minuteRoundingOffset rounds a duration to the nearest whole minute.
	minuteRoundingOffset = 30 * time.Second

	msgStatusFocus     = "Pomi is hunting. %s left, pomo %d of %d.\n"
	msgStatusFocusOpen = "Pomi is hunting. %s left, pomo %d.\n"
	msgStatusBreak     = "Pomi is napping. %s left, doro after pomo %d.\n"
	msgStatusPaused    = "Pomi is loafing. %s left.\n"
	msgStatusIdle      = "Pomi is napping. Nothing is running. Start with pomi purr.\n"
)

// StatusLine words the state of a session as one line ending in a newline.
func StatusLine(s machine.State) string {
	switch {
	case s.Status == machine.StatusPaused:
		return fmt.Sprintf(msgStatusPaused, FormatRemaining(s.Remaining))
	case s.Status != machine.StatusRunning:
		return msgStatusIdle
	case s.Phase.Kind == machine.PhaseBreak:
		return fmt.Sprintf(msgStatusBreak, FormatRemaining(s.Remaining), s.Life)
	case OpenEnded(s.Lives):
		return fmt.Sprintf(msgStatusFocusOpen, FormatRemaining(s.Remaining), s.Life)
	}
	return fmt.Sprintf(msgStatusFocus, FormatRemaining(s.Remaining), s.Life, s.Lives)
}

// FormatRemaining renders d as "40 seconds", "1 minute" or "12 minutes".
func FormatRemaining(d time.Duration) string {
	if d < time.Minute {
		return Plural(int(d/time.Second), "second")
	}
	return Plural(int((d+minuteRoundingOffset)/time.Minute), "minute")
}

// Plural renders n with unit, adding an "s" unless n is 1.
func Plural(n int, unit string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", unit)
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

// OpenEnded reports whether a session with this many lives runs until stopped.
func OpenEnded(lives int) bool { return lives == 0 }
