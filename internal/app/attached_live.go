package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
	"github.com/sboy99/pomi/internal/view"
)

const (
	pollInterval  = time.Second
	msgDaemonGone = "Pomi went home unexpectedly"
)

// daemonGoneError is the attached view's loss of its daemon. Its text is a
// complete message for the user, so the command line prints it once as is.
type daemonGoneError struct{ cause error }

func (e *daemonGoneError) Error() string { return msgDaemonGone }
func (e *daemonGoneError) Unwrap() error { return e.cause }

// UserFacing marks the error text as ready to show without a prefix.
func (e *daemonGoneError) UserFacing() {}

// isDaemonLoss reports whether err means the daemon is gone or dropped the
// connection, as opposed to answering with an error.
func isDaemonLoss(err error) bool {
	return errors.Is(err, ipc.ErrDaemonNotRunning) ||
		errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.EPIPE) ||
		errors.Is(err, syscall.ENOTCONN) ||
		errors.Is(err, os.ErrNotExist)
}

// liveConfig is the terminal side of the attached view.
type liveConfig struct {
	term  terminal
	in    io.Reader
	style view.Style
	// ticks starts a poll clock and returns its channel and a stop function.
	ticks func() (<-chan time.Time, func())
}

// WithTerminal returns a copy of a whose attached view reads keys from in,
// draws in out's style, and uses in's terminal for raw mode.
func (a *Attached) WithTerminal(in *os.File, out *os.File) *Attached {
	c := *a
	c.live = liveConfig{term: fileTerminal(in), in: in, style: view.DetectStyle(out)}
	return &c
}

func (c liveConfig) startTicks() (<-chan time.Time, func()) {
	if c.ticks != nil {
		return c.ticks()
	}
	t := time.NewTicker(pollInterval)
	return t.C, t.Stop
}

func (c liveConfig) terminalOrPlain() terminal {
	if c.term.isTerminal == nil || c.term.makeRaw == nil {
		return terminal{isTerminal: func() bool { return false }}
	}
	return c.term
}

func (c liveConfig) inputOrEmpty() io.Reader {
	if c.in == nil {
		return strings.NewReader("")
	}
	return c.in
}

// detachOnStop drives the daemon from the keys, but treats stop as a
// detach: the session keeps running on the daemon.
type detachOnStop struct{ *ipc.Client }

func (d detachOnStop) Stop() (machine.State, error) { return d.State() }

// attach renders the daemon session from polled state until it is done, q
// detaches, ctx is cancelled or the daemon goes away. Detaching and
// cancelling return nil; the terminal is restored on every path.
func (a *Attached) attach(ctx context.Context, settings machine.Settings, first machine.State) error {
	t := a.live.terminalOrPlain()
	viewOut := a.out
	if t.isTerminal() {
		viewOut = crlfWriter{w: a.out}
	}
	v := view.NewView(viewOut, a.live.style, view.Config{Mood: settings.Preset.Name, Warn: settings.Warn}, time.Now)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	return withRaw(t, func() error {
		detached := make(chan struct{})
		go func() {
			defer close(detached)
			_ = view.NewKeys(detachOnStop{a.client}, a.live.inputOrEmpty()).Listen(ctx)
		}()
		err := a.poll(ctx, v, first, detached)
		cancel()
		return err
	})
}

// poll draws first, then redraws from client.State on every tick.
func (a *Attached) poll(
	ctx context.Context, v *view.View, first machine.State, detached <-chan struct{},
) error {
	ticks, stop := a.live.startTicks()
	defer stop()
	state := first
	for {
		if state.Status == machine.StatusDone {
			v.OnEvent(machine.Event{Kind: machine.EventSessionEnded, State: state})
			return nil
		}
		v.Render(state)
		select {
		case <-ctx.Done():
			return nil
		case <-detached:
			return nil
		case <-ticks:
		}
		next, err := a.client.State()
		if isDaemonLoss(err) {
			return &daemonGoneError{cause: err}
		}
		if err != nil {
			return fmt.Errorf("poll state: %w", err)
		}
		state = next
	}
}
