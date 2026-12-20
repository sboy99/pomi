package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/sboy99/pomi/internal/config"
)

func TestStartPrintsResolvedPlan(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{"defaults", []string{"purr"}, []string{"mood: kitten", "focus: 25m", "break: 5m", "rounds: 4"}},
		{"explicit lengths", []string{"purr", "--focus", "40m", "--break", "8m"},
			[]string{"mood: kitten", "focus: 40m", "break: 8m", "rounds: 4"}},
		{"tiger mood", []string{"start", "--mood", "tiger"}, []string{"mood: tiger", "focus: 50m", "break: 10m"}},
		{"mood is case-insensitive", []string{"start", "--mood", "TIGER"}, []string{"mood: tiger", "focus: 50m"}},
		{"explicit focus beats mood", []string{"start", "--mood", "tiger", "--pomo", "40m"},
			[]string{"mood: tiger", "focus: 40m", "break: 10m"}},
		{"synonym mood", []string{"start", "--mood", "deep"}, []string{"mood: tiger"}},
		{"pomo and doro", []string{"start", "--pomo", "30m", "--doro", "3m"}, []string{"focus: 30m", "break: 3m"}},
		{"work and rest", []string{"start", "--work", "30m", "--rest", "3m"}, []string{"focus: 30m", "break: 3m"}},
		{"lives", []string{"start", "--lives", "2"}, []string{"rounds: 2"}},
		{"rounds alias", []string{"start", "--rounds", "6"}, []string{"rounds: 6"}},
		{"lives zero", []string{"start", "--lives", "0"}, []string{"rounds: until stopped"}},
		{"compound duration", []string{"start", "--focus", "1h30m"}, []string{"focus: 1h30m"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := run(tt.args...)

			if got.code != 0 || got.stderr != "" {
				t.Fatalf("code=%d stderr=%q, want 0 and empty", got.code, got.stderr)
			}
			for _, want := range tt.want {
				if !strings.Contains(got.stdout, want+"\n") {
					t.Errorf("stdout %q missing line %q", got.stdout, want)
				}
			}
		})
	}
}

func TestStartPlanIsMarkedTemporaryAndStartsNothing(t *testing.T) {
	got := run("start")

	if !strings.Contains(got.stdout, "temporary") || !strings.Contains(got.stdout, "no timer started") {
		t.Errorf("stdout %q should say the plan is temporary and no timer started", got.stdout)
	}
}

func TestStartRejectsInvalidValuesNamingTheFlag(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{"bare focus", []string{"start", "--focus", "40"}, []string{"--pomo", "did you mean 40m?"}},
		{"bare break", []string{"start", "--break", "8"}, []string{"--doro", "did you mean 8m?"}},
		{"zero focus", []string{"start", "--pomo", "0s"}, []string{"--pomo", "more than 0"}},
		{"negative break", []string{"start", "--doro", "-1m"}, []string{"--doro", "more than 0"}},
		{"focus over 24h", []string{"start", "--pomo", "25h"}, []string{"--pomo", "24h"}},
		{"negative rounds", []string{"start", "--lives", "-1"}, []string{"--lives", "0 or more"}},
		{"unknown mood", []string{"start", "--mood", "lion"}, []string{"--mood", "kitten", "tiger"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := run(tt.args...)

			if got.code == 0 || got.stdout != "" {
				t.Fatalf("code=%d stdout=%q, want non-zero and empty stdout", got.code, got.stdout)
			}
			for _, want := range tt.want {
				if !strings.Contains(got.stderr, want) {
					t.Errorf("stderr %q missing %q", got.stderr, want)
				}
			}
		})
	}
}

