package cli

import (
	"fmt"
	"strings"
)

// spellings lists every way a spec can be typed, with its dashes.
func spellings(spec flagSpec) []string {
	out := []string{"--" + spec.Name}
	for _, alias := range spec.Aliases {
		out = append(out, "--"+alias)
	}
	for _, letter := range spec.Shorthands {
		out = append(out, "-"+string(letter))
	}
	return out
}

// spellingOwners maps each typed spelling to the canonical flag it reaches.
func spellingOwners(specs []flagSpec) map[string]string {
	owners := map[string]string{}
	for _, spec := range specs {
		for _, spelling := range spellings(spec) {
			owners[spelling] = spec.Name
		}
	}
	return owners
}

// typedSpellings extracts the flag spellings in args, in order. A single-dash
// token counts each letter, so -qb is -q and -b. Values and unknown tokens
// are returned too; the caller ignores what it does not recognise.
func typedSpellings(args []string) []string {
	var out []string
	for _, arg := range args {
		switch {
		case arg == "--":
			return out
		case strings.HasPrefix(arg, "--"):
			name, _, _ := strings.Cut(arg, "=")
			out = append(out, name)
		case strings.HasPrefix(arg, "-") && len(arg) > 1:
			letters, _, _ := strings.Cut(arg[1:], "=")
			for _, letter := range letters {
				out = append(out, "-"+string(letter))
			}
		}
	}
	return out
}

// checkAliasConflict errors when two different spellings of one flag appear
// in args, for example --focus 30m --pomo 40m. Repeating one spelling is fine.
func checkAliasConflict(specs []flagSpec, args []string) error {
	owners := spellingOwners(specs)
	seen := map[string]string{}
	for _, spelling := range typedSpellings(args) {
		canonical, known := owners[spelling]
		if !known {
			continue
		}
		first, dup := seen[canonical]
		if dup && first != spelling {
			return fmt.Errorf("%s and %s set the same setting, use only one of them", first, spelling)
		}
		seen[canonical] = spelling
	}
	return nil
}
