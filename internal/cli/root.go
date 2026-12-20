package cli

import "github.com/spf13/cobra"

// NewRoot builds the pomi root command that reports the given version.
func NewRoot(version string) *cobra.Command {
	root := &cobra.Command{
		Use:          "pomi",
		Short:        "Pomi, the cat who runs your Pomodoro",
		Version:      version,
		SilenceUsage: true,
	}
	root.SetVersionTemplate("pomi version {{.Version}}\n")
	return root
}
