package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

const defaultTicks = 10 * time.Second

const invalidSettingsPrefix = "invalid settings: "

// Flags holds the raw values the user typed, before defaults. An empty Pomo
// or Doro means "take the length from the mood".
type Flags struct {
	Mood     string
	Pomo     string
	Doro     string
	Lives    int
	Whiskers time.Duration
	NoPaws   bool
	Hush     bool
	NoNotify bool
}

// Options holds the non-machine settings that listeners honour.
type Options struct {
	Hush     bool
	NoNotify bool
}

// Build turns raw flags into validated machine settings plus listener
// options. Every error names the flag as the user typed it.
func Build(f Flags) (machine.Settings, Options, error) {
	s, err := settingsFromMood(f.Mood)
	if err != nil {
		return machine.Settings{}, Options{}, err
	}
	if s, err = applyLengths(s, f.Pomo, f.Doro); err != nil {
		return machine.Settings{}, Options{}, err
	}
	s = applyLives(s, f.Lives)
	s = applyWhiskers(s, f.Whiskers)
	s = applyTicks(s, f.NoPaws)
	if err := validate(s); err != nil {
		return machine.Settings{}, Options{}, err
	}
	return s, Options{Hush: f.Hush, NoNotify: f.NoNotify}, nil
}

func settingsFromMood(name string) (machine.Settings, error) {
	mood, err := ParseMood(name)
	if err != nil {
		return machine.Settings{}, err
	}
	s := machine.DefaultSettings()
	s.Preset = mood.Preset()
	return s, nil
}

func applyLengths(s machine.Settings, pomo, doro string) (machine.Settings, error) {
	if pomo != "" {
		d, err := parseFlagDuration("--pomo", pomo)
		if err != nil {
			return s, err
		}
		s.Preset.Focus = d
	}
	if doro != "" {
		d, err := parseFlagDuration("--doro", doro)
		if err != nil {
			return s, err
		}
		s.Preset.Break = d
	}
	return s, nil
}

func parseFlagDuration(flag, raw string) (time.Duration, error) {
	d, err := ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s %q: %w", flag, raw, err)
	}
	return d, nil
}

func applyLives(s machine.Settings, lives int) machine.Settings {
	s.Lives = lives
	return s
}

func applyWhiskers(s machine.Settings, warn time.Duration) machine.Settings {
	s.Warn = warn
	return s
}

func applyTicks(s machine.Settings, noPaws bool) machine.Settings {
	s.Ticks = defaultTicks
	if noPaws {
		s.Ticks = 0
	}
	return s
}

// validate runs Settings.Validate and rewrites the field name in its error
// to the flag that controls it.
func validate(s machine.Settings) error {
	err := s.Validate()
	if err == nil {
		return nil
	}
	field, rest, ok := strings.Cut(strings.TrimPrefix(err.Error(), invalidSettingsPrefix), " ")
	if !ok {
		return err
	}
	return fmt.Errorf("%w: %s %s", machine.ErrInvalidSettings, flagForField(field), rest)
}

func flagForField(field string) string {
	switch field {
	case "focus":
		return "--pomo"
	case "break":
		return "--doro"
	case "lives":
		return "--lives"
	case "warn":
		return "--whiskers"
	case "ticks":
		return "--no-paws/ticks"
	}
	return field
}
