package daemon

import (
	"context"

	"github.com/sboy99/pomi/internal/app"
	"github.com/sboy99/pomi/internal/bus"
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
)

// Session is the part of a running Pomodoro session the daemon drives.
type Session interface {
	// Run blocks until the session ends or ctx is cancelled.
	Run(ctx context.Context) error
	Pause() error
	Resume() error
	Skip() error
	// Stop ends the session and returns its final state.
	Stop() (machine.State, error)
	// State returns the current state, or machine.ErrNotRunning when no run is active.
	State() (machine.State, error)
}

// SessionFactory builds a session; extra listeners subscribe to its events.
type SessionFactory func(settings machine.Settings, options config.Options, extra ...bus.Listener[machine.Event]) (Session, error)

// EventLogger is the destination for diagnostic lines.
type EventLogger interface {
	Logf(format string, args ...any)
}

// appSession adapts *app.Session to Session.
type appSession struct{ s *app.Session }

func (a appSession) Run(ctx context.Context) error { return a.s.Run(ctx) }
func (a appSession) Pause() error                  { return a.s.Machine.Pause() }
func (a appSession) Resume() error                 { return a.s.Machine.Resume() }
func (a appSession) Skip() error                   { return a.s.Machine.Skip() }
func (a appSession) Stop() (machine.State, error)  { return a.s.Machine.Stop() }
func (a appSession) State() (machine.State, error) { return a.s.Machine.State() }

// NewAppSession is the production SessionFactory, backed by app.NewSession.
func NewAppSession(settings machine.Settings, options config.Options, extra ...bus.Listener[machine.Event]) (Session, error) {
	s, err := app.NewSession(settings, options, extra...)
	if err != nil {
		return nil, err
	}
	return appSession{s: s}, nil
}

// NewAppFactory returns the production SessionFactory: app.NewSession with the
// request's hush and no-notify options.
func NewAppFactory() SessionFactory { return NewAppSession }
