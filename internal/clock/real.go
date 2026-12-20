package clock

import "time"

// Real is a Clock backed by the system clock.
type Real struct{}

// NewReal returns a Clock backed by the system clock.
func NewReal() Real {
	return Real{}
}

// Now returns the system time.
func (Real) Now() time.Time {
	return time.Now()
}

// After delegates to time.After. A non-positive d fires promptly, but the send
// still happens asynchronously on the runtime timer, not before After returns.
func (Real) After(d time.Duration) <-chan time.Time {
	return time.After(d)
}
