package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

// newDaemonCmd builds the hidden daemon command: run serves until shutdown,
// shutdown asks the running daemon to exit.
func newDaemonCmd(remote Remote, daemonRun func(ctx context.Context, noMenuBar bool) error) *cobra.Command {
	daemon := &cobra.Command{
		Use:    "daemon",
		Short:  msgDaemonShort,
		Hidden: true,
		Args:   cobra.NoArgs,
		RunE:   func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	var noMenuBar bool
	run := &cobra.Command{
		Use:   "run",
		Short: msgDaemonRunShort,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return daemonRun(ctx, noMenuBar)
		},
	}
	run.Flags().BoolVar(&noMenuBar, "no-menubar", false, "Run without the menu bar")
	_ = run.Flags().MarkHidden("no-menubar")
	shutdown := &cobra.Command{
		Use:   "shutdown",
		Short: msgDaemonStop,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := remote.Shutdown(); err != nil {
				return friendlyError(err)
			}
			_, err := fmt.Fprint(cmd.OutOrStdout(), msgDaemonGone)
			return err
		},
	}
	daemon.AddCommand(run, shutdown)
	return daemon
}
