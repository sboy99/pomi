package config

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestResolveCueAndOutputSettings(t *testing.T) {
	tests := []struct {
		name string
		raw  Raw
		want Settings
	}{
		{"defaults", Raw{}, Settings{WarningLead: 30 * time.Second, Sounds: true, PawTicks: true, Notifications: true}},
		{"custom lead", Raw{WarningLead: "10s"}, Settings{WarningLead: 10 * time.Second, Sounds: true, PawTicks: true, Notifications: true}},
		{"zero lead disables", Raw{WarningLead: "0"}, Settings{WarningLead: 0, Sounds: true, PawTicks: true, Notifications: true}},
		{"zero with unit disables", Raw{WarningLead: "0s"}, Settings{WarningLead: 0, Sounds: true, PawTicks: true, Notifications: true}},
		{"lead longer than phase", Raw{WarningLead: "10m"}, Settings{WarningLead: 10 * time.Minute, Sounds: true, PawTicks: true, Notifications: true}},
		{"no paws", Raw{NoTicks: true}, Settings{WarningLead: 30 * time.Second, Sounds: true, PawTicks: false, Notifications: true}},
		{"hush keeps notifications", Raw{Mute: true}, Settings{WarningLead: 30 * time.Second, Sounds: false, PawTicks: true, Notifications: true}},
		{"no notify keeps sounds", Raw{NoNotify: true}, Settings{WarningLead: 30 * time.Second, Sounds: true, PawTicks: true, Notifications: false}},
		{"quiet", Raw{Quiet: true}, Settings{WarningLead: 30 * time.Second, Sounds: true, PawTicks: true, Notifications: true, Quiet: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Resolve(tt.raw)

			if err != nil {
				t.Fatalf("Resolve(%+v) error = %v", tt.raw, err)
			}
			got.Preset, got.Rounds, got.FocusDuration, got.BreakDuration = "", 0, 0, 0
			if got != tt.want {
				t.Errorf("Resolve(%+v) = %+v, want %+v", tt.raw, got, tt.want)
			}
		})
	}
}

func TestResolveRejectsInvalidWarningLead(t *testing.T) {
	tests := []struct {
		name     string
		lead     string
		wantText string
	}{
		{"bare number", "30", "did you mean 30s?"},
		{"malformed", "soon", `"soon"`},
		{"negative", "-5s", "0 or more"},
		{"over 24h", "25h", "24h"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Resolve(Raw{WarningLead: tt.lead})

			var fieldErr *FieldError
			if !errors.As(err, &fieldErr) || fieldErr.Field != FieldWarningLead {
				t.Fatalf("error = %v, want *FieldError for warning lead", err)
			}
			if !strings.Contains(fieldErr.Error(), tt.wantText) {
				t.Errorf("error %q does not contain %q", fieldErr.Error(), tt.wantText)
			}
		})
	}
}
