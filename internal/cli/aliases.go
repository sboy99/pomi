package cli

import "github.com/spf13/pflag"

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
