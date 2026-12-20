package notify

import (
	"fmt"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

// warnMessage words the notification for the warn cue.
func warnMessage(s machine.State) Notification {
	body := "Pomi’s whiskers are twitching. Break soon."
	if s.Phase.Kind == machine.PhaseBreak {
		body = "Pomi is stretching. Focus soon."
	}
	return Notification{Title: formatRemaining(s.Remaining) + " left", Body: body}
}

// formatRemaining renders time left as "30 seconds", "1 minute" or "2 minutes".
func formatRemaining(d time.Duration) string {
	if d < time.Minute {
		return plural(int(d/time.Second), "second")
	}
	return plural(int((d+30*time.Second)/time.Minute), "minute")
}

// plural renders n of unit, adding "s" unless n is 1.
func plural(n int, unit string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", unit)
	}
	return fmt.Sprintf("%d %ss", n, unit)
}
