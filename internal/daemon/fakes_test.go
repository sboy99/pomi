package daemon

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/bus"
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
)

var (
	runningState = machine.State{Status: machine.StatusRunning, Life: 1, Lives: 4}
	pausedState  = machine.State{Status: machine.StatusPaused, Life: 1, Lives: 4}
	doneState    = machine.State{Status: machine.StatusDone, Life: 4, Lives: 4}
)

// fakeSession is a scripted Session: it runs until finish is called.
type fakeSession struct {
	extra      []bus.Listener[machine.Event]
	panicOnRun bool
	silent     bool
	exitDelay  time.Duration
	pauseErr   error

	mu       sync.Mutex
	state    machine.State
	finished bool
	calls    []string
	release  chan struct{}
}

func newFakeSession(extra []bus.Listener[machine.Event]) *fakeSession {
	return &fakeSession{extra: extra, state: runningState, release: make(chan struct{})}
}

func (f *fakeSession) emit(kind machine.EventKind, st machine.State) {
	for _, l := range f.extra {
		l.OnEvent(machine.Event{Kind: kind, State: st})
	}
}

func (f *fakeSession) Run(ctx context.Context) error {
	if f.panicOnRun {
		panic("boom")
	}
	if f.silent {
		return nil
	}
	f.emit(machine.EventPhaseStarted, runningState)
	select {
	case <-f.release:
	case <-ctx.Done():
	}
	time.Sleep(f.exitDelay)
	f.mu.Lock()
	f.finished = true
	f.state = doneState
	f.mu.Unlock()
	f.emit(machine.EventSessionEnded, doneState)
	return nil
}

// finish ends the session as if the plan completed.
func (f *fakeSession) finish() { close(f.release) }

func (f *fakeSession) record(call string) {
	f.calls = append(f.calls, call)
}

func (f *fakeSession) command(name string, next machine.State, err error) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record(name)
	if err != nil {
		return err
	}
	f.state = next
	return nil
}

func (f *fakeSession) Pause() error  { return f.command("pause", pausedState, f.pauseErr) }
func (f *fakeSession) Resume() error { return f.command("resume", runningState, nil) }
func (f *fakeSession) Skip() error   { return f.command("skip", runningState, nil) }

func (f *fakeSession) Stop() (machine.State, error) {
	f.mu.Lock()
	f.record("stop")
	f.mu.Unlock()
	close(f.release)
	return doneState, nil
}

func (f *fakeSession) State() (machine.State, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.finished {
		return machine.State{}, machine.ErrNotRunning
	}
	return f.state, nil
}

func (f *fakeSession) called() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

// fakeFactory hands out fakeSessions and records how it was called.
type fakeFactory struct {
	mu         sync.Mutex
	sessions   []*fakeSession
	options    []config.Options
	settings   []machine.Settings
	extraCount []int
	err        error
	panicOnRun bool
	silent     bool
	exitDelay  time.Duration
}

func (ff *fakeFactory) New(settings machine.Settings, o config.Options, extra ...bus.Listener[machine.Event]) (Session, error) {
	ff.mu.Lock()
	defer ff.mu.Unlock()
	if ff.err != nil {
		return nil, ff.err
	}
	s := newFakeSession(extra)
	s.panicOnRun, s.silent, s.exitDelay = ff.panicOnRun, ff.silent, ff.exitDelay
	ff.sessions = append(ff.sessions, s)
	ff.options = append(ff.options, o)
	ff.settings = append(ff.settings, settings)
	ff.extraCount = append(ff.extraCount, len(extra))
	return s, nil
}

func (ff *fakeFactory) last(t *testing.T) *fakeSession {
	t.Helper()
	ff.mu.Lock()
	defer ff.mu.Unlock()
	if len(ff.sessions) == 0 {
		t.Fatal("no session was created")
	}
	return ff.sessions[len(ff.sessions)-1]
}

type fakeLogger struct{ events atomic.Int32 }

func (l *fakeLogger) OnEvent(machine.Event) { l.events.Add(1) }

type logSink struct {
	mu    sync.Mutex
	lines int
}

func (s *logSink) Logf(string, ...any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lines++
}

func (s *logSink) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lines
}

var errSomething = errors.New("something")

func eventually(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("condition not met in time")
}
