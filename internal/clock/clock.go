// Package clock lets all timing be injected so it can be tested without
// real waiting. It depends on nothing else in the project.
package clock

import "time"

// Clock is the source of time for a session.
type Clock interface {
	Now() time.Time
	NewTimer(d time.Duration) Timer
}

// Timer fires once on C after its duration, unless stopped first.
type Timer interface {
	C() <-chan time.Time
	Stop() bool
}
