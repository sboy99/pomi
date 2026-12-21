package cli_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sboy99/pomi/internal/cli"
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/ipc"
)

func noDaemon(context.Context, bool) error { return nil }

func runDaemon(t *testing.T, remote cli.Remote, daemonRun func(context.Context, bool) error, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	root := cli.NewRoot("pomi dev", &fakeStarter{}, remote, &fakeWatcher{}, daemonRun)
	var out, errOut bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&errOut)
	code = cli.Run(root, args)
	return out.String(), errOut.String(), code
}

func TestDaemonRunCallsInjectedFunction(t *testing.T) {
	called := false

	_, stderr, code := runDaemon(t, &fakeRemote{}, func(context.Context, bool) error { called = true; return nil }, "daemon", "run")

	if code != 0 || stderr != "" || !called {
		t.Fatalf("code=%d stderr=%q called=%v", code, stderr, called)
	}
}

func TestDaemonRunPropagatesError(t *testing.T) {
	_, stderr, code := runDaemon(t, &fakeRemote{}, func(context.Context, bool) error { return errors.New("boom") }, "daemon", "run")

	if code != 1 || stderr != "Pomi: boom\n" {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
}

func TestDaemonShutdownSaysGoodbye(t *testing.T) {
	remote := &fakeRemote{}

	stdout, _, code := runDaemon(t, remote, noDaemon, "daemon", "shutdown")

	if code != 0 || stdout != "Pomi has left the menu bar.\n" {
		t.Fatalf("code=%d stdout=%q", code, stdout)
	}
	if len(remote.calls) != 1 || remote.calls[0] != "shutdown" {
		t.Errorf("calls = %v", remote.calls)
	}
}

func TestDaemonShutdownWhenNotRunning(t *testing.T) {
	remote := &fakeRemote{shutdown: ipc.ErrDaemonNotRunning}

	_, stderr, code := runDaemon(t, remote, noDaemon, "daemon", "shutdown")

	if code != 1 || stderr != "Pomi isn't running. Start with pomi purr.\n" {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
}

func TestDaemonCommandIsHidden(t *testing.T) {
	stdout, _, _ := runDaemon(t, &fakeRemote{}, noDaemon, "--help")

	if strings.Contains(stdout, "daemon") {
		t.Errorf("help lists daemon:\n%s", stdout)
	}
}

func TestStartQuietAndForegroundFlags(t *testing.T) {
	cases := []struct {
		args []string
		want config.Options
	}{
		{[]string{"start", "-q"}, config.Options{Quiet: true}},
		{[]string{"start", "--quiet"}, config.Options{Quiet: true}},
		{[]string{"start", "-b"}, config.Options{Quiet: true}},
		{[]string{"start", "--background"}, config.Options{Quiet: true}},
		{[]string{"start", "--foreground"}, config.Options{Foreground: true}},
	}
	for _, c := range cases {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			fake := &fakeStarter{}

			_, stderr, code := run(t, fake, c.args...)

			if code != 0 || stderr != "" {
				t.Fatalf("code=%d stderr=%q", code, stderr)
			}
			if fake.opts != c.want {
				t.Errorf("opts = %+v, want %+v", fake.opts, c.want)
			}
		})
	}
}

func TestForegroundFlagIsHidden(t *testing.T) {
	stdout, _, _ := run(t, &fakeStarter{}, "start", "--help")

	if strings.Contains(stdout, "foreground") || !strings.Contains(stdout, "--quiet") {
		t.Errorf("help:\n%s", stdout)
	}
}

func TestDaemonRunNoMenubarFlag(t *testing.T) {
	cases := []struct {
		args []string
		want bool
	}{
		{[]string{"daemon", "run"}, false},
		{[]string{"daemon", "run", "--no-menubar"}, true},
	}
	for _, c := range cases {
		var got bool
		_, stderr, code := runDaemon(t, &fakeRemote{}, func(_ context.Context, noMenuBar bool) error { got = noMenuBar; return nil }, c.args...)
		if code != 0 || got != c.want {
			t.Errorf("%v: code=%d noMenuBar=%v stderr=%q", c.args, code, got, stderr)
		}
	}
}

func TestDaemonRunNoMenubarFlagIsHidden(t *testing.T) {
	stdout, _, _ := runDaemon(t, &fakeRemote{}, noDaemon, "daemon", "run", "--help")
	if strings.Contains(stdout, "no-menubar") {
		t.Errorf("help shows hidden flag:\n%s", stdout)
	}
}
