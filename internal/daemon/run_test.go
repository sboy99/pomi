package daemon

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/clock"
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
)

// shortDir returns a temp dir short enough for a unix socket path.
func shortDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "pomi")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

func testOptions(t *testing.T) Options {
	t.Helper()
	dir := shortDir(t)
	return Options{
		SocketPath: filepath.Join(dir, "s.sock"),
		LockPath:   filepath.Join(dir, "s.lock"),
		LogPath:    filepath.Join(dir, "pomi.log"),
		Clock:      clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
	}
}

// running is a daemon whose Run is executing in a goroutine.
type running struct {
	d      *Daemon
	ff     *fakeFactory
	opts   Options
	client *ipc.Client
	cancel context.CancelFunc
	result chan error
}

func startRun(t *testing.T) *running {
	t.Helper()
	ff := &fakeFactory{}
	r := &running{d: New(ff.New, nil, nil), ff: ff, opts: testOptions(t), result: make(chan error, 1)}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	t.Cleanup(cancel)
	go func() { r.result <- r.d.Run(ctx, r.opts) }()
	r.client = ipc.NewClient(r.opts.SocketPath)
	eventually(t, func() bool { return r.client.Ping() == nil })
	return r
}

func (r *running) wantExit(t *testing.T) {
	t.Helper()
	select {
	case err := <-r.result:
		if err != nil {
			t.Fatalf("Run returned %v, want nil", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return")
	}
}

func (r *running) logText(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(r.opts.LogPath)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func (r *running) fake() *clock.Fake { return r.opts.Clock.(*clock.Fake) }

// advanceUntilExit moves the fake clock until Run returns.
func (r *running) advanceUntilExit(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		r.fake().Advance(IdleTimeout)
		select {
		case err := <-r.result:
			if err != nil {
				t.Fatalf("Run returned %v", err)
			}
			return
		case <-time.After(5 * time.Millisecond):
		}
	}
	t.Fatal("daemon did not exit on idle")
}

func TestRunServesUntilShutdown(t *testing.T) {
	r := startRun(t)
	if err := r.client.Shutdown(); err != nil {
		t.Fatal(err)
	}
	r.wantExit(t)
	log := r.logText(t)
	for _, want := range []string{"daemon started", "daemon stopped"} {
		if !strings.Contains(log, want) {
			t.Errorf("log lacks %q:\n%s", want, log)
		}
	}
}

func TestShutdownStopsTheRunningSession(t *testing.T) {
	r := startRun(t)
	if _, err := r.client.Start(machine.Settings{}, true, true); err != nil {
		t.Fatal(err)
	}
	if err := r.client.Shutdown(); err != nil {
		t.Fatal(err)
	}
	r.wantExit(t)
	if _, err := r.ff.last(t).State(); err == nil {
		t.Fatal("session still running after shutdown")
	}
}

func TestContextCancelStopsSessionAndExits(t *testing.T) {
	r := startRun(t)
	if _, err := r.client.Start(machine.Settings{}, true, true); err != nil {
		t.Fatal(err)
	}
	r.cancel()
	r.wantExit(t)
	if _, err := r.ff.last(t).State(); err == nil {
		t.Fatal("session still running after cancel")
	}
}

func TestSessionEventsReachTheLog(t *testing.T) {
	r := startRun(t)
	if _, err := r.client.Start(machine.Settings{}, true, true); err != nil {
		t.Fatal(err)
	}
	_ = r.client.Shutdown()
	r.wantExit(t)
	if !strings.Contains(r.logText(t), string(machine.EventPhaseStarted)) {
		t.Fatalf("log lacks session events:\n%s", r.logText(t))
	}
}

func TestSecondRunReturnsNilWithoutServing(t *testing.T) {
	first := startRun(t)
	opts := first.opts
	opts.SocketPath = filepath.Join(filepath.Dir(opts.SocketPath), "other.sock")
	opts.LogPath = filepath.Join(filepath.Dir(opts.LogPath), "other.log")

	if err := New(first.ff.New, nil, nil).Run(context.Background(), opts); err != nil {
		t.Fatalf("second Run = %v, want nil", err)
	}
	if _, err := os.Stat(opts.SocketPath); err == nil {
		t.Fatal("second Run created a socket")
	}
	if err := first.client.Ping(); err != nil {
		t.Fatalf("first daemon stopped answering: %v", err)
	}
}

func TestLockIsReleasedWhenRunReturns(t *testing.T) {
	r := startRun(t)
	_ = r.client.Shutdown()
	r.wantExit(t)
	r2 := &running{d: New(r.ff.New, nil, nil), opts: r.opts, result: make(chan error, 1)}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { r2.result <- r2.d.Run(ctx, r2.opts) }()
	eventually(t, func() bool { return ipc.NewClient(r2.opts.SocketPath).Ping() == nil })
	cancel()
	r2.wantExit(t)
}

func TestIdleDaemonExitsAfterTimeout(t *testing.T) {
	r := startRun(t)
	r.advanceUntilExit(t)
	if !strings.Contains(r.logText(t), "idle") {
		t.Fatalf("log does not mention idle exit:\n%s", r.logText(t))
	}
}

func TestIdleTimeoutIsMeasuredFromTheSessionEnd(t *testing.T) {
	r := startRun(t)
	if _, err := r.client.Start(machine.Settings{}, true, true); err != nil {
		t.Fatal(err)
	}
	r.fake().Advance(IdleTimeout)
	select {
	case err := <-r.result:
		t.Fatalf("daemon exited (%v) while a session was running", err)
	case <-time.After(50 * time.Millisecond):
	}
	r.ff.last(t).finish()
	eventually(t, func() bool {
		st, err := r.client.Status()
		return err == nil && st.Status == machine.StatusDone
	})
	r.advanceUntilExit(t)
}

func TestRunReportsLockPathError(t *testing.T) {
	opts := testOptions(t)
	opts.LockPath = filepath.Join(opts.LockPath, "no", "such", "dir")
	if err := New((&fakeFactory{}).New, nil, nil).Run(context.Background(), opts); err == nil {
		t.Fatal("Run succeeded with an unusable lock path")
	}
}

func TestRunReportsLogPathError(t *testing.T) {
	opts := testOptions(t)
	if err := os.WriteFile(opts.LogPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	opts.LogPath = filepath.Join(opts.LogPath, "sub", "pomi.log")
	if err := New((&fakeFactory{}).New, nil, nil).Run(context.Background(), opts); err == nil {
		t.Fatal("Run succeeded with an unusable log path")
	}
}

func TestRunLogsAndReturnsListenError(t *testing.T) {
	opts := testOptions(t)
	if err := os.WriteFile(opts.SocketPath, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := New((&fakeFactory{}).New, nil, nil).Run(context.Background(), opts); err == nil {
		t.Fatal("Run succeeded although the socket path is not a socket")
	}
	b, _ := os.ReadFile(opts.LogPath)
	if !strings.Contains(string(b), "error") {
		t.Fatalf("log lacks the error:\n%s", b)
	}
}

func TestShutdownWithoutRunStopsNothing(t *testing.T) {
	d, _, _ := newDaemon(&fakeFactory{})
	if r := handle(d, ipc.ActionShutdown); !r.OK {
		t.Fatalf("shutdown = %+v, want ok", r)
	}
	select {
	case <-d.shutdown:
	default:
		t.Fatal("shutdown was not signalled")
	}
}

func TestNewAppFactoryIsTheRealFactory(t *testing.T) {
	if NewAppFactory() == nil {
		t.Fatal("NewAppFactory returned nil")
	}
}

func TestAppSessionAdaptsTheRealSession(t *testing.T) {
	s, err := NewAppFactory()(machine.DefaultSettings(), config.Options{Hush: true, NoNotify: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.State(); !errors.Is(err, machine.ErrNotRunning) {
		t.Fatalf("State before Run = %v, want ErrNotRunning", err)
	}
	for name, op := range map[string]func() error{"pause": s.Pause, "resume": s.Resume, "skip": s.Skip} {
		if err := op(); err == nil {
			t.Errorf("%s on an unstarted session succeeded", name)
		}
	}
	if _, err := s.Stop(); err == nil {
		t.Error("stop on an unstarted session succeeded")
	}
}

func TestNewSpawnerBuildsFromPing(t *testing.T) {
	sp := NewSpawner(func() error { return nil }, "pomi")
	if sp.Ping == nil || sp.Start == nil || sp.Sleep == nil {
		t.Fatalf("spawner has nil hooks: %+v", sp)
	}
}
