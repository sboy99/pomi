package cli

import (
	"context"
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

// NewRoot builds the pomi root command; commands hand work to starter.
func NewRoot(version string, starter Starter) *cobra.Command {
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
	root.SetVersionTemplate(msgVersionLine)
	root.AddCommand(newStartCmd(starter), newVersionCmd(version))
	return root
}

// Run executes root with args (normalized for forgiving command matching)
// and returns the process exit code, printing any error as
// "Pomi: <message>" on stderr.
func Run(root *cobra.Command, args []string) int {
	root.SetArgs(normalizeArgs(root, args))
	if err := root.Execute(); err != nil {
		_, _ = fmt.Fprintln(root.ErrOrStderr(), msgErrorPrefix+err.Error())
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

func newVersionCmd(version string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: msgVersionShort,
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "pomi version %s\n", version)
		},
	}
}
