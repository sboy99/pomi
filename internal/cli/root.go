package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
	"github.com/spf13/cobra"
)

const suggestionDistance = 2

// Starter runs a session with validated settings; main supplies the implementation.
type Starter interface {
	Start(ctx context.Context, settings machine.Settings, opts config.Options) error
}

// NewRoot builds the pomi root command; start hands work to starter, watch to
// watcher and the control commands to remote; the hidden daemon command runs daemonRun.
func NewRoot(version string, starter Starter, remote Remote, watcher Watcher, daemonRun func(ctx context.Context, noMenuBar bool) error) *cobra.Command {
	root := &cobra.Command{
		Use:           "pomi",
		Short:         msgRootShort,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          rootArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
		SuggestionsMinimumDistance: suggestionDistance,
	}
	root.SetVersionTemplate(versionLine(version))
	root.AddCommand(newStartCmd(starter), newVersionCmd(version))
	root.AddCommand(newWatchCmd(watcher))
	root.AddCommand(newControlCmds(remote)...)
	root.AddCommand(newStatusCmds(remote)...)
	root.AddCommand(newDaemonCmd(remote, daemonRun))
	return root
}

// Run executes root with args (normalized for forgiving command matching)
// and returns the process exit code, printing any error as
// "Pomi: <message>" on stderr.
func Run(root *cobra.Command, args []string) int {
	root.SetArgs(normalizeArgs(root, args))
	if err := root.Execute(); err != nil {
		_, _ = fmt.Fprintln(root.ErrOrStderr(), errorLine(err))
		return 1
	}
	return 0
}

// rootArgs rejects stray words at the root, suggesting the closest command.
func rootArgs(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	if suggestions := cmd.SuggestionsFor(args[0]); len(suggestions) > 0 {
		return fmt.Errorf(msgDidYouMean, suggestions[0]) //nolint:staticcheck // user-facing sentence
	}
	return fmt.Errorf(msgUnknownCommand, args[0])
}

// userFacing marks an error from another package whose text is already a
// complete message for the user, so it is printed as is.
type userFacing interface {
	error
	UserFacing()
}

// errorLine words err for stderr: user-facing messages as is, others prefixed.
func errorLine(err error) string {
	if ue, ok := errors.AsType[*userError](err); ok {
		return ue.message
	}
	if _, ok := errors.AsType[userFacing](err); ok {
		return err.Error()
	}
	return msgErrorPrefix + err.Error()
}
