package menubar

import (
	"fmt"
	"strings"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

// DefaultMinWidth is the default minimum title width in characters. The
// longest title, "-_- 99:59", is 9, so the item does not jump as digits change.
const DefaultMinWidth = 10

// Options shapes the menu bar title. The zero value is not useful; start
// from DefaultOptions.
type Options struct {
	// MinWidth pads the title on the right with spaces up to this many
	// characters. A longer title is never cut.
	MinWidth int
	// ShowTime shows the countdown next to the face; false shows the face only.
	ShowTime bool
	// WarnFace swaps in the warning face during the last Warn of a running phase.
	WarnFace bool
}

// DefaultOptions returns the options a fresh install uses.
func DefaultOptions() Options {
	return Options{MinWidth: DefaultMinWidth, ShowTime: true, WarnFace: true}
}

// titleFor returns the menu bar title for state: the face, a space, then the
// time. Padding is plain ASCII spaces; if macOS trims them in the title, pad
// on the left with a non-breaking space instead.
func titleFor(state machine.State, opts Options) string {
	face := faceFor(state)
	if opts.WarnFace && inWarnWindow(state) {
		face = FaceWarn
	}
	if !opts.ShowTime {
		return face.String()
	}
	title := face.String()
	if hasTime(state) {
		title += " " + formatRemaining(state.Remaining)
	}
	if n := opts.MinWidth - len(title); n > 0 {
		title += strings.Repeat(" ", n)
	}
	return title
}

// hasTime reports whether state has a countdown worth showing.
func hasTime(state machine.State) bool {
	return state.Status == machine.StatusRunning || state.Status == machine.StatusPaused
}

// inWarnWindow reports whether a running phase is in its last Warn. A paused
// phase never is, and a zero Warn turns the window off.
func inWarnWindow(state machine.State) bool {
	return state.Status == machine.StatusRunning && state.Warn > 0 &&
		wholeSeconds(state.Remaining) <= wholeSeconds(state.Warn)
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
