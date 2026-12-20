package cli

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// normalizeArgs returns a copy of args made forgiving: the first command
// argument is lowercased when it case-insensitively matches a command or
// alias, and a leading "--name" becomes "name" when that is a known command.
// Flags (and the values of value-taking flags) before the command are skipped.
func normalizeArgs(root *cobra.Command, args []string) []string {
	out := append([]string(nil), args...)
	if len(out) == 0 {
		return out
	}
	if name, ok := strings.CutPrefix(out[0], "--"); ok && isCommandName(root, name) {
		out[0] = strings.ToLower(name)
		return out
	}
	for i := 0; i < len(out); i++ {
		arg := out[i]
		if strings.HasPrefix(arg, "-") {
			if takesSeparateValue(root, arg) {
				i++
			}
			continue
		}
		if isCommandName(root, arg) {
			out[i] = strings.ToLower(arg)
		}
		break
	}
	return out
}

// isCommandName reports whether name matches a root subcommand's name or
// alias, ignoring case.
func isCommandName(root *cobra.Command, name string) bool {
	lower := strings.ToLower(name)
	for _, cmd := range root.Commands() {
		if cmd.Name() == lower || cmd.HasAlias(lower) {
			return true
		}
	}
	return false
}

// takesSeparateValue reports whether arg is a value-taking flag written as
// "--flag" or "-f" (value in the next argument) rather than "--flag=value".
func takesSeparateValue(root *cobra.Command, arg string) bool {
	if strings.Contains(arg, "=") {
		return false
	}
	for _, cmd := range root.Commands() {
		if flag := lookupFlag(cmd.Flags(), arg); flag != nil {
			return flag.NoOptDefVal == ""
		}
	}
	return false
}

func lookupFlag(flags *pflag.FlagSet, arg string) *pflag.Flag {
	if name, ok := strings.CutPrefix(arg, "--"); ok {
		return flags.Lookup(name)
	}
	if short, ok := strings.CutPrefix(arg, "-"); ok && len(short) == 1 {
		return flags.ShorthandLookup(short)
	}
	return nil
}
