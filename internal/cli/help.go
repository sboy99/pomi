package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

func writeRootHelp(out io.Writer) error {
	var text strings.Builder
	text.WriteString("Pomi is a cat-themed pomodoro timer.\n\nUsage:\n  pomi <command> [flags]\n\nCommands:\n")
	tw := tabwriter.NewWriter(&text, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "  CAT\tPLAIN\tALSO\tWHAT IT DOES")
	for _, spec := range commandSpecs {
		fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\n", spec.Cat, spec.Name, strings.Join(spec.Aliases, ", "), spec.Short)
	}
	fmt.Fprintln(tw, "  \tversion\t\tPrint the version")
	if err := tw.Flush(); err != nil {
		return err
	}
	text.WriteString("\nFlags:\n  -h, --help      Show help\n      --version   Print the version\n")
	_, err := io.WriteString(out, text.String())
	return err
}

// helpFunc cannot return an error to cobra, so a failed write is reported on
// stderr instead.
func helpFunc(cmd *cobra.Command, _ []string) {
	var err error
	if cmd.HasParent() {
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s\n\nUsage:\n  %s\n", cmd.Short, cmd.UseLine())
	} else {
		err = writeRootHelp(cmd.OutOrStdout())
	}
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "pomi: writing help: %v\n", err)
	}
}
