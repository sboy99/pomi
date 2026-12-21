package cli_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/sboy99/pomi/internal/cli"
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
)

type fakeStarter struct {
	calls    int
	settings machine.Settings
	opts     config.Options
	ctx      context.Context
}

func (f *fakeStarter) Start(ctx context.Context, s machine.Settings, o config.Options) error {
	f.calls++
	f.ctx, f.settings, f.opts = ctx, s, o
	return nil
}

func run(t *testing.T, starter cli.Starter, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	root := cli.NewRoot("dev", starter, &fakeRemote{}, &fakeWatcher{}, noDaemon)
	var out, errOut bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&errOut)
	code = cli.Run(root, args)
	return out.String(), errOut.String(), code
}

func TestStartAndAliasesReachStarterWithDefaults(t *testing.T) {
	for _, name := range []string{"start", "purr", "go", "begin"} {
		t.Run(name, func(t *testing.T) {
			fake := &fakeStarter{}

			_, stderr, code := run(t, fake, name)

			if code != 0 || stderr != "" {
				t.Fatalf("code=%d stderr=%q", code, stderr)
			}
			if fake.calls != 1 {
				t.Fatalf("starter calls = %d, want 1", fake.calls)
			}
			if fake.settings != machine.DefaultSettings() {
				t.Errorf("settings = %+v, want defaults", fake.settings)
			}
			if fake.opts != (config.Options{}) {
				t.Errorf("options = %+v, want zero", fake.opts)
			}
		})
	}
}

func TestStartPassesCancellableContext(t *testing.T) {
	fake := &fakeStarter{}

	run(t, fake, "start")

	if fake.ctx == nil {
		t.Fatal("starter got no context")
	}
	if fake.ctx.Err() == nil {
		t.Error("context should be cancelled after the command returns")
	}
}

func TestStartPassesFlagValues(t *testing.T) {
	fake := &fakeStarter{}

	_, _, code := run(t, fake, "start", "--mood", "tiger", "--lives", "2", "--hush", "--no-notify")

	if code != 0 {
		t.Fatalf("code = %d", code)
	}
	if fake.settings.Lives != 2 || fake.settings.Preset != machine.PresetLong {
		t.Errorf("settings = %+v", fake.settings)
	}
	if !fake.opts.Hush || !fake.opts.NoNotify {
		t.Errorf("options = %+v", fake.opts)
	}
}

func TestBadFlagValuePrintsConfigErrorAndSkipsStarter(t *testing.T) {
	fake := &fakeStarter{}

	stdout, stderr, code := run(t, fake, "start", "--pomo", "banana")

	if code != 1 {
		t.Errorf("code = %d, want 1", code)
	}
	if fake.calls != 0 {
		t.Errorf("starter called %d times", fake.calls)
	}
	if !strings.HasPrefix(stderr, "Pomi: --pomo \"banana\"") || strings.Count(stderr, "\n") != 1 {
		t.Errorf("stderr = %q", stderr)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
}

func TestVersionFlagAndCommandPrintVersion(t *testing.T) {
	for _, args := range [][]string{{"--version"}, {"version"}} {
		stdout, _, code := run(t, &fakeStarter{}, args...)

		if code != 0 || stdout != "pomi version dev\n" {
			t.Errorf("%v: code=%d stdout=%q", args, code, stdout)
		}
	}
}

func TestNoArgsPrintsHelp(t *testing.T) {
	stdout, _, code := run(t, &fakeStarter{})

	if code != 0 || !strings.Contains(stdout, "Pomi, the cat who runs your Pomodoro") {
		t.Errorf("code=%d stdout=%q", code, stdout)
	}
}

func TestCommandMatchingIsForgiving(t *testing.T) {
	for _, args := range [][]string{{"PURR"}, {"--purr"}, {"Start"}, {"--GO"}, {"BEGIN", "--hush"}} {
		fake := &fakeStarter{}

		_, stderr, code := run(t, fake, args...)

		if code != 0 || fake.calls != 1 {
			t.Errorf("%v: code=%d calls=%d stderr=%q", args, code, fake.calls, stderr)
		}
	}
}

func TestUnknownLeadingFlagStillFails(t *testing.T) {
	_, _, code := run(t, &fakeStarter{}, "--bogus")

	if code == 0 {
		t.Error("code = 0, want non-zero")
	}
}

func TestTypoSuggestsClosestCommand(t *testing.T) {
	fake := &fakeStarter{}

	_, stderr, code := run(t, fake, "st"+"rat") // deliberate typo

	if code == 0 || fake.calls != 0 {
		t.Errorf("code=%d calls=%d", code, fake.calls)
	}
	if want := "Pomi: Did you mean pomi start?\n"; stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
}

func TestUnknownCommandWithoutSuggestion(t *testing.T) {
	_, stderr, code := run(t, &fakeStarter{}, "zzzzzzzz")

	if code == 0 || !strings.Contains(stderr, `unknown command "zzzzzzzz"`) {
		t.Errorf("code=%d stderr=%q", code, stderr)
	}
}

func TestCommandMatchingSkipsFlagValuesBeforeCommand(t *testing.T) {
	for _, args := range [][]string{
		{"--mood", "tiger", "START"},
		{"-m", "tiger", "PURR"},
		{"--mood=tiger", "START"},
		{"--focus", "20m", "--rest", "5m", "Go"},
		{"-l", "2", "BEGIN"},
	} {
		fake := &fakeStarter{}

		_, stderr, code := run(t, fake, args...)

		if code != 0 || fake.calls != 1 {
			t.Errorf("%v: code=%d calls=%d stderr=%q", args, code, fake.calls, stderr)
		}
	}
}
