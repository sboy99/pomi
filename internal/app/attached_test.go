package app

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
)

type fakeEnsurer struct {
	calls int
	err   error
}

func (f *fakeEnsurer) EnsureRunning() error { f.calls++; return f.err }

// scriptedDaemon answers start and status with fixed responses.
type scriptedDaemon struct {
	start  ipc.Response
	status ipc.Response
	// statusFn, when set, answers status requests instead of status.
	statusFn func() ipc.Response
	seen     chan ipc.Action
}

func (d *scriptedDaemon) Handle(_ context.Context, req ipc.Request) ipc.Response {
	d.seen <- req.Action
	if req.Action == ipc.ActionStart {
		return d.start
	}
	if d.statusFn != nil {
		return d.statusFn()
	}
	return d.status
}

func serveDaemon(t *testing.T, d *scriptedDaemon) *ipc.Client {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "pomi")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "s.sock")
	ln, err := ipc.Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- ipc.Serve(ctx, ln, d) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("Serve: %v", err)
		}
	})
	d.seen = make(chan ipc.Action, 8)
	return ipc.NewClient(path)
}

func runningState() *machine.State {
	return &machine.State{
		Status:    machine.StatusRunning,
		Phase:     machine.Phase{Kind: machine.PhaseFocus, Length: 25 * time.Minute, Life: 2},
		Remaining: 12*time.Minute + 34*time.Second,
		Life:      2,
		Lives:     4,
	}
}

func alreadyRunning() ipc.Response { return ipc.ErrorResponse(machine.ErrAlreadyRunning) }

func startAttached(t *testing.T, d *scriptedDaemon, ens *fakeEnsurer, opts config.Options) (string, error) {
	t.Helper()
	client := serveDaemon(t, d)
	out := &bytes.Buffer{}
	err := NewAttached(ens, client, out).Start(context.Background(), machine.DefaultSettings(), opts)
	return out.String(), err
}

func TestAttachedAlreadyRunningPrintsMessageAndStatusLine(t *testing.T) {
	d := &scriptedDaemon{start: alreadyRunning(), status: ipc.OKResponse(runningState())}

	out, err := startAttached(t, d, &fakeEnsurer{}, config.Options{})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	for _, want := range []string{"already purring", "Pomi is hunting. 13 minutes left, pomo 2 of 4."} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q missing %q", out, want)
		}
	}
}

func TestAttachedQuietPrintsBackgroundLineAndReturns(t *testing.T) {
	started := runningState()
	started.EndsAt = time.Date(2026, 1, 1, 14, 0, 0, 0, time.Local)
	d := &scriptedDaemon{start: ipc.OKResponse(started)}
	settings := machine.DefaultSettings()
	settings.Preset = config.MoodKitten.Preset()

	client := serveDaemon(t, d)
	buf := &bytes.Buffer{}
	err := NewAttached(&fakeEnsurer{}, client, buf).Start(context.Background(), settings, config.Options{Quiet: true})
	out := buf.String()

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	want := "Pomi is purring in the background (kitten, 4 lives, ends 15:05). Check on her with pomi peek, or bring her back with pomi watch.\n"
	if out != want {
		t.Errorf("output %q, want %q", out, want)
	}
}

func TestAttachedQuietWhenAlreadyRunningStillReportsAlreadyPurring(t *testing.T) {
	d := &scriptedDaemon{start: alreadyRunning(), status: ipc.OKResponse(runningState())}

	out, err := startAttached(t, d, &fakeEnsurer{}, config.Options{Quiet: true})

	if err != nil || !strings.Contains(out, "already purring") {
		t.Fatalf("out=%q err=%v", out, err)
	}
}

func TestAttachedEnsuresDaemonBeforeStarting(t *testing.T) {
	d := &scriptedDaemon{start: ipc.OKResponse(runningState())}
	ens := &fakeEnsurer{}

	_, _ = startAttached(t, d, ens, config.Options{Quiet: true})

	if ens.calls != 1 {
		t.Fatalf("EnsureRunning calls = %d, want 1", ens.calls)
	}
	if got := <-d.seen; got != ipc.ActionStart {
		t.Fatalf("first request = %q, want start", got)
	}
}

func TestAttachedSpawnFailureIsReturnedWithoutContactingDaemon(t *testing.T) {
	boom := errors.New("boom")
	d := &scriptedDaemon{start: ipc.OKResponse(runningState())}

	_, err := startAttached(t, d, &fakeEnsurer{err: boom}, config.Options{})

	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want wrapping boom", err)
	}
	if len(d.seen) != 0 {
		t.Fatalf("daemon was contacted %d times", len(d.seen))
	}
}

func TestAttachedOtherStartErrorIsReturned(t *testing.T) {
	d := &scriptedDaemon{start: ipc.ErrorResponse(machine.ErrInvalidSettings)}

	_, err := startAttached(t, d, &fakeEnsurer{}, config.Options{})

	if !errors.Is(err, machine.ErrInvalidSettings) {
		t.Fatalf("err = %v, want ErrInvalidSettings", err)
	}
}

func TestAttachedPausedStatusLineSaysPaused(t *testing.T) {
	st := runningState()
	st.Status = machine.StatusPaused
	d := &scriptedDaemon{start: alreadyRunning(), status: ipc.OKResponse(st)}

	out, _ := startAttached(t, d, &fakeEnsurer{}, config.Options{})

	if !strings.Contains(out, "loafing") {
		t.Errorf("output %q lacks paused", out)
	}
}

func TestAttachedStatusLineOmitsLifeTotalWhenUnbounded(t *testing.T) {
	st := runningState()
	st.Lives = 0
	d := &scriptedDaemon{start: alreadyRunning(), status: ipc.OKResponse(st)}

	out, _ := startAttached(t, d, &fakeEnsurer{}, config.Options{})

	if strings.Contains(out, "of ") || !strings.Contains(out, "pomo 2.") {
		t.Errorf("output %q", out)
	}
}
