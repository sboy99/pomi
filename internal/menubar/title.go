package menubar

import (
	"fmt"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

const (
	bellPrefix   = "🔔 "
	pausedSuffix = " ⏸"
	doneTitle    = "Done"
)

// titleFor returns the menu bar title for state. In the last warn of a
// running phase it is prefixed with a bell. A zero warn never shows the bell.
func titleFor(state machine.State, warn time.Duration) string {
	switch state.Status {
	case machine.StatusRunning:
		clock := formatRemaining(state.Remaining)
		if warn > 0 && wholeSeconds(state.Remaining) <= wholeSeconds(warn) {
			return bellPrefix + clock
		}
		return clock
	case machine.StatusPaused:
		return formatRemaining(state.Remaining) + pausedSuffix
	case machine.StatusDone:
		return doneTitle
	}
	return ""
}

// wholeSeconds rounds d up to whole seconds, as a countdown shows it.
func wholeSeconds(d time.Duration) int {
	if d <= 0 {
		return 0
	}
	return int((d + time.Second - 1) / time.Second)
}

// formatRemaining renders d as m:ss with no leading zero on minutes.
func formatRemaining(d time.Duration) string {
	secs := wholeSeconds(d)
	return fmt.Sprintf("%d:%02d", secs/60, secs%60)
}
