package cli

import (
	"errors"
	"fmt"
	"time"

	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
	"github.com/spf13/cobra"
)

// Remote controls a running session; the ipc client satisfies it.
type Remote interface {
	Pause() error
	Resume() error
	Skip() error
	Stop() (machine.State, error)
	State() (machine.State, error)
	Shutdown() error
}

// controlSpec describes one control command: how to act and how to word the result.
type controlSpec struct {
	use     string
	aliases []string
	short   string
	act     func(Remote) error
	success func(machine.State) string
}

var controlSpecs = []controlSpec{
	{"pause", []string{"loaf", "hold"}, msgPauseShort, Remote.Pause, pausedLine},
	{"resume", []string{"wake", "continue", "unpause"}, msgResumeShort, Remote.Resume, resumedLine},
	{"skip", []string{"hop", "next"}, msgSkipShort, Remote.Skip, skippedLine},
}

func newControlCmds(remote Remote) []*cobra.Command {
	cmds := make([]*cobra.Command, 0, len(controlSpecs))
	for _, spec := range controlSpecs {
		cmds = append(cmds, newControlCmd(remote, spec))
	}
	return cmds
}

func newControlCmd(remote Remote, spec controlSpec) *cobra.Command {
	return &cobra.Command{
		Use:     spec.use,
		Aliases: spec.aliases,
		Short:   spec.short,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := spec.act(remote); err != nil {
				return friendlyError(err)
			}
			state, err := remote.State()
			if err != nil {
				return friendlyError(err)
			}
			_, err = fmt.Fprint(cmd.OutOrStdout(), spec.success(state))
			return err
		},
	}
}

// userError is a complete, user-facing message printed as is (no "Pomi: " prefix).
type userError struct{ message string }

func (e *userError) Error() string { return e.message }

// friendlyError maps machine and ipc errors to Pomi's wording; anything
// else passes through and is printed as "Pomi: <error>".
func friendlyError(err error) error {
	switch {
	case errors.Is(err, machine.ErrNotRunning), errors.Is(err, ipc.ErrDaemonNotRunning):
		return &userError{msgNotRunning}
	case errors.Is(err, machine.ErrAlreadyPaused):
		return &userError{msgAlreadyLoafing}
	case errors.Is(err, machine.ErrNotPaused):
		return &userError{msgNotLoafing}
	}
	return err
}

func pausedLine(s machine.State) string {
	return fmt.Sprintf(msgPaused, formatRemaining(s.Remaining))
}

func resumedLine(s machine.State) string {
	if s.Phase.Kind == machine.PhaseBreak {
		return fmt.Sprintf(msgResumedBreak, formatRemaining(s.Remaining))
	}
	return fmt.Sprintf(msgResumedFocus, formatRemaining(s.Remaining))
}

func skippedLine(s machine.State) string {
	switch {
	case s.Status == machine.StatusDone:
		return msgSkippedEnd
	case s.Phase.Kind == machine.PhaseBreak:
		return fmt.Sprintf(msgSkippedBreak, formatRemaining(s.Phase.Length))
	case s.Lives == 0:
		return fmt.Sprintf(msgSkippedFocusOpen, s.Life, formatRemaining(s.Phase.Length))
	}
	return fmt.Sprintf(msgSkippedFocus, s.Life, s.Lives, formatRemaining(s.Phase.Length))
}

// formatRemaining renders d as "40 seconds", "1 minute" or "12 minutes".
func formatRemaining(d time.Duration) string {
	if d < time.Minute {
		return plural(int(d/time.Second), "second")
	}
	return plural(int((d+30*time.Second)/time.Minute), "minute")
}

func plural(n int, unit string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", unit)
	}
	return fmt.Sprintf("%d %ss", n, unit)
}
