package config

import (
	"strings"
	"testing"

	"github.com/sboy99/pomi/internal/machine"
)

func TestParseMoodResolvesNamesAndAliasesCaseInsensitively(t *testing.T) {
	tests := []struct {
		input      string
		wantMood   Mood
		wantPreset machine.Preset
	}{
		{"kitten", MoodKitten, machine.PresetShort},
		{"Kitten", MoodKitten, machine.PresetShort},
		{"short", MoodKitten, machine.PresetShort},
		{"CLASSIC", MoodKitten, machine.PresetShort},
		{"tiger", MoodTiger, machine.PresetLong},
		{"TiGeR", MoodTiger, machine.PresetLong},
		{"long", MoodTiger, machine.PresetLong},
		{"Deep", MoodTiger, machine.PresetLong},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			mood, err := ParseMood(tt.input)
			if err != nil {
				t.Fatalf("ParseMood(%q) error: %v", tt.input, err)
			}
			if mood != tt.wantMood {
				t.Errorf("mood = %q, want %q", mood, tt.wantMood)
			}
			if !mood.IsValid() {
				t.Errorf("%q should be valid", mood)
			}
			if got := mood.Preset(); got != tt.wantPreset {
				t.Errorf("preset = %v, want %v", got, tt.wantPreset)
			}
		})
	}
}

func TestParseMoodRejectsUnknownNamingFlagAndListingValidMoods(t *testing.T) {
	_, err := ParseMood("lion")
	if err == nil {
		t.Fatal("expected error for unknown mood")
	}
	msg := err.Error()
	for _, want := range []string{`--mood "lion"`, "kitten", "tiger", "short", "classic", "long", "deep"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q missing %q", msg, want)
		}
	}
}

func TestParseMoodRejectsEmpty(t *testing.T) {
	if _, err := ParseMood(""); err == nil {
		t.Fatal("expected error for empty mood")
	}
}

func TestIsValidRejectsUnknownMood(t *testing.T) {
	if Mood("lion").IsValid() {
		t.Error("lion should not be valid")
	}
}

func TestDisplayNameMapsPresetBackToMood(t *testing.T) {
	tests := []struct {
		preset machine.Preset
		want   string
	}{
		{machine.PresetShort, "kitten"},
		{machine.PresetLong, "tiger"},
		{machine.Preset{Name: "custom"}, "custom"},
	}
	for _, tt := range tests {
		if got := DisplayName(tt.preset); got != tt.want {
			t.Errorf("DisplayName(%q) = %q, want %q", tt.preset.Name, got, tt.want)
		}
	}
}
