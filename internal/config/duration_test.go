package config_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/config"
)

func TestParseDurationAcceptsLenientForms(t *testing.T) {
	tests := []struct {
		in   string
		want time.Duration
	}{
		{"40m", 40 * time.Minute},
		{"1h30m", 90 * time.Minute},
		{"90s", 90 * time.Second},
		{"40", 40 * time.Minute},
		{" 25 ", 25 * time.Minute},
	}
	for _, tt := range tests {
		got, err := config.ParseDuration(tt.in)
		if err != nil {
			t.Errorf("ParseDuration(%q) error: %v", tt.in, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseDuration(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestParseDurationRejectsBadValues(t *testing.T) {
	for _, in := range []string{"", "0", "0m", "-5", "-5m", "abc", "4o", "1.5", "m", "99999999999999", "-99999999999999"} {
		_, err := config.ParseDuration(in)
		if err == nil {
			t.Errorf("ParseDuration(%q) succeeded, want error", in)
			continue
		}
		if !errors.Is(err, config.ErrBadDuration) {
			t.Errorf("ParseDuration(%q) error %v does not wrap ErrBadDuration", in, err)
		}
		if !strings.Contains(err.Error(), "not a length; try 40m") {
			t.Errorf("ParseDuration(%q) error = %q, want hint", in, err)
		}
	}
}
