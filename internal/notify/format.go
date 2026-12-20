package notify

import (
	"fmt"
	"time"
)

// clockLayout formats a wall-clock time like "3:04 PM".
const clockLayout = "3:04 PM"

// minuteRoundingOffset is added before dividing so remaining time rounds to the nearest minute.
const minuteRoundingOffset = 30 * time.Second

// formatLength renders a phase length as "45 sec", "25 min" or "1 h 30 min".
func formatLength(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%d sec", int(d/time.Second))
	}
	hours, mins := int(d/time.Hour), int(d%time.Hour/time.Minute)
	switch {
	case hours == 0:
		return fmt.Sprintf("%d min", mins)
	case mins == 0:
		return fmt.Sprintf("%d h", hours)
	}
	return fmt.Sprintf("%d h %d min", hours, mins)
}

// formatClock renders t in local time like "3:04 PM".
func formatClock(t time.Time) string {
	return t.Local().Format(clockLayout)
}

// formatRemaining renders time left as "30 seconds", "1 minute" or "2 minutes".
func formatRemaining(d time.Duration) string {
	if d < time.Minute {
		return plural(int(d/time.Second), "second")
	}
	return plural(int((d+minuteRoundingOffset)/time.Minute), "minute")
}

// plural renders n of unit, adding "s" unless n is 1.
func plural(n int, unit string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", unit)
	}
	return fmt.Sprintf("%d %ss", n, unit)
}
