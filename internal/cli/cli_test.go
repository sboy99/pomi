package cli

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

type result struct {
	stdout string
	stderr string
	code   int
}

func run(args ...string) result {
	var out, errOut bytes.Buffer
	code := 0
	if err := Execute(args, &out, &errOut, "1.2.3"); err != nil {
		// Mirror what main does with a returned error.
		fmt.Fprintf(&errOut, "pomi: %v\n", err)
		code = 1
	}
	return result{stdout: out.String(), stderr: errOut.String(), code: code}
}

func TestExecuteRoutesEveryNameAndAliasToItsCommand(t *testing.T) {
	routes := map[string][]string{
		"pause":  {"pause", "loaf", "hold"},
		"resume": {"resume", "wake", "continue", "unpause"},
		"skip":   {"skip", "hop", "next"},
		"status": {"status", "peek", "time", "left"},
		"stop":   {"stop", "quit", "end", "cancel"},
	}
	for plain, names := range routes {
		for _, name := range names {
			t.Run(name, func(t *testing.T) {
				got := run(name)

				if got.code != 0 || got.stderr != "" {
					t.Fatalf("code=%d stderr=%q, want 0 and empty", got.code, got.stderr)
				}
				if want := "pomi " + plain + ": not implemented yet\n"; got.stdout != want {
					t.Errorf("stdout = %q, want %q", got.stdout, want)
				}
			})
		}
	}
}

func TestExecuteRoutesStartNamesToPlan(t *testing.T) {
	for _, name := range []string{"start", "purr", "go", "begin"} {
		t.Run(name, func(t *testing.T) {
			got := run(name)

			if got.code != 0 || !strings.Contains(got.stdout, "Pomi plan") {
				t.Errorf("got %+v, want exit 0 and a plan", got)
			}
		})
	}
}

func TestExecuteForgivesCaseAndLeadingDashes(t *testing.T) {
	for _, arg := range []string{"PAUSE", "Pause", "--pause", "-pause", "--LOAF", "loaf"} {
		t.Run(arg, func(t *testing.T) {
			got := run(arg)

			if got.code != 0 || got.stdout != "pomi pause: not implemented yet\n" {
				t.Errorf("got %+v, want pause stub", got)
			}
		})
	}
}

func TestExecuteKeepsRootFlagsAsFlags(t *testing.T) {
	tests := []struct {
		args       []string
		wantStdout string
	}{
		{[]string{"--version"}, "pomi 1.2.3\n"},
		{[]string{"--help"}, "Pomi"},
		{[]string{"-h"}, "Pomi"},
		{[]string{"-H"}, "Pomi"},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			got := run(tt.args...)

			if got.code != 0 || !strings.Contains(got.stdout, tt.wantStdout) {
				t.Errorf("got %+v, want stdout containing %q", got, tt.wantStdout)
			}
		})
	}
}

func TestExecuteVersionCommandPrintsVersion(t *testing.T) {
	got := run("version")

	if got.code != 0 || got.stdout != "pomi 1.2.3\n" {
		t.Errorf("got %+v, want pomi 1.2.3", got)
	}
}

func TestExecuteLeavesLaterArgumentsUntouched(t *testing.T) {
	for _, args := range [][]string{
		{"start", "--mood", "TIGER"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			got := run(args...)

			if got.code != 0 || got.stderr != "" {
				t.Errorf("got %+v, want clean exit", got)
			}
		})
	}
}

func TestExecuteHintsPlainNameForTypos(t *testing.T) {
	tests := map[string]string{
		"pausee": "pause",
		"PUSE":   "pause",
		"loff":   "pause", // typo of the cat alias still names the plain command
		"strat":  "start",
		"stauts": "status",
		"purrr":  "start",
	}
	for arg, plain := range tests {
		t.Run(arg, func(t *testing.T) {
			got := run(arg)

			if got.code == 0 || got.stdout != "" {
				t.Errorf("code=%d stdout=%q, want non-zero and empty stdout", got.code, got.stdout)
			}
			if want := "Did you mean pomi " + plain + "?\n"; !strings.Contains(got.stderr, want) {
				t.Errorf("stderr = %q, want it to contain %q", got.stderr, want)
			}
		})
	}
}

func TestExecuteGivesNoHintForDistantInput(t *testing.T) {
	got := run("xylophone")

	if got.code == 0 {
		t.Error("code = 0, want non-zero")
	}
	if strings.Contains(got.stderr, "Did you mean") {
		t.Errorf("stderr = %q, want no hint", got.stderr)
	}
	if !strings.Contains(got.stderr, "xylophone") {
		t.Errorf("stderr = %q, want it to name the unknown command", got.stderr)
	}
}

func TestExecuteWithoutArgumentsPrintsHelpAndStartsNothing(t *testing.T) {
	got := run()

	if got.code != 0 || got.stderr != "" {
		t.Fatalf("got %+v, want clean exit", got)
	}
	if !strings.Contains(got.stdout, "Usage") || strings.Contains(got.stdout, "not implemented") {
		t.Errorf("stdout = %q, want help only", got.stdout)
	}
}

func TestExecuteHelpListsCatAndPlainNamesSideBySide(t *testing.T) {
	got := run("help")

	if got.code != 0 {
		t.Fatalf("code = %d, want 0", got.code)
	}
	for _, line := range []string{
		"purr  start",
		"loaf  pause",
		"wake  resume",
		"hop   skip",
		"peek  status",
	} {
		if !strings.Contains(got.stdout, line) {
			t.Errorf("help missing %q in:\n%s", line, got.stdout)
		}
	}
}

func TestExecuteRejectsUnknownFlagsAndExtraArgsOnNonStartCommands(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"pause", "--bogus"}, "unknown flag: --bogus"},
		{[]string{"status", "--FOCUS", "--40M"}, "unknown flag"},
		{[]string{"stop", "-x"}, "unknown shorthand flag"},
		{[]string{"pause", "LOAF"}, "unknown command"},
		{[]string{"skip", "extra"}, "unknown command"},
		{[]string{"version", "--bogus"}, "unknown flag: --bogus"},
		{[]string{"version", "extra"}, "unknown command"},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			got := run(tt.args...)

			if got.code == 0 || got.stdout != "" {
				t.Fatalf("code=%d stdout=%q, want non-zero and empty stdout", got.code, got.stdout)
			}
			if !strings.Contains(got.stderr, tt.want) {
				t.Errorf("stderr = %q, want it to contain %q", got.stderr, tt.want)
			}
		})
	}
}

func TestExecuteGivesNoHintForShortFlagLikeInput(t *testing.T) {
	for _, arg := range []string{"-Q", "--q", "-x"} {
		t.Run(arg, func(t *testing.T) {
			got := run(arg)

			if got.code == 0 || !strings.Contains(got.stderr, "unknown command") {
				t.Errorf("got %+v, want non-zero and an unknown command error", got)
			}
			if strings.Contains(got.stderr, "Did you mean") {
				t.Errorf("stderr = %q, want no hint", got.stderr)
			}
		})
	}
}
