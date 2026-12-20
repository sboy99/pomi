package cli

import (
	"strings"

	"github.com/spf13/cobra"
)

// normalizeArgs returns a copy of args made forgiving: the first non-flag
// argument is lowercased when it case-insensitively matches a command or
// alias, and a leading "--name" becomes "name" when that is a known command.
func normalizeArgs(root *cobra.Command, args []string) []string {
	out := append([]string(nil), args...)
	if len(out) == 0 {
		return out
	}
	if name, ok := strings.CutPrefix(out[0], "--"); ok {
		if known(root, name) {
			out[0] = strings.ToLower(name)
		}
		return out
	}
	for i, arg := range out {
		if strings.HasPrefix(arg, "-") {
			continue
		}
		if known(root, arg) {
			out[i] = strings.ToLower(arg)
		}
		break
	}
	return out
}

func known(root *cobra.Command, name string) bool {
	for _, cmd := range root.Commands() {
		if strings.EqualFold(cmd.Name(), name) {
			return true
		}
		for _, alias := range cmd.Aliases {
			if strings.EqualFold(alias, name) {
				return true
			}
		}
	}
	return false
}
