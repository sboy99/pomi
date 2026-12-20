package config

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

func TestBuildDefaultsComeFromMood(t *testing.T) {
	tests := []struct {
		mood   string
		preset machine.Preset
	}{
		{"kitten", machine.PresetShort},
		{"Tiger", machine.PresetLong},
		{"deep", machine.PresetLong},
	}
	for _, tc := range tests {
		t.Run(tc.mood, func(t *testing.T) {
			s, _, err := Build(Flags{Mood: tc.mood, Lives: 4, Whiskers: 30 * time.Second})
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			if s.Preset != tc.preset {
				t.Errorf("preset = %+v, want %+v", s.Preset, tc.preset)
			}
		})
	}
}

func TestBuildAppliesOverrides(t *testing.T) {
	s, _, err := Build(Flags{Mood: "kitten", Pomo: "1h30m", Doro: "7", Lives: 3, Whiskers: 20 * time.Second})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if s.Preset.Focus != 90*time.Minute || s.Preset.Break != 7*time.Minute {
		t.Errorf("focus/break = %v/%v", s.Preset.Focus, s.Preset.Break)
	}
	if s.Lives != 3 || s.Warn != 20*time.Second {
		t.Errorf("lives/warn = %d/%v", s.Lives, s.Warn)
	}
	if s.Ticks != 10*time.Second {
		t.Errorf("ticks = %v, want 10s", s.Ticks)
	}
}

func TestBuildNoPawsTurnsTicksOff(t *testing.T) {
	s, _, err := Build(Flags{Mood: "kitten", NoPaws: true})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if s.Ticks != 0 {
		t.Errorf("ticks = %v, want 0", s.Ticks)
	}
}

func TestBuildPassesOptionsThrough(t *testing.T) {
	_, o, err := Build(Flags{Mood: "kitten", Hush: true, NoNotify: true})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if !o.Hush || !o.NoNotify {
		t.Errorf("options = %+v", o)
	}
}

func TestBuildPassesQuietAndForegroundThrough(t *testing.T) {
	_, o, err := Build(Flags{Mood: "kitten", Quiet: true})
	if err != nil || !o.Quiet {
		t.Errorf("quiet: options = %+v, err = %v", o, err)
	}
	_, o, err = Build(Flags{Mood: "kitten", Foreground: true})
	if err != nil || !o.Foreground {
		t.Errorf("foreground: options = %+v, err = %v", o, err)
	}
	_, o, _ = Build(Flags{Mood: "kitten"})
	if o.Quiet || o.Foreground {
		t.Errorf("defaults should be off: %+v", o)
	}
}

func TestBuildRejectsQuietWithForeground(t *testing.T) {
	_, _, err := Build(Flags{Mood: "kitten", Quiet: true, Foreground: true})

	if err == nil || !strings.Contains(err.Error(), "--quiet") || !strings.Contains(err.Error(), "--foreground") {
		t.Fatalf("err = %v, want one naming --quiet and --foreground", err)
	}
}

func TestBuildErrorsNameTheFlag(t *testing.T) {
	tests := []struct {
		name  string
		flags Flags
		want  string
	}{
		{"mood", Flags{Mood: "puppy"}, "--mood"},
		{"pomo", Flags{Mood: "kitten", Pomo: "4o"}, `--pomo "4o": not a length; try 40m`},
		{"doro", Flags{Mood: "kitten", Doro: "-3"}, `--doro "-3"`},
		{"pomo range", Flags{Mood: "kitten", Pomo: "9999h"}, "--pomo"},
		{"doro range", Flags{Mood: "kitten", Doro: "1s"}, "--doro"},
		{"lives", Flags{Mood: "kitten", Lives: -1}, "--lives"},
		{"whiskers", Flags{Mood: "kitten", Whiskers: 99 * time.Minute}, "--whiskers"},
		{"whiskers negative", Flags{Mood: "kitten", Whiskers: -time.Second}, "--whiskers"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := Build(tc.flags)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want containing %q", err, tc.want)
			}
		})
	}
}

func TestBuildValidationErrorsKeepSentinelAndHideFieldNames(t *testing.T) {
	_, _, err := Build(Flags{Mood: "kitten", Lives: -1})
	if !errors.Is(err, machine.ErrInvalidSettings) {
		t.Fatalf("err = %v, want ErrInvalidSettings", err)
	}
	if strings.Contains(err.Error(), "settings: lives") {
		t.Errorf("err names internal field: %v", err)
	}
}

func TestFlagForField(t *testing.T) {
	for field, want := range map[string]string{
		"focus": "--pomo", "break": "--doro", "lives": "--lives",
		"warn": "--whiskers", "ticks": "--no-paws",
	} {
		got, ok := flagForField(field)
		if !ok || got != want {
			t.Errorf("flagForField(%q) = %q, %v, want %q", field, got, ok, want)
		}
	}
	if _, ok := flagForField("other"); ok {
		t.Error("flagForField(other) should report unknown")
	}
}

func TestValidateHidesUnknownFieldNames(t *testing.T) {
	err := validateErr(&machine.FieldError{Field: "secret", Msg: "is bad"})
	if !errors.Is(err, machine.ErrInvalidSettings) || strings.Contains(err.Error(), "secret") {
		t.Errorf("err = %v", err)
	}
}
