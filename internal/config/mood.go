package config

import (
	"fmt"
	"strings"

	"github.com/sboy99/pomi/internal/machine"
)

// Mood is a user-facing name for a machine preset.
type Mood string

// The moods a user can choose.
const (
	MoodKitten Mood = "kitten"
	MoodTiger  Mood = "tiger"
)

var moodAliases = map[string]Mood{
	"kitten":  MoodKitten,
	"short":   MoodKitten,
	"classic": MoodKitten,
	"tiger":   MoodTiger,
	"long":    MoodTiger,
	"deep":    MoodTiger,
}

// ParseMood resolves a mood name or alias, ignoring letter case.
func ParseMood(s string) (Mood, error) {
	if mood, ok := moodAliases[strings.ToLower(strings.TrimSpace(s))]; ok {
		return mood, nil
	}
	return "", fmt.Errorf("--mood %q: unknown mood; valid moods are %s (short, classic), %s (long, deep)", s, MoodKitten, MoodTiger)
}

// IsValid reports whether m is a known mood.
func (m Mood) IsValid() bool {
	return m == MoodKitten || m == MoodTiger
}

// Preset maps the mood to its machine preset.
func (m Mood) Preset() machine.Preset {
	if m == MoodTiger {
		return machine.PresetLong
	}
	return machine.PresetShort
}

// DisplayName maps a preset back to its mood name, or the preset name if it
// matches no mood.
func DisplayName(p machine.Preset) string {
	switch p.Name {
	case machine.PresetShort.Name:
		return string(MoodKitten)
	case machine.PresetLong.Name:
		return string(MoodTiger)
	}
	return p.Name
}
