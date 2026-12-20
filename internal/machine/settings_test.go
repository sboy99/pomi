package machine_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

func TestDefaultSettings(t *testing.T) {
	got := machine.DefaultSettings()

	if got.Preset != machine.PresetShort {
		t.Errorf("preset = %+v, want short", got.Preset)
	}
	if got.Lives != 4 || got.Warn != 30*time.Second || got.Ticks != 10*time.Second {
		t.Errorf("defaults = lives %d warn %v ticks %v", got.Lives, got.Warn, got.Ticks)
	}
	if err := got.Validate(); err != nil {
		t.Errorf("defaults invalid: %v", err)
	}
}

func TestPresets(t *testing.T) {
	cases := []struct {
		preset      machine.Preset
		name        string
		focus, rest time.Duration
	}{
		{machine.PresetShort, "short", 25 * time.Minute, 5 * time.Minute},
		{machine.PresetLong, "long", 50 * time.Minute, 10 * time.Minute},
	}
	for _, c := range cases {
		if c.preset.Name != c.name || c.preset.Focus != c.focus || c.preset.Break != c.rest {
			t.Errorf("preset %q = %+v", c.name, c.preset)
		}
	}
}

type validateCase struct {
	name   string
	mutate func(*machine.Settings)
	field  string // empty means valid
}

var validateCases = []validateCase{
	{"focus at 1m", func(s *machine.Settings) { s.Preset.Focus = time.Minute; s.Warn = 0; s.Ticks = 0 }, ""},
	{"focus under 1m", func(s *machine.Settings) { s.Preset.Focus = time.Minute - 1 }, "focus"},
	{"focus at 4h", func(s *machine.Settings) { s.Preset.Focus = 4 * time.Hour }, ""},
	{"focus over 4h", func(s *machine.Settings) { s.Preset.Focus = 4*time.Hour + 1 }, "focus"},
	{"break at 1m", func(s *machine.Settings) { s.Preset.Break = time.Minute }, ""},
	{"break under 1m", func(s *machine.Settings) { s.Preset.Break = time.Minute - 1 }, "break"},
	{"break at 4h", func(s *machine.Settings) { s.Preset.Break = 4 * time.Hour }, ""},
	{"break over 4h", func(s *machine.Settings) { s.Preset.Break = 4*time.Hour + 1 }, "break"},
	{"lives zero", func(s *machine.Settings) { s.Lives = 0 }, ""},
	{"lives negative", func(s *machine.Settings) { s.Lives = -1 }, "lives"},
	{"warn zero", func(s *machine.Settings) { s.Warn = 0 }, ""},
	{"warn negative", func(s *machine.Settings) { s.Warn = -time.Second }, "warn"},
	{"warn just under break", func(s *machine.Settings) { s.Warn = 5*time.Minute - 1 }, ""},
	{"warn equals break", func(s *machine.Settings) { s.Warn = 5 * time.Minute }, "warn"},
	{"warn equals focus", func(s *machine.Settings) { s.Preset.Break = 40 * time.Minute; s.Warn = 25 * time.Minute }, "warn"},
	{"ticks zero", func(s *machine.Settings) { s.Ticks = 0 }, ""},
	{"ticks negative", func(s *machine.Settings) { s.Ticks = -time.Second }, "ticks"},
	{"ticks equals focus", func(s *machine.Settings) { s.Ticks = 25 * time.Minute }, ""},
	{"ticks over focus", func(s *machine.Settings) { s.Ticks = 25*time.Minute + 1 }, "ticks"},
}

func TestValidate(t *testing.T) {
	for _, c := range validateCases {
		t.Run(c.name, func(t *testing.T) {
			s := machine.DefaultSettings()
			c.mutate(&s)

			err := s.Validate()

			if c.field == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if !errors.Is(err, machine.ErrInvalidSettings) {
				t.Fatalf("err = %v, want ErrInvalidSettings", err)
			}
			if !strings.Contains(err.Error(), c.field) {
				t.Fatalf("err %q does not name %q", err, c.field)
			}
		})
	}
}

func TestValidateReturnsFieldError(t *testing.T) {
	s := machine.DefaultSettings()
	s.Lives = -1
	err := s.Validate()
	var fe *machine.FieldError
	if !errors.As(err, &fe) || fe.Field != "lives" || fe.Msg == "" {
		t.Fatalf("err = %v, want FieldError for lives", err)
	}
	if !errors.Is(err, machine.ErrInvalidSettings) {
		t.Errorf("err = %v, want machine.ErrInvalidSettings", err)
	}
}
