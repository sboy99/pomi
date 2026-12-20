// Package cli is the command-line surface of pomi.
package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// Execute runs pomi with args (without the program name). It returns a
// non-nil error when the run fails; the caller reports it and exits.
func Execute(args []string, stdout, stderr io.Writer, version string) error {
	args = normalizeArgs(args)
	root := newRoot(stdout, stderr, version, args)
	if name, unknown := unknownCommand(root, args); unknown {
		return unknownCommandError(name)
	}
	root.SetArgs(args)
	return root.Execute()
}

// commandNameArgs is how many leading arguments name the command itself; the
// rest are the command's own flags.
const commandNameArgs = 1

func newRoot(stdout, stderr io.Writer, version string, args []string) *cobra.Command {
	root := &cobra.Command{
		Use:           "pomi",
		Version:       version,
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.NoArgs,
		RunE:          func(cmd *cobra.Command, _ []string) error { return writeRootHelp(cmd.OutOrStdout()) },
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetVersionTemplate("pomi {{.Version}}\n")
	root.SetHelpFunc(helpFunc)
	root.CompletionOptions.DisableDefaultCmd = true
	for _, spec := range commandSpecs {
		root.AddCommand(commandFor(spec, args))
	}
	root.AddCommand(versionCommand(version))
	return root
}

func commandFor(spec commandSpec, args []string) *cobra.Command {
	switch spec.Name {
	case "start":
		return startCommand(spec, args[min(commandNameArgs, len(args)):])
	default:
		return stubCommand(spec)
	}
}

func stubCommand(spec commandSpec) *cobra.Command {
	return &cobra.Command{
		Use:     spec.Name,
		Aliases: append([]string{spec.Cat}, spec.Aliases...),
		Short:   spec.Short,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "pomi %s: not implemented yet\n", spec.Name)
			return err
		},
	}
}

func versionCommand(version string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "pomi %s\n", version)
			return err
		},
	}
}

// unknownCommand reports the first argument when it is neither a flag nor a
// known command.
func unknownCommand(root *cobra.Command, args []string) (string, bool) {
	if len(args) == 0 || args[0] == "" || args[0][0] == '-' {
		return "", false
	}
	if args[0] == "help" {
		return "", false
	}
	found, _, err := root.Find(args[:1])
	return args[0], err != nil || found == root
}

func unknownCommandError(name string) error {
	if plain, ok := suggest(name); ok {
		return fmt.Errorf("unknown command %q\n\nDid you mean pomi %s?", name, plain)
	}
	return fmt.Errorf("unknown command %q\n\nRun pomi help to see the commands.", name)
}
