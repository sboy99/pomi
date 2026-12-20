package machine

import (
	"fmt"
	"time"
)

const (
	minPhaseLength = time.Minute
	maxPhaseLength = 4 * time.Hour
)

// Preset is a named pair of focus and break lengths.
type Preset struct {
	Name  string
	Focus time.Duration
	Break time.Duration
}

var (
	// PresetShort is the kitten rhythm: 25 minutes focus, 5 minutes break.
	PresetShort = Preset{Name: "short", Focus: 25 * time.Minute, Break: 5 * time.Minute}
	// PresetLong is the tiger rhythm: 50 minutes focus, 10 minutes break.
	PresetLong = Preset{Name: "long", Focus: 50 * time.Minute, Break: 10 * time.Minute}
)

// Settings configures a session.
type Settings struct {
	// Preset gives the focus and break lengths.
	Preset Preset
	// Lives is the number of focus/break rounds; 0 means until stopped.
	Lives int
	// Warn is how long before a phase ends the warning cue fires; 0 turns it off.
	Warn time.Duration
	// Ticks is how long the per-second ticks run from focus start; 0 turns them off.
	Ticks time.Duration
}

// DefaultSettings returns the short preset, 4 lives, 30s warn and 10s ticks.
func DefaultSettings() Settings {
	return Settings{Preset: PresetShort, Lives: 4, Warn: 30 * time.Second, Ticks: 10 * time.Second}
}

// Validate returns an error wrapping ErrInvalidSettings that names the offending field.
func (s Settings) Validate() error {
	if err := checkLength("focus", s.Preset.Focus); err != nil {
		return err
	}
	if err := checkLength("break", s.Preset.Break); err != nil {
		return err
	}
	if s.Lives < 0 {
		return invalid("lives", "must not be negative, got %d", s.Lives)
	}
	if s.Warn < 0 || (s.Warn > 0 && s.Warn >= min(s.Preset.Focus, s.Preset.Break)) {
		return invalid("warn", "must be non-negative and shorter than focus and break, got %v", s.Warn)
	}
	if s.Ticks < 0 || s.Ticks > s.Preset.Focus {
		return invalid("ticks", "must be non-negative and no longer than focus, got %v", s.Ticks)
	}
	return nil
}

func checkLength(field string, d time.Duration) error {
	if d < minPhaseLength || d > maxPhaseLength {
		return invalid(field, "must be between %v and %v, got %v", minPhaseLength, maxPhaseLength, d)
	}
	return nil
}

func invalid(field, format string, args ...any) error {
	return &FieldError{Field: field, Msg: fmt.Sprintf(format, args...)}
}

// FieldError reports which settings field failed validation and why. It
// unwraps to ErrInvalidSettings.
type FieldError struct {
	Field string
	Msg   string
}

func (e *FieldError) Error() string {
	return fmt.Sprintf("%v: %s %s", ErrInvalidSettings, e.Field, e.Msg)
}

// Unwrap lets errors.Is match ErrInvalidSettings.
func (e *FieldError) Unwrap() error { return ErrInvalidSettings }
