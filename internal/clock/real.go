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

// After delegates to time.After; a non-positive d fires at once.
func (Real) After(d time.Duration) <-chan time.Time {
	return time.After(d)
}
