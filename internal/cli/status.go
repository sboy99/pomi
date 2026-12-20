package cli

import (
	"fmt"

	"github.com/sboy99/pomi/internal/machine"
	"github.com/spf13/cobra"
)

// newStatusCmds builds the read-only status and stop commands.
func newStatusCmds(remote Remote) []*cobra.Command {
	status := newQueryCmd("peek", []string{"status", "time", "left"}, msgStatusShort, remote.State, StatusLine)
	stop := newQueryCmd("stop", []string{"quit", "end", "cancel"}, msgStopShort, remote.Stop, goodbyeLine)
	return []*cobra.Command{status, stop}
}

// newQueryCmd builds a command that fetches a state and prints line(state).
func newQueryCmd(use string, aliases []string, short string, fetch func() (machine.State, error), line func(machine.State) string) *cobra.Command {
	return &cobra.Command{
		Use:     use,
		Aliases: aliases,
		Short:   short,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			state, err := fetch()
			if err != nil {
				return friendlyError(err)
			}
			_, err = fmt.Fprint(cmd.OutOrStdout(), line(state))
			return err
		},
	}
}

// StatusLine words the state of a session as one line ending in a newline.
func StatusLine(s machine.State) string {
	switch {
	case s.Status == machine.StatusPaused:
		return fmt.Sprintf(msgStatusPaused, formatRemaining(s.Remaining))
	case s.Status != machine.StatusRunning:
		return msgStatusIdle
	case s.Phase.Kind == machine.PhaseBreak:
		return fmt.Sprintf(msgStatusBreak, formatRemaining(s.Remaining), s.Life)
	case s.Lives == 0:
		return fmt.Sprintf(msgStatusFocusOpen, formatRemaining(s.Remaining), s.Life)
	}
	return fmt.Sprintf(msgStatusFocus, formatRemaining(s.Remaining), s.Life, s.Lives)
}

// goodbyeLine words the end of a stopped session with its finished pomos.
func goodbyeLine(s machine.State) string {
	return fmt.Sprintf(msgGoodbye, plural(completedPomos(s), "pomo"))
}

// completedPomos counts finished focus phases: a break in life N means N
// focus phases are behind it, a focus in life N means N-1.
func completedPomos(s machine.State) int {
	if s.Phase.Kind == machine.PhaseBreak {
		return max(s.Life, 0)
	}
	return max(s.Life-1, 0)
}
