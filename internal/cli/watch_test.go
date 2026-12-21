package cli_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/sboy99/pomi/internal/cli"
	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
)

type fakeWatcher struct {
	calls int
	ctx   context.Context
	err   error
}

func (f *fakeWatcher) Watch(ctx context.Context) error {
	f.calls++
	f.ctx = ctx
	return f.err
}

func runWatch(t *testing.T, w *fakeWatcher, args ...string) (stderr string, code int) {
	t.Helper()
	root := cli.NewRoot("pomi dev", &fakeStarter{}, &fakeRemote{}, w, noDaemon)
	var out, errOut bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&errOut)
	code = cli.Run(root, args)
	return errOut.String(), code
}

func TestWatchAndAliasesReachWatcher(t *testing.T) {
	for _, name := range []string{"watch", "pet"} {
		t.Run(name, func(t *testing.T) {
			w := &fakeWatcher{}

			stderr, code := runWatch(t, w, name)

			if code != 0 || stderr != "" || w.calls != 1 {
				t.Fatalf("code=%d stderr=%q calls=%d", code, stderr, w.calls)
			}
			if w.ctx == nil {
				t.Error("Watch got a nil context")
			}
		})
	}
}

func TestWatchWhenNothingRunsSaysNotRunning(t *testing.T) {
	for name, err := range map[string]error{"idle": machine.ErrNotRunning, "no daemon": ipc.ErrDaemonNotRunning} {
		t.Run(name, func(t *testing.T) {
			stderr, code := runWatch(t, &fakeWatcher{err: err}, "watch")

			if code != 1 || stderr != "Pomi isn't running. Start with pomi purr.\n" {
				t.Errorf("code=%d stderr=%q", code, stderr)
			}
		})
	}
}
