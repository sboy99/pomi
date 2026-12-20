package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
)

const (
	msgAlreadyPurring = "Pomi is already purring on a session."
	msgBackground     = "Pomi is purring in the background. Check on her with pomi status."
	msgPausedStatus   = "%s paused with %s left (life %s)"
	msgRunningStatus  = "%s, %s left (life %s)"
)

// Ensurer makes sure a daemon is answering. daemon.Spawner satisfies it; app
// declares its own interface so it never imports daemon.
type Ensurer interface {
	EnsureRunning() error
}

// Attached starts a session on the daemon from the current terminal. It
// implements cli.Starter.
type Attached struct {
	spawner Ensurer
	client  *ipc.Client
	out     io.Writer
}

// NewAttached returns an Attached starter that spawns the daemon through
// spawner, talks to it through client and prints to out.
func NewAttached(spawner Ensurer, client *ipc.Client, out io.Writer) *Attached {
	return &Attached{spawner: spawner, client: client, out: out}
}

// Start ensures the daemon runs and asks it to begin a session. When a session
// is already running it reports that along with its status line. With
// opts.Quiet it prints the background line and returns.
func (a *Attached) Start(_ context.Context, settings machine.Settings, opts config.Options) error {
	if err := a.spawner.EnsureRunning(); err != nil {
		return fmt.Errorf("start daemon: %w", err)
	}
	_, err := a.client.Start(settings, opts.Hush, opts.NoNotify)
	if errors.Is(err, machine.ErrAlreadyRunning) {
		return a.reportAlreadyRunning()
	}
	if err != nil {
		return fmt.Errorf("start session: %w", err)
	}
	if opts.Quiet {
		_, err = fmt.Fprintln(a.out, msgBackground)
		return err
	}
	// TODO(#87): run the live view attached to the daemon session.
	return nil
}

func (a *Attached) reportAlreadyRunning() error {
	if _, err := fmt.Fprintln(a.out, msgAlreadyPurring); err != nil {
		return err
	}
	state, err := a.client.Status()
	if err != nil {
		return fmt.Errorf("read status: %w", err)
	}
	_, err = fmt.Fprintln(a.out, statusLine(state))
	return err
}

// statusLine summarises state on one line, e.g. "focus, 12:34 left (life 2/4)".
func statusLine(s machine.State) string {
	life := fmt.Sprint(s.Life)
	if s.Lives > 0 {
		life = fmt.Sprintf("%d/%d", s.Life, s.Lives)
	}
	left := formatLeft(s.Remaining)
	if s.Status == machine.StatusPaused {
		return fmt.Sprintf(msgPausedStatus, s.Phase.Kind, left, life)
	}
	return fmt.Sprintf(msgRunningStatus, s.Phase.Kind, left, life)
}

func formatLeft(d time.Duration) string {
	secs := int(d.Round(time.Second) / time.Second)
	return fmt.Sprintf("%02d:%02d", secs/60, secs%60)
}
