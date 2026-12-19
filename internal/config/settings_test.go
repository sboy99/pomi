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
	want := Settings{Preset: PresetShort, Rounds: 4, FocusDuration: 25 * time.Minute, BreakDuration: 5 * time.Minute}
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
		{"tiger", Raw{Mood: "tiger"}, Settings{PresetLong, 4, 50 * minute, 10 * minute}},
		{"kitten", Raw{Mood: "kitten"}, Settings{PresetShort, 4, 25 * minute, 5 * minute}},
		{"short synonym", Raw{Mood: "short"}, Settings{PresetShort, 4, 25 * minute, 5 * minute}},
		{"classic synonym", Raw{Mood: "classic"}, Settings{PresetShort, 4, 25 * minute, 5 * minute}},
		{"long synonym", Raw{Mood: "long"}, Settings{PresetLong, 4, 50 * minute, 10 * minute}},
		{"deep synonym", Raw{Mood: "deep"}, Settings{PresetLong, 4, 50 * minute, 10 * minute}},
		{"mood is case-insensitive", Raw{Mood: "TiGeR"}, Settings{PresetLong, 4, 50 * minute, 10 * minute}},
		{"explicit focus beats mood", Raw{Mood: "tiger", Focus: "40m"}, Settings{PresetLong, 4, 40 * minute, 10 * minute}},
		{"explicit break beats mood", Raw{Mood: "tiger", Break: "8m"}, Settings{PresetLong, 4, 50 * minute, 8 * minute}},
		{"focus and break without mood", Raw{Focus: "40m", Break: "8m"}, Settings{PresetShort, 4, 40 * minute, 8 * minute}},
		{"compound duration", Raw{Focus: "1h30m"}, Settings{PresetShort, 4, 90 * minute, 5 * minute}},
		{"rounds", Raw{Rounds: "7"}, Settings{PresetShort, 7, 25 * minute, 5 * minute}},
		{"rounds zero means until stopped", Raw{Rounds: "0"}, Settings{PresetShort, 0, 25 * minute, 5 * minute}},
		{"exactly 24h is allowed", Raw{Focus: "24h"}, Settings{PresetShort, 4, 24 * time.Hour, 5 * minute}},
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
		{"unknown mood lists choices", Raw{Mood: "lion"}, FieldMood, "kitten, short, classic, tiger, long, deep"},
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
