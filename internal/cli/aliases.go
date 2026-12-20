package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/pflag"
)

// flagAliases maps each alias to the canonical start flag it stands for.
var flagAliases = map[string]string{
	"focus":    "pomo",
	"work":     "pomo",
	"break":    "doro",
	"rest":     "doro",
	"rounds":   "lives",
	"warn":     "whiskers",
	"no-ticks": "no-paws",
	"mute":     "hush",
	"silent":   "hush",
}

// normalizeAliases rewrites alias flag names to their canonical name, so
// aliases work without being registered (and listed) as flags of their own.
func normalizeAliases(_ *pflag.FlagSet, name string) pflag.NormalizedName {
	if canonical, ok := flagAliases[name]; ok {
		return pflag.NormalizedName(canonical)
	}
	return pflag.NormalizedName(name)
}

// withAliases appends the "(also --x, --y)" suffix listing every alias of
// the canonical flag, in alphabetical order.
func withAliases(usage, canonical string) string {
	var names []string
	for alias, target := range flagAliases {
		if target == canonical {
			names = append(names, "--"+alias)
		}
	}
	if len(names) == 0 {
		return usage
	}
	sort.Strings(names)
	return usage + fmt.Sprintf(msgAlsoFormat, strings.Join(names, ", "))
}
