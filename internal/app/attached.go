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
	"github.com/sboy99/pomi/internal/view"
	"github.com/sboy99/pomi/internal/wording"
)

const (
	msgAlreadyPurring = "Pomi is already purring on a session."
	msgBackground     = "Pomi is purring in the background (%s, %s, ends %s). Check on her with pomi peek, or bring her back with pomi watch."
	msgBackgroundOpen = "Pomi is purring in the background (%s, until stopped). Check on her with pomi peek, or bring her back with pomi watch."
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
	live    liveConfig
}

// NewAttached returns an Attached starter that spawns the daemon through
// spawner, talks to it through client and prints to out.
func NewAttached(spawner Ensurer, client *ipc.Client, out io.Writer) *Attached {
	return &Attached{spawner: spawner, client: client, out: out}
}

// Start ensures the daemon runs and asks it to begin a session. When a session
// is already running it reports that along with its status line. With
// opts.Quiet it prints the background line and returns.
func (a *Attached) Start(ctx context.Context, settings machine.Settings, opts config.Options) error {
	if err := a.spawner.EnsureRunning(); err != nil {
		return fmt.Errorf("start daemon: %w", err)
	}
	started, err := a.client.Start(settings, opts.Hush, opts.NoNotify)
	if errors.Is(err, machine.ErrAlreadyRunning) {
		return a.reportAlreadyRunning()
	}
	if err != nil {
		return fmt.Errorf("start session: %w", err)
	}
	if opts.Quiet {
		_, err = fmt.Fprintln(a.out, backgroundLine(settings, started))
		return err
	}
	return a.attach(ctx, view.Config{Mood: settings.Preset.Name, Warn: settings.Warn}, started)
}

func (a *Attached) reportAlreadyRunning() error {
	if _, err := fmt.Fprintln(a.out, msgAlreadyPurring); err != nil {
		return err
	}
	state, err := a.client.Status()
	if err != nil {
		return fmt.Errorf("read status: %w", err)
	}
	_, err = fmt.Fprint(a.out, wording.StatusLine(state))
	return err
}

// backgroundLine words the quiet start: mood, lives and when the session ends.
func backgroundLine(settings machine.Settings, started machine.State) string {
	mood := config.DisplayName(settings.Preset)
	if wording.OpenEnded(settings.Lives) {
		return fmt.Sprintf(msgBackgroundOpen, mood)
	}
	end := sessionEnd(settings, started).Format("15:04")
	return fmt.Sprintf(msgBackground, mood, livesLabel(settings.Lives), end)
}

func livesLabel(n int) string {
	if n == 1 {
		return "1 life"
	}
	return fmt.Sprintf("%d lives", n)
}

// sessionEnd is when the last phase ends: the current phase's end plus every
// phase still to come, for a session of settings.Lives lives.
func sessionEnd(settings machine.Settings, started machine.State) time.Time {
	round := settings.Preset.Focus + settings.Preset.Break
	rest := time.Duration(max(settings.Lives-started.Life, 0)) * round
	if started.Phase.Kind == machine.PhaseFocus {
		rest += settings.Preset.Break
	}
	return started.EndsAt.Add(rest)
}
