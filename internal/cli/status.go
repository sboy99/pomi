package cli

import (
	"fmt"

	"github.com/sboy99/pomi/internal/machine"
	"github.com/sboy99/pomi/internal/wording"
	"github.com/spf13/cobra"
)

// newStatusCmds builds the read-only status and stop commands.
func newStatusCmds(remote Remote) []*cobra.Command {
	status := newQueryCmd("peek", []string{"status", "time", "left"}, msgStatusShort, remote.State, wording.StatusLine)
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

// goodbyeLine words the end of a stopped session with its finished pomos, or
// says nothing was running when the state carries no session.
func goodbyeLine(s machine.State) string {
	if s.Status == machine.StatusIdle || s.Life <= 0 {
		return msgNotRunning + "\n"
	}
	return fmt.Sprintf(msgGoodbye, wording.Plural(completedPomos(s), "pomo"))
}

// completedPomos counts finished focus phases: a break in life N means N
// focus phases are behind it, a focus in life N means N-1.
func completedPomos(s machine.State) int {
	if s.Phase.Kind == machine.PhaseBreak {
		return max(s.Life, 0)
	}
	return max(s.Life-1, 0)
}
