package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
	"github.com/sboy99/pomi/internal/view"
)

const (
	pollInterval  = time.Second
	msgDaemonGone = "Pomi went home unexpectedly"
	errDaemonGone = "daemon went away"
)

// liveConfig is the terminal side of the attached view.
type liveConfig struct {
	term  terminal
	in    io.Reader
	style view.Style
	// ticks starts a poll clock and returns its channel and a stop function.
	ticks func() (<-chan time.Time, func())
}

// WithTerminal makes the attached view read keys from in, draw to out's
// style, and use in's terminal for raw mode. It returns a for chaining.
func (a *Attached) WithTerminal(in *os.File, out *os.File) *Attached {
	a.live = liveConfig{term: fileTerminal(in), in: in, style: view.DetectStyle(out)}
	return a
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

func (c liveConfig) input() io.Reader {
	if c.in == nil {
		return strings.NewReader("")
	}
	return c.in
}

// detachController drives the daemon from the keys, but treats stop as a
// detach: the session keeps running on the daemon.
type detachController struct{ *ipc.Client }

func (d detachController) Stop() (machine.State, error) { return d.State() }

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
			_ = view.NewKeys(detachController{a.client}, a.live.input()).Listen(ctx)
		}()
		err := a.poll(ctx, v, viewOut, first, detached)
		cancel()
		return err
	})
}

// poll draws first, then redraws from client.State on every tick.
func (a *Attached) poll(
	ctx context.Context, v *view.View, out io.Writer, first machine.State, detached <-chan struct{},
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
		if errors.Is(err, ipc.ErrDaemonNotRunning) {
			_, _ = fmt.Fprintln(out, msgDaemonGone)
			return fmt.Errorf("%s: %w", errDaemonGone, err)
		}
		if err != nil {
			return fmt.Errorf("poll state: %w", err)
		}
		state = next
	}
}
