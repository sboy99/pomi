package app

import (
	"context"
	"fmt"

	"github.com/sboy99/pomi/internal/machine"
	"github.com/sboy99/pomi/internal/view"
	"github.com/sboy99/pomi/internal/wording"
)

// Watch brings the live view of the running session back to this terminal.
// It never starts a daemon or a session: with nothing running it returns
// machine.ErrNotRunning (or ipc.ErrDaemonNotRunning when no daemon answers).
// Without a terminal it prints the one-line status instead.
func (a *Attached) Watch(ctx context.Context) error {
	state, err := a.client.State()
	if err != nil {
		return err
	}
	if state.Status == machine.StatusIdle {
		return machine.ErrNotRunning
	}
	if !a.live.terminalOrPlain().isTerminal() {
		_, err = fmt.Fprint(a.out, wording.StatusLine(state))
		return err
	}
	return a.attach(ctx, view.Config{Warn: state.Warn}, state)
}
