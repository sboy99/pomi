package cli_test

import (
	"strings"
	"testing"
)

func TestFlagAliasesReachSameSettingAsCanonical(t *testing.T) {
	cases := []struct{ canonical, alias, value string }{
		{"--pomo", "--focus", "30m"},
		{"--pomo", "--work", "30m"},
		{"--doro", "--break", "7m"},
		{"--doro", "--rest", "7m"},
		{"--lives", "--rounds", "2"},
		{"--whiskers", "--warn", "10s"},
		{"--no-paws", "--no-ticks", ""},
		{"--hush", "--mute", ""},
		{"--hush", "--silent", ""},
	}
	for _, c := range cases {
		t.Run(c.alias, func(t *testing.T) {
			want, got := &fakeStarter{}, &fakeStarter{}

			run(t, want, withValue("start", c.canonical, c.value)...)
			_, stderr, code := run(t, got, withValue("start", c.alias, c.value)...)

			if code != 0 || stderr != "" {
				t.Fatalf("code=%d stderr=%q", code, stderr)
			}
			if got.calls != 1 || got.settings != want.settings || got.opts != want.opts {
				t.Errorf("alias got %+v %+v, canonical %+v %+v", got.settings, got.opts, want.settings, want.opts)
			}
		})
	}
}

func withValue(cmd, flag, value string) []string {
	if value == "" {
		return []string{cmd, flag}
	}
	return []string{cmd, flag + "=" + value}
}

func TestHelpListsEachFlagOnceAndNamesAliasesInUsage(t *testing.T) {
	stdout, _, code := run(t, &fakeStarter{}, "start", "--help")

	if code != 0 {
		t.Fatalf("code = %d", code)
	}
	for _, c := range []struct{ flag, alias string }{
		{"--pomo", "--focus, --work"},
		{"--doro", "--break, --rest"},
		{"--lives", "--rounds"},
		{"--whiskers", "--warn"},
		{"--no-paws", "--no-ticks"},
		{"--hush", "--mute, --silent"},
	} {
		if n := strings.Count(stdout, c.flag+" "); n != 1 {
			t.Errorf("%s listed %d times", c.flag, n)
		}
		if !strings.Contains(stdout, "also "+c.alias) {
			t.Errorf("usage for %s missing %q\n%s", c.flag, "also "+c.alias, stdout)
		}
		for _, a := range strings.Split(c.alias, ", ") {
			if strings.Contains(stdout, a+" ") && !strings.Contains(stdout, "also "+c.alias) {
				t.Errorf("alias %s listed as own flag", a)
			}
		}
	}
	for _, hidden := range []string{"--focus ", "--work ", "--rest ", "--rounds ", "--warn ", "--mute ", "--silent ", "--no-ticks "} {
		if strings.Contains(stdout, hidden) {
			t.Errorf("alias %q appears as its own help entry", hidden)
		}
	}
}
