package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

func writeRootHelp(out io.Writer) {
	fmt.Fprint(out, "Pomi is a cat-themed pomodoro timer.\n\nUsage:\n  pomi <command> [flags]\n\nCommands:\n")
	tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "  CAT\tPLAIN\tALSO\tWHAT IT DOES")
	for _, spec := range commandSpecs {
		fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\n", spec.Cat, spec.Name, strings.Join(spec.Aliases, ", "), spec.Short)
	}
	fmt.Fprintln(tw, "  \tversion\t\tPrint the version")
	tw.Flush()
	fmt.Fprint(out, "\nFlags:\n  -h, --help      Show help\n      --version   Print the version\n")
}

func helpFunc(cmd *cobra.Command, _ []string) {
	if cmd.HasParent() {
		fmt.Fprintf(cmd.OutOrStdout(), "%s\n\nUsage:\n  %s\n", cmd.Short, cmd.UseLine())
		return
	}
	writeRootHelp(cmd.OutOrStdout())
}
