package menubar

import (
	"fmt"
	"strings"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

// DefaultMinWidth is the default minimum title width in characters. The
// item looks exactly like the system timer; set a width such as 5 to keep the
// item from growing when 9:59 becomes 10:00.
const DefaultMinWidth = 0

// padChar pads the title on the left. AppKit trims trailing regular spaces
// from a status item title, which would let the item change width as the
// digits change; a leading non-breaking space survives.
const padChar = "\u00a0"

// Options shapes the menu bar title. The zero value is not useful; start
// from DefaultOptions.
type Options struct {
	// MinWidth pads the time on the left up to this many characters. A longer
	// time is never cut.
	MinWidth int
	// ShowTime shows the countdown next to the timer icon; false shows the
	// icon only.
	ShowTime bool
}

// DefaultOptions returns the options a fresh install uses.
func DefaultOptions() Options {
	return Options{MinWidth: DefaultMinWidth, ShowTime: true}
}

// titleFor returns the text next to the timer icon: the time as m:ss or mm:ss
// padded on the left to MinWidth, or "" when there is no countdown to show.
// All title building lives here; the darwin code only draws the string.
func titleFor(state machine.State, opts Options) string {
	if !opts.ShowTime || !hasTime(state) {
		return ""
	}
	title := formatRemaining(state.Remaining)
	if n := opts.MinWidth - len(title); n > 0 {
		title = strings.Repeat(padChar, n) + title
	}
	return title
}

// hasTime reports whether state has a countdown worth showing.
func hasTime(state machine.State) bool {
	return state.Status == machine.StatusRunning || state.Status == machine.StatusPaused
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
