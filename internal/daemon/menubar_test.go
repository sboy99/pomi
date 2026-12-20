package daemon

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
	"github.com/sboy99/pomi/internal/menubar"
)

// fakeMenuBar stands in for the real menu bar: Run blocks until Close, or
// fails at once when runErr is set.
type fakeMenuBar struct {
	runErr error

	mu      sync.Mutex
	events  []machine.Event
	closed  chan struct{}
	started chan struct{}
	once    sync.Once
}

func newFakeMenuBar(runErr error) *fakeMenuBar {
	return &fakeMenuBar{runErr: runErr, closed: make(chan struct{}), started: make(chan struct{})}
}

func (f *fakeMenuBar) OnEvent(e machine.Event) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, e)
}

func (f *fakeMenuBar) Run() error {
	close(f.started)
	if f.runErr != nil {
		return f.runErr
	}
	<-f.closed
	return nil
}

func (f *fakeMenuBar) Close() { f.once.Do(func() { close(f.closed) }) }

func (f *fakeMenuBar) seen() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.events)
}

// startWithMenu starts a daemon whose menu bar is bar and returns the
// Controller the daemon handed to it.
func startWithMenu(t *testing.T, bar *fakeMenuBar) (*running, menubar.Controller) {
	t.Helper()
	ff := &fakeFactory{}
	opts := testOptions(t)
	lg, logPath := openTestLogger(t, opts)
	got := make(chan menubar.Controller, 1)
	opts.MenuBar = func(c menubar.Controller) MenuBar {
		got <- c
		return bar
	}
	r := &running{d: New(ff.New, lg, lg.Diagnostics(opts.Clock)), ff: ff, opts: opts, logPath: logPath, result: make(chan error, 1)}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	t.Cleanup(cancel)
	go func() { r.result <- r.d.Run(ctx, r.opts) }()
	r.client = ipc.NewClient(opts.SocketPath)
	eventually(t, func() bool { return r.client.Ping() == nil })
	return r, <-got
}

func TestMenuControllerStartLaunchesDefaultSession(t *testing.T) {
	bar := newFakeMenuBar(nil)
	r, c := startWithMenu(t, bar)

	if err := c.Start(); err != nil {
		t.Fatal(err)
	}

	r.ff.last(t)
	if st, err := r.client.Status(); err != nil || st.Status != machine.StatusRunning {
		t.Fatalf("status = %+v, %v; want running", st, err)
	}
}

func TestMenuControllerStartWhileRunningFails(t *testing.T) {
	r, c := startWithMenu(t, newFakeMenuBar(nil))
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	_ = r

	if err := c.Start(); !errors.Is(err, machine.ErrAlreadyRunning) {
		t.Fatalf("second Start = %v, want already running", err)
	}
}

func TestMenuControllerPauseResumeSkipReachSession(t *testing.T) {
	r, c := startWithMenu(t, newFakeMenuBar(nil))
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}

	for _, op := range []func() error{c.Pause, c.Resume, c.Skip} {
		if err := op(); err != nil {
			t.Fatal(err)
		}
	}

	if got := r.ff.last(t).called(); !slices.Equal(got, []string{"pause", "resume", "skip"}) {
		t.Fatalf("session calls = %v", got)
	}
}

func TestMenuControllerControlsFailWithoutSession(t *testing.T) {
	_, c := startWithMenu(t, newFakeMenuBar(nil))

	for name, op := range map[string]func() error{"pause": c.Pause, "resume": c.Resume, "skip": c.Skip} {
		if err := op(); !errors.Is(err, machine.ErrNotRunning) {
			t.Errorf("%s = %v, want not running", name, err)
		}
	}
}

func TestMenuBarListensToSessionEvents(t *testing.T) {
	bar := newFakeMenuBar(nil)
	_, c := startWithMenu(t, bar)

	if err := c.Start(); err != nil {
		t.Fatal(err)
	}

	eventually(t, func() bool { return bar.seen() > 0 })
}

func TestMenuQuitStopsSessionAndEndsDaemon(t *testing.T) {
	bar := newFakeMenuBar(nil)
	r, c := startWithMenu(t, bar)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}

	c.Quit()

	r.wantExit(t)
	if _, err := r.ff.last(t).State(); err == nil {
		t.Fatal("session still running after quit")
	}
	select {
	case <-bar.closed:
	default:
		t.Fatal("menu bar not closed")
	}
}

func TestShutdownClosesMenuBar(t *testing.T) {
	bar := newFakeMenuBar(nil)
	r, _ := startWithMenu(t, bar)

	_ = r.client.Shutdown()

	r.wantExit(t)
}

func TestIdleExitIsOffWhileMenuBarRuns(t *testing.T) {
	bar := newFakeMenuBar(nil)
	r, _ := startWithMenu(t, bar)
	<-bar.started

	for range 5 {
		r.fake().Advance(IdleTimeout)
		time.Sleep(5 * time.Millisecond)
	}

	select {
	case err := <-r.result:
		t.Fatalf("daemon exited while menu bar ran: %v", err)
	default:
	}
}

func TestMenuBarStartFailureIsLoggedAndIdleExitReturns(t *testing.T) {
	bar := newFakeMenuBar(errSomething)
	r, _ := startWithMenu(t, bar)

	eventually(t, func() bool { return strings.Contains(r.logText(t), "menu bar") })
	if err := r.client.Ping(); err != nil {
		t.Fatalf("daemon stopped answering: %v", err)
	}
	r.advanceUntilExit(t)
}
