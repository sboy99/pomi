// Package config resolves raw flag values into validated, immutable
// session settings. It imports nothing from the rest of the project.
package config

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Preset is a named pair of focus and break lengths (the "mood").
type Preset string

// The two presets.
const (
	PresetShort Preset = "short"
	PresetLong  Preset = "long"
)

const defaultRounds = 4

// Settings is a resolved, validated configuration. It is a value: resolving
// again returns a new one.
type Settings struct {
	Preset        Preset
	Rounds        int // 0 means run until stopped
	FocusDuration time.Duration
	BreakDuration time.Duration
	WarningLead   time.Duration // 0 disables the warning cue
	Sounds        bool
	PawTicks      bool
	Notifications bool
	Quiet         bool
}

// Raw holds flag values exactly as the user typed them. Empty means unset.
type Raw struct {
	Mood   string
	Focus  string
	Break  string
	Rounds string

	WarningLead string
	NoPaws      bool
	Hush        bool
	NoNotify    bool
	Quiet       bool
}

// Resolve turns raw flag values into Settings, or reports the first invalid one.
func Resolve(raw Raw) (Settings, error) {
	preset, err := parsePreset(raw.Mood)
	if err != nil {
		return Settings{}, err
	}
	base := presetDurations[preset]
	focus, err := durationOr(FieldFocus, raw.Focus, base.focus)
	if err != nil {
		return Settings{}, err
	}
	rest, err := durationOr(FieldBreak, raw.Break, base.rest)
	if err != nil {
		return Settings{}, err
	}
	rounds, err := parseRounds(raw.Rounds)
	if err != nil {
		return Settings{}, err
	}
	lead, err := parseWarningLead(raw.WarningLead)
	if err != nil {
		return Settings{}, err
	}
	return Settings{
		Preset: preset, Rounds: rounds, FocusDuration: focus, BreakDuration: rest,
		WarningLead: lead, Sounds: !raw.Hush, PawTicks: !raw.NoPaws,
		Notifications: !raw.NoNotify, Quiet: raw.Quiet,
	}, nil
}

type presetLengths struct{ focus, rest time.Duration }

var presetDurations = map[Preset]presetLengths{
	PresetShort: {focus: 25 * time.Minute, rest: 5 * time.Minute},
	PresetLong:  {focus: 50 * time.Minute, rest: 10 * time.Minute},
}

var moodSynonyms = map[string]Preset{
	"kitten": PresetShort, "short": PresetShort, "classic": PresetShort,
	"tiger": PresetLong, "long": PresetLong, "deep": PresetLong,
}

func parsePreset(mood string) (Preset, error) {
	if mood == "" {
		return PresetShort, nil
	}
	preset, ok := moodSynonyms[strings.ToLower(strings.TrimSpace(mood))]
	if !ok {
		return "", fieldErrorf(FieldMood, "unknown mood %q, choose one of: %s", mood, moodChoices)
	}
	return preset, nil
}

func durationOr(field Field, raw string, fallback time.Duration) (time.Duration, error) {
	if raw == "" {
		return fallback, nil
	}
	if bareNumber.MatchString(raw) {
		return 0, fieldErrorf(field, "%q has no unit, did you mean %sm?", raw, raw)
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fieldErrorf(field, "%q is not a duration like 25m or 1h30m", raw)
	}
	if d <= 0 || d > maxDuration {
		return 0, fieldErrorf(field, "%q must be more than 0 and at most 24h", raw)
	}
	return d, nil
}

func parseRounds(raw string) (int, error) {
	if raw == "" {
		return defaultRounds, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fieldErrorf(FieldRounds, "%q is not a whole number", raw)
	}
	if n < 0 {
		return 0, fieldErrorf(FieldRounds, "%q must be 0 or more (0 runs until stopped)", raw)
	}
	return n, nil
}

var bareNumber = regexp.MustCompile(`^[+-]?[0-9]+(\.[0-9]+)?$`)

const (
	maxDuration = 24 * time.Hour
	moodChoices = "kitten, short, classic, tiger, long, deep"
)

// Field names the setting an error is about.
type Field string

// The settings that can be invalid.
const (
	FieldMood   Field = "mood"
	FieldFocus  Field = "focus"
	FieldBreak  Field = "break"
	FieldRounds Field = "rounds"

	FieldWarningLead Field = "warning lead"
)

// FieldError is a validation failure for one setting.
type FieldError struct {
	Field Field
	Msg   string
}

func (e *FieldError) Error() string { return e.Msg }

func fieldErrorf(field Field, format string, args ...any) *FieldError {
	return &FieldError{Field: field, Msg: fmt.Sprintf(format, args...)}
}
