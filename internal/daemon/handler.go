package daemon

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/sboy99/pomi/internal/bus"
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
)

// finishWait bounds how long a reply waits for a just-ended run to settle.
const finishWait = time.Second

// run is one session and the goroutine driving it.
type run struct {
	session  Session
	recorder *recorder
	done     chan struct{}
	// cancel ends the session's Run context.
	cancel context.CancelFunc
	ctx    context.Context
	// failure is set before done closes when the run panicked.
	failure error
}

// Daemon implements ipc.Handler over at most one active session. A finished
// session's last state is kept until the next start.
type Daemon struct {
	factory SessionFactory
	logger  bus.Listener[machine.Event]
	log     EventLogger

	mu      sync.Mutex
	current *run
	last    *machine.State
	// menu, when set, listens to every session and keeps the daemon alive.
	menu MenuBar
	// sound and notifications are the run-time switches every session reads;
	// the menu flips them and they last until the daemon exits.
	sound         *config.AtomicSwitch
	notifications *config.AtomicSwitch
	// open opens a URL in the default browser.
	open func(url string) error

	// shutdown closes when a shutdown request arrives.
	shutdown     chan struct{}
	shutdownOnce sync.Once
	// activity is nudged whenever a session starts or ends.
	activity chan struct{}
}

var _ ipc.Handler = (*Daemon)(nil)

// New returns a Daemon. logger, if non-nil, listens to every session's events;
// log, if non-nil, receives diagnostic lines.
func New(factory SessionFactory, logger bus.Listener[machine.Event], log EventLogger) *Daemon {
	return &Daemon{
		factory:  factory,
		logger:   logger,
		log:      log,
		shutdown: make(chan struct{}),
		activity: make(chan struct{}, 1),

		sound:         config.NewSwitch(true),
		notifications: config.NewSwitch(true),
		open:          openInBrowser,
	}
}

// Handle implements ipc.Handler.
func (d *Daemon) Handle(ctx context.Context, req ipc.Request) ipc.Response {
	switch req.Action {
	case ipc.ActionPing:
		return ipc.OKResponse(nil)
	case ipc.ActionStart:
		return d.start(ctx, req)
	case ipc.ActionPause:
		return d.control(func(s Session) error { return s.Pause() })
	case ipc.ActionResume:
		return d.control(func(s Session) error { return s.Resume() })
	case ipc.ActionSkip:
		return d.control(func(s Session) error { return s.Skip() })
	case ipc.ActionStop:
		return d.stop()
	case ipc.ActionStatus:
		return d.status()
	case ipc.ActionShutdown:
		return d.requestShutdown()
	}
	return ipc.ErrorResponse(&ipc.Error{Code: ipc.CodeInvalid, Message: fmt.Sprintf("unsupported action %q", req.Action)})
}

func (d *Daemon) logf(format string, args ...any) {
	if d.log != nil {
		d.log.Logf(format, args...)
	}
}

func (d *Daemon) start(ctx context.Context, req ipc.Request) ipc.Response {
	if req.Settings == nil {
		return ipc.ErrorResponse(&ipc.Error{Code: ipc.CodeInvalid, Message: "start request has no settings"})
	}
	r, resp, ok := d.launch(*req.Settings, config.Options{Hush: req.Hush, NoNotify: req.NoNotify})
	if !ok {
		return resp
	}
	select {
	case <-r.recorder.started:
	case <-r.done:
		if r.failure != nil {
			return ipc.ErrorResponse(r.failure)
		}
		st := d.lastState()
		return ipc.OKResponse(&st)
	case <-ctx.Done():
		return ipc.ErrorResponse(ctx.Err())
	}
	st, _ := r.recorder.snapshot()
	return ipc.OKResponse(&st)
}

// launch creates and starts a session unless one is active. When ok is false,
// resp is the reply to send.
func (d *Daemon) launch(settings machine.Settings, options config.Options) (r *run, resp ipc.Response, ok bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.current != nil {
		return nil, d.alreadyRunning(d.current), false
	}
	options.Sound, options.Notifications = d.sound, d.notifications
	rec := newRecorder()
	extra := []bus.Listener[machine.Event]{rec}
	if d.logger != nil {
		extra = append(extra, d.logger)
	}
	if d.menu != nil {
		extra = append(extra, d.menu)
	}
	session, err := d.factory(settings, options, extra...)
	if err != nil {
		return nil, ipc.ErrorResponse(err), false
	}
	runCtx, cancel := context.WithCancel(context.Background())
	r = &run{session: session, recorder: rec, done: make(chan struct{}), cancel: cancel, ctx: runCtx}
	d.current = r
	d.touch()
	go d.drive(r)
	return r, ipc.Response{}, true
}

