package cli

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

// Watcher brings the live view of a running session back to the terminal.
type Watcher interface {
	Watch(ctx context.Context) error
}

func newWatchCmd(watcher Watcher) *cobra.Command {
	return &cobra.Command{
		Use:     "watch",
		Aliases: []string{"pet"},
		Short:   msgWatchShort,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return friendlyError(watcher.Watch(ctx))
		},
	}
}
