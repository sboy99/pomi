package app

import (
	"context"
	"errors"
	"io"
	"os"
	"time"

	"github.com/sboy99/pomi/internal/bus"
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
	"github.com/sboy99/pomi/internal/view"
)

// Foreground runs a session in the current terminal. It implements cli.Starter.
type Foreground struct {
	In  *os.File
	Out *os.File
}

// sessionBuilder builds a session with the given extra listeners subscribed.
type sessionBuilder func(extra ...bus.Listener[machine.Event]) (*Session, error)

// Start runs one session with a live view and key handling until it ends.
func (f Foreground) Start(ctx context.Context, settings machine.Settings, opts config.Options) error {
	build := func(extra ...bus.Listener[machine.Event]) (*Session, error) {
		return NewSession(settings, opts, extra...)
	}
	style := view.DetectStyle(f.Out)
	return runForeground(ctx, fileTerminal(f.In), f.In, f.Out, style, settings, build)
}

// runForeground draws the session to out and feeds key presses from in to it.
// A cancelled ctx ends the session cleanly. Raw mode turns off the terminal's
// newline translation, so output is converted to CRLF while it is on.
func runForeground(
	ctx context.Context,
	t terminal,
	in io.Reader,
	out io.Writer,
	style view.Style,
	settings machine.Settings,
	build sessionBuilder,
) error {
	viewOut := out
	if t.isTerminal() {
		viewOut = crlfWriter{w: out}
	}
	v := view.NewView(viewOut, style, view.Config{Mood: settings.Preset.Name, Warn: settings.Warn}, time.Now)
	session, err := build(v)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	return withRaw(t, func() error {
		keysDone := make(chan error, 1)
		go func() { keysDone <- view.NewKeys(session.Machine, in).Listen(ctx) }()
		runErr := session.Run(ctx)
		cancel()
		// Listen returns promptly once ctx is cancelled; only its blocked
		// stdin read lingers, and that is not waited on.
		keysErr := <-keysDone
		if errors.Is(keysErr, context.Canceled) {
			keysErr = nil
		}
		return errors.Join(runErr, keysErr)
	})
}

// crlfWriter turns every "\n" into "\r\n" for terminals in raw mode.
type crlfWriter struct{ w io.Writer }

func (c crlfWriter) Write(p []byte) (int, error) {
	converted := make([]byte, 0, len(p)+8)
	for _, b := range p {
		if b == '\n' {
			converted = append(converted, '\r')
		}
		converted = append(converted, b)
	}
	if _, err := c.w.Write(converted); err != nil {
		return 0, err
	}
	return len(p), nil
}
