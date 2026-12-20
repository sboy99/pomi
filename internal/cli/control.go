package cli

import (
	"errors"
	"fmt"

	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
	"github.com/sboy99/pomi/internal/wording"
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
	return newLineCmd(spec.use, spec.aliases, spec.short, func() (string, error) {
		if err := spec.act(remote); err != nil {
			return "", err
		}
		state, err := remote.State()
		if err != nil {
			return "", err
		}
		return spec.success(state), nil
	})
}

// newLineCmd builds a no-argument command that prints the line produced by
// run, mapping its errors to Pomi's wording.
func newLineCmd(use string, aliases []string, short string, run func() (string, error)) *cobra.Command {
	return &cobra.Command{
		Use:     use,
		Aliases: aliases,
		Short:   short,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			line, err := run()
			if err != nil {
				return friendlyError(err)
			}
			_, err = fmt.Fprint(cmd.OutOrStdout(), line)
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
	return fmt.Sprintf(msgPaused, wording.FormatRemaining(s.Remaining))
}

func resumedLine(s machine.State) string {
	if s.Phase.Kind == machine.PhaseBreak {
		return fmt.Sprintf(msgResumedBreak, wording.FormatRemaining(s.Remaining))
	}
	return fmt.Sprintf(msgResumedFocus, wording.FormatRemaining(s.Remaining))
}

func skippedLine(s machine.State) string {
	switch {
	case s.Status == machine.StatusDone:
		return msgSkippedEnd
	case s.Phase.Kind == machine.PhaseBreak:
		return fmt.Sprintf(msgSkippedBreak, wording.FormatRemaining(s.Phase.Length))
	case wording.OpenEnded(s.Lives):
		return fmt.Sprintf(msgSkippedFocusOpen, s.Life, wording.FormatRemaining(s.Phase.Length))
	}
	return fmt.Sprintf(msgSkippedFocus, s.Life, s.Lives, wording.FormatRemaining(s.Phase.Length))
}
