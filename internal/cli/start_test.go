package cli

import (
	"strings"
	"testing"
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
