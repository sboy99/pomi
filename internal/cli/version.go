package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// versionLine is the one-line version output shared by `pomi version` and
// `pomi --version`.
func versionLine(version string) string {
	return fmt.Sprintf(msgVersionLine, version)
}

func newVersionCmd(version string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: msgVersionShort,
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			_, _ = fmt.Fprint(cmd.OutOrStdout(), versionLine(version))
		},
	}
}
