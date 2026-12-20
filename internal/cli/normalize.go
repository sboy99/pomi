package cli

import "strings"

var rootFlags = map[string]bool{"--help": true, "-h": true, "--version": true}

// normalizeArgs lowercases the first argument and strips its leading dashes,
// unless it is a real root flag. Later arguments are returned untouched.
func normalizeArgs(args []string) []string {
	if len(args) == 0 {
		return args
	}
	first := strings.ToLower(args[0])
	if !rootFlags[first] {
		first = strings.TrimLeft(first, "-")
	}
	return append([]string{first}, args[1:]...)
}