// alreadyRunning builds the already_running reply, which carries the state.
func (d *Daemon) alreadyRunning(r *run) ipc.Response {
	resp := ipc.ErrorResponse(machine.ErrAlreadyRunning)
	if st, err := d.stateOf(r); err == nil {
		resp.State = &st
	}
	return resp
}

// drive runs the session to its end, recovering a panic, then records it as finished.
func (d *Daemon) drive(r *run) {
	defer d.finish(r)
	defer func() {
		if p := recover(); p != nil {
			r.failure = fmt.Errorf("session panicked: %v", p)
			d.logf("%v", r.failure)
		}
	}()
	if err := r.session.Run(r.ctx); err != nil {
		d.logf("session ended with error: %v", err)
	}
}

func (d *Daemon) finish(r *run) {
	final := r.recorder.final()
	d.mu.Lock()
	d.last = &final
	d.current = nil
	d.mu.Unlock()
	r.cancel()
	close(r.done)
	d.touch()
}

func (d *Daemon) active() *run {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.current
}

func (d *Daemon) lastState() machine.State {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.last == nil {
		return machine.State{Status: machine.StatusIdle}
	}
	return *d.last
}

// stateOf returns r's current state; if r just ended it returns its final state.
func (d *Daemon) stateOf(r *run) (machine.State, error) {
	st, err := r.session.State()
	if !errors.Is(err, machine.ErrNotRunning) {
		return st, err
	}
	select {
	case <-r.done:
		return d.lastState(), nil
	case <-time.After(finishWait):
		return machine.State{}, err
	}
}

// withActive runs fn on the active run, or replies not_running when idle.
func (d *Daemon) withActive(fn func(*run) ipc.Response) ipc.Response {
	r := d.active()
	if r == nil {
		return ipc.ErrorResponse(machine.ErrNotRunning)
	}
	return fn(r)
}

func (d *Daemon) control(op func(Session) error) ipc.Response {
	return d.withActive(func(r *run) ipc.Response { return d.applyControl(r, op) })
}

func (d *Daemon) applyControl(r *run, op func(Session) error) ipc.Response {
	if err := op(r.session); err != nil {
		return ipc.ErrorResponse(err)
	}
	return d.reply(r)
}

// stop ends the active session and waits (bounded) for its run to settle, so
// a start right after does not see the old run as still active.
func (d *Daemon) stop() ipc.Response {
	return d.withActive(func(r *run) ipc.Response {
		st, err := r.session.Stop()
		if err != nil {
			return ipc.ErrorResponse(err)
		}
		select {
		case <-r.done:
		case <-time.After(finishWait):
			d.logf("session did not settle within %s of stop", finishWait)
		}
		return ipc.OKResponse(&st)
	})
}

func (d *Daemon) status() ipc.Response {
	r := d.active()
	if r == nil {
		st := d.lastState()
		return ipc.OKResponse(&st)
	}
	return d.reply(r)
}

func (d *Daemon) reply(r *run) ipc.Response {
	st, err := d.stateOf(r)
	if err != nil {
		return ipc.ErrorResponse(err)
	}
	return ipc.OKResponse(&st)
}

// touch tells the idle watcher that session activity changed.
func (d *Daemon) touch() {
	select {
	case d.activity <- struct{}{}:
	default:
	}
}

// stopSession cancels any active session and waits briefly for it to end.
func (d *Daemon) stopSession() {
	r := d.active()
	if r == nil {
		return
	}
	r.cancel()
	select {
	case <-r.done:
	case <-time.After(finishWait):
		d.logf("session did not stop within %s", finishWait)
	}
}

// requestShutdown stops any session, then signals Run to exit.
func (d *Daemon) requestShutdown() ipc.Response {
	d.stopSession()
	d.shutdownOnce.Do(func() { close(d.shutdown) })
	return ipc.OKResponse(nil)
}
