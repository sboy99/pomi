package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

var errQuietForeground = errors.New("--quiet cannot be combined with --foreground: a foreground session has no background to return to")

// Flags holds the raw values the user typed, before defaults. An empty Pomo
// or Doro means "take the length from the mood".
type Flags struct {
	Mood       string
	Pomo       string
	Doro       string
	Lives      int
	Whiskers   time.Duration
	Hush       bool
	NoNotify   bool
	Quiet      bool
	Foreground bool
}

// Options holds the non-machine settings that listeners honour.
type Options struct {
	Hush       bool
	NoNotify   bool
	Quiet      bool
	Foreground bool
	// Sound, if set, is checked before each sound; off means silence. Nil
	// means always on. The daemon owns it so the menu can flip it mid-session.
	Sound Switch
	// Notifications, if set, is checked before each notification; off means
	// none. Nil means always on.
	Notifications Switch
}

// Build turns raw flags into validated machine settings plus listener
// options. Every error names the flag as the user typed it.
func Build(f Flags) (machine.Settings, Options, error) {
	if f.Quiet && f.Foreground {
		return machine.Settings{}, Options{}, errQuietForeground
	}
	s, err := settingsFromMood(f.Mood)
	if err != nil {
		return machine.Settings{}, Options{}, err
	}
	if s, err = applyLengths(s, f.Pomo, f.Doro); err != nil {
		return machine.Settings{}, Options{}, err
	}
	s = applyLives(s, f.Lives)
	s = applyWhiskers(s, f.Whiskers)
	if err := validate(s); err != nil {
		return machine.Settings{}, Options{}, err
	}
	return s, Options{Hush: f.Hush, NoNotify: f.NoNotify, Quiet: f.Quiet, Foreground: f.Foreground}, nil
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
	if err := parseInto("--pomo", pomo, &s.Preset.Focus); err != nil {
		return s, err
	}
	return s, parseInto("--doro", doro, &s.Preset.Break)
}

// parseInto leaves dst untouched when raw is empty.
func parseInto(flag, raw string, dst *time.Duration) error {
	if raw == "" {
		return nil
	}
	d, err := parseFlagDuration(flag, raw)
	if err != nil {
		return err
	}
	*dst = d
	return nil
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

// validate runs Settings.Validate and rewrites the field name in its error
// to the flag that controls it.
func validate(s machine.Settings) error {
	return validateErr(s.Validate())
}

func validateErr(err error) error {
	var fe *machine.FieldError
	if !errors.As(err, &fe) {
		return err
	}
	if flag, ok := flagForField(fe.Field); ok {
		return fmt.Errorf("%w: %s %s", machine.ErrInvalidSettings, flag, fe.Msg)
	}
	return fmt.Errorf("%w: %s", machine.ErrInvalidSettings, fe.Msg)
}

func flagForField(field string) (string, bool) {
	flag, ok := map[string]string{
		"focus": "--pomo", "break": "--doro", "lives": "--lives",
		"warn": "--whiskers",
	}[field]
	return flag, ok
}
