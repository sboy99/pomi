package cli

import (
	"github.com/spf13/pflag"

	"github.com/sboy99/pomi/internal/config"
)

// flagKind is the value type of a flag.
type flagKind int

const (
	kindString flagKind = iota
	kindBool
)

// flagSpec describes one flag: its canonical name, the aliases that reach it,
// any single-letter shorthands, and the config field it feeds (empty for flags
// that are not validated settings). Cat words live here and in help text only.
type flagSpec struct {
	Name       string
	Aliases    []string
	Shorthands string
	Kind       flagKind
	Field      config.Field
	Usage      string
}

// Canonical names of the boolean flags.
const (
	flagNoTicks  = "no-paws"
	flagMute     = "hush"
	flagNoNotify = "no-notify"
	flagQuiet    = "quiet"
)

// startFlags is the table every start flag is built from. To add a flag or an
// alias, add a row; registration and alias lookup both read this table.
var startFlags = []flagSpec{
	{Name: "mood", Field: config.FieldPreset, Usage: "preset: kitten (25/5) or tiger (50/10)"},
	{Name: "pomo", Aliases: []string{"focus", "work"}, Field: config.FieldFocus, Usage: "focus length, e.g. 25m"},
	{Name: "doro", Aliases: []string{"break", "rest"}, Field: config.FieldBreak, Usage: "break length, e.g. 5m"},
	{Name: "lives", Aliases: []string{"rounds"}, Field: config.FieldRounds, Usage: "number of rounds, 0 runs until stopped"},
	{Name: "whiskers", Aliases: []string{"warn"}, Field: config.FieldWarningLead, Usage: "warning before a phase ends, e.g. 30s, 0 disables"},
	{Name: flagNoTicks, Aliases: []string{"no-ticks"}, Kind: kindBool, Usage: "turn off paw ticks"},
	{Name: flagMute, Aliases: []string{"mute", "silent"}, Kind: kindBool, Usage: "turn off sounds, keep notifications"},
	{Name: flagNoNotify, Kind: kindBool, Usage: "turn off desktop notifications"},
	{Name: flagQuiet, Aliases: []string{"background"}, Shorthands: "qb", Kind: kindBool, Usage: "run in the background"},
}

// registerFlags defines each spec under its canonical name and teaches the
// set to resolve aliases to it.
func registerFlags(set *pflag.FlagSet, specs []flagSpec) {
	set.SetNormalizeFunc(aliasNormalizer(specs))
	for _, spec := range specs {
		if spec.Kind == kindBool {
			registerBool(set, spec)
			continue
		}
		set.String(spec.Name, "", spec.Usage)
	}
}

// registerBool defines a bool flag. pflag allows one shorthand per flag, so
// each extra shorthand is a hidden flag sharing the canonical flag's value.
func registerBool(set *pflag.FlagSet, spec flagSpec) {
	first, rest := "", ""
	if spec.Shorthands != "" {
		first, rest = spec.Shorthands[:1], spec.Shorthands[1:]
	}
	set.BoolP(spec.Name, first, false, spec.Usage)
	canonical := set.Lookup(spec.Name)
	for _, letter := range rest {
		set.AddFlag(&pflag.Flag{
			Name: spec.Name + "-shorthand-" + string(letter), Shorthand: string(letter),
			Value: canonical.Value, NoOptDefVal: canonical.NoOptDefVal, Hidden: true,
		})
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
