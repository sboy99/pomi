package clock

import "time"

// Clock provides the current time and a channel that fires after a duration.
type Clock interface {
	// Now returns the current time.
	Now() time.Time
	// After returns a size-1 buffered channel that receives the time once d has passed.
	After(d time.Duration) <-chan time.Time
}

var (
	_ Clock = Real{}
	_ Clock = (*Fake)(nil)
)