func TestStartShowsCueAndOutputChoicesInPlan(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{"defaults", []string{"start"},
			[]string{"warning lead: 30s", "sounds: on", "paw ticks: on", "notifications: on", "quiet: off"}},
		{"whiskers", []string{"start", "--whiskers", "10s"}, []string{"warning lead: 10s"}},
		{"warn alias", []string{"start", "--warn", "1m"}, []string{"warning lead: 1m"}},
		{"whiskers zero is disabled", []string{"start", "--whiskers", "0"}, []string{"warning lead: disabled"}},
		{"lead longer than phase", []string{"start", "--focus", "5m", "--whiskers", "10m"}, []string{"focus: 5m", "warning lead: 10m"}},
		{"no paws", []string{"start", "--no-paws"}, []string{"paw ticks: off", "sounds: on"}},
		{"no ticks alias", []string{"start", "--no-ticks"}, []string{"paw ticks: off"}},
		{"hush", []string{"start", "--hush"}, []string{"sounds: off", "notifications: on"}},
		{"mute alias", []string{"start", "--mute"}, []string{"sounds: off", "notifications: on"}},
		{"silent alias", []string{"start", "--silent"}, []string{"sounds: off", "notifications: on"}},
		{"no notify", []string{"start", "--no-notify"}, []string{"notifications: off", "sounds: on"}},
		{"q", []string{"start", "-q"}, []string{"quiet: on"}},
		{"quiet", []string{"start", "--quiet"}, []string{"quiet: on"}},
		{"background", []string{"start", "--background"}, []string{"quiet: on"}},
		{"b", []string{"start", "-b"}, []string{"quiet: on"}},
		{"all together", []string{"purr", "--hush", "--no-paws", "--no-notify", "-q", "--warn", "0"},
			[]string{"warning lead: disabled", "sounds: off", "paw ticks: off", "notifications: off", "quiet: on"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := run(tt.args...)

			if got.code != 0 || got.stderr != "" {
				t.Fatalf("code=%d stderr=%q, want 0 and empty", got.code, got.stderr)
			}
			for _, want := range tt.want {
				if !strings.Contains(got.stdout, want+"\n") {
					t.Errorf("stdout %q missing line %q", got.stdout, want)
				}
			}
		})
	}
}

func TestStartRejectsInvalidWarningLeadNamingTheFlag(t *testing.T) {
	got := run("start", "--warn", "30")

	if got.code == 0 || got.stdout != "" {
		t.Fatalf("code=%d stdout=%q, want non-zero and empty stdout", got.code, got.stdout)
	}
	for _, want := range []string{"--whiskers", "did you mean 30s?"} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("stderr %q missing %q", got.stderr, want)
		}
	}
}

func TestStartRejectsAliasAndCanonicalFlagTogether(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{"focus and pomo", []string{"start", "--focus", "30m", "--pomo", "40m"}, []string{"--focus", "--pomo", "same setting"}},
		{"pomo then work", []string{"start", "--pomo", "40m", "--work", "30m"}, []string{"--pomo", "--work"}},
		{"break and doro", []string{"start", "--break", "3m", "--doro", "4m"}, []string{"--break", "--doro"}},
		{"rest and break", []string{"start", "--rest", "3m", "--break", "4m"}, []string{"--rest", "--break"}},
		{"lives and rounds", []string{"start", "--lives", "2", "--rounds", "3"}, []string{"--lives", "--rounds"}},
		{"whiskers and warn", []string{"start", "--whiskers", "5s", "--warn", "6s"}, []string{"--whiskers", "--warn"}},
		{"no-paws and no-ticks", []string{"start", "--no-paws", "--no-ticks"}, []string{"--no-paws", "--no-ticks"}},
		{"hush and mute", []string{"start", "--hush", "--mute"}, []string{"--hush", "--mute"}},
		{"hush and silent", []string{"start", "--hush", "--silent"}, []string{"--hush", "--silent"}},
		{"quiet and background", []string{"start", "--quiet", "--background"}, []string{"--quiet", "--background"}},
		{"quiet and q", []string{"start", "-q", "--quiet"}, []string{"-q", "--quiet"}},
		{"b and background", []string{"start", "-b", "--background"}, []string{"-b", "--background"}},
		{"combined shorthands", []string{"start", "-qb"}, []string{"-q", "-b"}},
		{"q and b", []string{"start", "-q", "-b"}, []string{"-q", "-b"}},
		{"alias given twice", []string{"start", "--focus", "30m", "--work", "40m"}, []string{"--focus", "--work"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := run(tt.args...)

			if got.code == 0 || got.stdout != "" {
				t.Fatalf("code=%d stdout=%q, want non-zero and empty stdout", got.code, got.stdout)
			}
			for _, want := range tt.want {
				if !strings.Contains(got.stderr, want) {
					t.Errorf("stderr %q missing %q", got.stderr, want)
				}
			}
		})
	}
}

func TestStartAcceptsRepeatedUseOfTheSameFlagName(t *testing.T) {
	got := run("start", "--focus", "30m", "--focus", "40m")

	if got.code != 0 || !strings.Contains(got.stdout, "focus: 40m\n") {
		t.Errorf("got %+v, want exit 0 and focus: 40m", got)
	}
}

func TestDescribeFieldErrorKeepsFieldErrorInChain(t *testing.T) {
	_, err := config.Resolve(config.Raw{Focus: "25h"})

	got := describeFieldError(err)

	var fieldErr *config.FieldError
	if !errors.As(got, &fieldErr) || fieldErr.Field != config.FieldFocus {
		t.Errorf("err = %v, want a wrapped *FieldError for focus", got)
	}
	if !strings.Contains(got.Error(), "--pomo") {
		t.Errorf("err = %q, want it to name --pomo", got)
	}
}
