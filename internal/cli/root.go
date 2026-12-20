package cli

import (
	"context"
	"fmt"

	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
	"github.com/spf13/cobra"
)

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
	}
	root.SetVersionTemplate(msgVersionLine)
	root.AddCommand(newStartCmd(starter), newVersionCmd(version))
	return root
}

// Run executes root and returns the process exit code, printing any error
// as "Pomi: <message>" on stderr.
func Run(root *cobra.Command) int {
	if err := root.Execute(); err != nil {
		_, _ = fmt.Fprintln(root.ErrOrStderr(), msgErrorPrefix+err.Error())
		return 1
	}
	return 0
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
