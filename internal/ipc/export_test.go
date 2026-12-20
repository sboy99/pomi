package ipc

import "time"

// SetConnDeadline shortens the per-connection deadline for tests and returns
// a function restoring the previous value.
func SetConnDeadline(d time.Duration) (restore func()) {
	prev := connDeadline
	connDeadline = d
	return func() { connDeadline = prev }
}
