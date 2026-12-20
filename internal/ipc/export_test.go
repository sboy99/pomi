package ipc

import "time"

// SetConnDeadline shortens the per-connection deadline for tests and returns
// a function restoring the previous value.
func SetConnDeadline(d time.Duration) (restore func()) {
	prev := connDeadline
	connDeadline = d
	return func() { connDeadline = prev }
}

// SetAfterBind installs a hook run between bind and chmod in Listen and
// returns a function restoring the previous hook.
func SetAfterBind(f func(path string)) (restore func()) {
	prev := afterBind
	afterBind = f
	return func() { afterBind = prev }
}
