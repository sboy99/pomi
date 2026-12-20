package config

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestResolveDefaultsToShortPreset(t *testing.T) {
	got, err := Resolve(Raw{})

	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	want := withDefaultCues(PresetShort, 4, 25*time.Minute, 5*time.Minute)
	if got != want {
		t.Errorf("Resolve() = %+v, want %+v", got, want)
	}
}

func TestResolvePicksPresetAndLetsExplicitValuesWin(t *testing.T) {
	minute := time.Minute
	tests := []struct {
		name string
		raw  Raw
		want Settings
	}{
		{"tiger", Raw{Preset: "tiger"}, withDefaultCues(PresetLong, 4, 50*minute, 10*minute)},
		{"kitten", Raw{Preset: "kitten"}, withDefaultCues(PresetShort, 4, 25*minute, 5*minute)},
		{"short synonym", Raw{Preset: "short"}, withDefaultCues(PresetShort, 4, 25*minute, 5*minute)},
		{"classic synonym", Raw{Preset: "classic"}, withDefaultCues(PresetShort, 4, 25*minute, 5*minute)},
		{"long synonym", Raw{Preset: "long"}, withDefaultCues(PresetLong, 4, 50*minute, 10*minute)},
		{"deep synonym", Raw{Preset: "deep"}, withDefaultCues(PresetLong, 4, 50*minute, 10*minute)},
		{"mood is case-insensitive", Raw{Preset: "TiGeR"}, withDefaultCues(PresetLong, 4, 50*minute, 10*minute)},
		{"explicit focus beats mood", Raw{Preset: "tiger", Focus: "40m"}, withDefaultCues(PresetLong, 4, 40*minute, 10*minute)},
		{"explicit break beats mood", Raw{Preset: "tiger", Break: "8m"}, withDefaultCues(PresetLong, 4, 50*minute, 8*minute)},
		{"focus and break without mood", Raw{Focus: "40m", Break: "8m"}, withDefaultCues(PresetShort, 4, 40*minute, 8*minute)},
		{"compound duration", Raw{Focus: "1h30m"}, withDefaultCues(PresetShort, 4, 90*minute, 5*minute)},
		{"rounds", Raw{Rounds: "7"}, withDefaultCues(PresetShort, 7, 25*minute, 5*minute)},
		{"rounds zero means until stopped", Raw{Rounds: "0"}, withDefaultCues(PresetShort, 0, 25*minute, 5*minute)},
		{"exactly 24h is allowed", Raw{Focus: "24h"}, withDefaultCues(PresetShort, 4, 24*time.Hour, 5*minute)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Resolve(tt.raw)

			if err != nil {
				t.Fatalf("Resolve(%+v) error = %v", tt.raw, err)
			}
			if got != tt.want {
				t.Errorf("Resolve(%+v) = %+v, want %+v", tt.raw, got, tt.want)
			}
		})
	}
}

func TestResolveRejectsInvalidValuesNamingTheField(t *testing.T) {
	tests := []struct {
		name      string
		raw       Raw
		wantField Field
		wantText  string
	}{
		{"unknown mood lists choices", Raw{Preset: "lion"}, FieldPreset, "kitten, short, classic, tiger, long, deep"},
		{"bare focus number", Raw{Focus: "40"}, FieldFocus, "did you mean 40m?"},
		{"bare break number", Raw{Break: "8"}, FieldBreak, "did you mean 8m?"},
		{"malformed focus", Raw{Focus: "soon"}, FieldFocus, `"soon"`},
		{"zero focus", Raw{Focus: "0s"}, FieldFocus, "more than 0"},
		{"negative focus", Raw{Focus: "-5m"}, FieldFocus, "more than 0"},
		{"zero break", Raw{Break: "0s"}, FieldBreak, "more than 0"},
		{"negative break", Raw{Break: "-1m"}, FieldBreak, "more than 0"},
		{"focus over 24h", Raw{Focus: "4000h"}, FieldFocus, "24h"},
		{"break just over 24h", Raw{Break: "24h1s"}, FieldBreak, "24h"},
		{"negative rounds", Raw{Rounds: "-1"}, FieldRounds, "0 or more"},
		{"non-numeric rounds", Raw{Rounds: "many"}, FieldRounds, `"many"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Resolve(tt.raw)

			var fieldErr *FieldError
			if !errors.As(err, &fieldErr) {
				t.Fatalf("Resolve(%+v) error = %v, want *FieldError", tt.raw, err)
			}
			if fieldErr.Field != tt.wantField {
				t.Errorf("Field = %q, want %q", fieldErr.Field, tt.wantField)
			}
			if !strings.Contains(fieldErr.Error(), tt.wantText) {
				t.Errorf("error %q does not contain %q", fieldErr.Error(), tt.wantText)
			}
		})
	}
}

// withDefaultCues builds the settings a user gets when no cue flags are given.
func withDefaultCues(preset Preset, rounds int, focus, rest time.Duration) Settings {
	return Settings{
		Preset: preset, Rounds: rounds, FocusDuration: focus, BreakDuration: rest,
		WarningLead: 30 * time.Second, Sounds: true, PawTicks: true, Notifications: true,
	}
}
