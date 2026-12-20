package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/sboy99/pomi/internal/bus"
	"github.com/sboy99/pomi/internal/clock"
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
	"github.com/sboy99/pomi/internal/notify"
	"github.com/sboy99/pomi/internal/sound"
)

// Session is one wired-up Pomodoro session: a machine publishing to a bus.
type Session struct {
	Machine *machine.Machine
	Bus     *bus.Bus[machine.Event]
}

// NewSession builds a session on the real clock with the default sound
// library and desktop notifier. The Bell always listens; the Messenger
// listens unless options.NoNotify is set. Extra listeners subscribe last.
func NewSession(settings machine.Settings, options config.Options, extra ...bus.Listener[machine.Event]) (*Session, error) {
	lib, err := sound.DefaultLibrary()
	if err != nil {
		return nil, fmt.Errorf("open sound library: %w", err)
	}
	return newSession(settings, options, clock.NewReal(), sound.NewPlayer(lib), notify.NewNotifier(), extra...)
}

// newSession is NewSession with the clock, player and notifier injected.
func newSession(
	settings machine.Settings,
	options config.Options,
	clk clock.Clock,
	player sound.Player,
	notifier notify.Notifier,
	extra ...bus.Listener[machine.Event],
) (*Session, error) {
	b := bus.New(bus.Options[machine.Event]{Droppable: machine.Droppable})
	m, err := machine.New(settings, clk, b)
	if err != nil {
		return nil, err
	}
	b.Subscribe(sound.NewBell(player, sound.BellOptions{Hush: options.Hush, Switch: options.Sound}))
	if !options.NoNotify {
		b.Subscribe(notify.NewMessenger(notifier, notify.MessengerOptions{Switch: options.Notifications}))
	}
	for _, l := range extra {
		b.Subscribe(l)
	}
	return &Session{Machine: m, Bus: b}, nil
}

// Run runs the machine until it ends, then closes the bus so listeners drain.
// Cancelling ctx is how a caller stops the session (for example on SIGINT):
// the machine still publishes its end event, and Run reports success.
func (s *Session) Run(ctx context.Context) error {
	defer s.Bus.Close()
	err := s.Machine.Run(ctx)
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}
