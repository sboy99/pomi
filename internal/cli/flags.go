package cli

import (
	"github.com/spf13/pflag"

	"github.com/sboy99/pomi/internal/config"
)

// flagSpec describes one flag: its canonical name, the aliases that reach it,
// and the config field it feeds (empty for flags that are not settings).
// Cat words live here and in help text only.
type flagSpec struct {
	Name    string
	Aliases []string
	Field   config.Field
	Usage   string
}

// startFlags is the table every start flag is built from. To add a flag or an
// alias, add a row; registration and alias lookup both read this table.
var startFlags = []flagSpec{
	{Name: "mood", Field: config.FieldMood, Usage: "preset: kitten (25/5) or tiger (50/10)"},
	{Name: "pomo", Aliases: []string{"focus", "work"}, Field: config.FieldFocus, Usage: "focus length, e.g. 25m"},
	{Name: "doro", Aliases: []string{"break", "rest"}, Field: config.FieldBreak, Usage: "break length, e.g. 5m"},
	{Name: "lives", Aliases: []string{"rounds"}, Field: config.FieldRounds, Usage: "number of rounds, 0 runs until stopped"},
}

// registerStringFlags defines each spec as a string flag under its canonical
// name and teaches the set to resolve aliases to it.
func registerStringFlags(set *pflag.FlagSet, specs []flagSpec) {
	set.SetNormalizeFunc(aliasNormalizer(specs))
	for _, spec := range specs {
		set.String(spec.Name, "", spec.Usage)
	}
}

// aliasNormalizer maps every alias to its canonical flag name. pflag applies
// it to flags on both definition and lookup, so aliases need no registration.
func aliasNormalizer(specs []flagSpec) func(*pflag.FlagSet, string) pflag.NormalizedName {
	canonical := map[string]string{}
	for _, spec := range specs {
		for _, alias := range spec.Aliases {
			canonical[alias] = spec.Name
		}
	}
	return func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		if plain, ok := canonical[name]; ok {
			name = plain
		}
		return pflag.NormalizedName(name)
	}
}

// flagFor returns the canonical flag name that feeds field.
func flagFor(specs []flagSpec, field config.Field) string {
	for _, spec := range specs {
		if spec.Field == field {
			return spec.Name
		}
	}
	return string(field)
}
