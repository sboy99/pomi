package config

import "sync/atomic"

// Switch says whether a feature is on. Sound and notifications read one
// before each use, so a menu click takes effect at once.
type Switch interface {
	// On reports whether the feature is enabled.
	On() bool
}

// AtomicSwitch is a Switch that can be flipped from any goroutine.
type AtomicSwitch struct{ on atomic.Bool }

// NewSwitch returns an AtomicSwitch that starts as on.
func NewSwitch(on bool) *AtomicSwitch {
	s := &AtomicSwitch{}
	s.on.Store(on)
	return s
}

// On reports whether the switch is on.
func (s *AtomicSwitch) On() bool { return s.on.Load() }

// Set turns the switch on or off.
func (s *AtomicSwitch) Set(on bool) { s.on.Store(on) }

// IsOn reports whether sw is on. A nil Switch counts as on, so callers that
// never wire one keep their old behaviour.
func IsOn(sw Switch) bool { return sw == nil || sw.On() }
