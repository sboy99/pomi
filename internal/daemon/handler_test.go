package daemon

import (
	"context"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
)

func newDaemon(ff *fakeFactory) (*Daemon, *fakeLogger, *logSink) {
	lg, sink := &fakeLogger{}, &logSink{}
	return New(ff.New, lg, sink), lg, sink
}

func handle(d *Daemon, a ipc.Action) ipc.Response {
	req := ipc.NewRequest(a)
	if a == ipc.ActionStart {
		req = ipc.NewStartRequest(machine.Settings{}, true, true)
	}
	return d.Handle(context.Background(), req)
}

func wantOK(t *testing.T, r ipc.Response, status machine.Status) {
	t.Helper()
	if !r.OK || r.State == nil || r.State.Status != status {
		t.Fatalf("response = %+v, want ok with status %q", r, status)
	}
}

func wantCode(t *testing.T, r ipc.Response, code ipc.Code) {
	t.Helper()
	if r.OK || r.Code != code {
		t.Fatalf("response = %+v, want code %q", r, code)
	}
}

func startedDaemon(t *testing.T) (*Daemon, *fakeFactory) {
	t.Helper()
	ff := &fakeFactory{}
	d, _, _ := newDaemon(ff)
	wantOK(t, handle(d, ipc.ActionStart), machine.StatusRunning)
	return d, ff
}

func finishedDaemon(t *testing.T) (*Daemon, *fakeFactory) {
	t.Helper()
	d, ff := startedDaemon(t)
	ff.last(t).finish()
	eventually(t, func() bool { return handle(d, ipc.ActionStatus).State.Status == machine.StatusDone })
	return d, ff
}

func TestPingIsOKInEveryState(t *testing.T) {
	idle, _, _ := newDaemon(&fakeFactory{})
	active, _ := startedDaemon(t)
	finished, _ := finishedDaemon(t)
	for name, d := range map[string]*Daemon{"idle": idle, "active": active, "finished": finished} {
		r := handle(d, ipc.ActionPing)
		if !r.OK || r.State != nil {
			t.Errorf("%s: ping = %+v, want ok without state", name, r)
		}
	}
}

func TestStartCreatesSessionWithLoggerAndOptions(t *testing.T) {
	ff := &fakeFactory{}
	d, lg, _ := newDaemon(ff)

	r := handle(d, ipc.ActionStart)

	wantOK(t, r, machine.StatusRunning)
	if len(ff.sessions) != 1 || !ff.options[0].Hush || !ff.options[0].NoNotify {
		t.Fatalf("sessions=%d options=%+v", len(ff.sessions), ff.options)
	}
	if ff.extraCount[0] < 1 {
		t.Error("logger was not passed as an extra listener")
	}
	eventually(t, func() bool { return lg.events.Load() > 0 })
}

func TestStartWhileActiveReportsAlreadyRunningWithState(t *testing.T) {
	d, ff := startedDaemon(t)

	r := handle(d, ipc.ActionStart)

	wantCode(t, r, ipc.CodeAlreadyRunning)
	if r.State == nil || r.State.Status != machine.StatusRunning {
		t.Errorf("state = %+v, want running", r.State)
	}
	if len(ff.sessions) != 1 {
		t.Errorf("sessions = %d, want 1", len(ff.sessions))
	}
}

func TestStartAfterFinishedCreatesNewSession(t *testing.T) {
	d, ff := finishedDaemon(t)

	r := handle(d, ipc.ActionStart)

	wantOK(t, r, machine.StatusRunning)
	if len(ff.sessions) != 2 {
		t.Errorf("sessions = %d, want 2", len(ff.sessions))
	}
}

func TestStartWithoutSettingsIsInvalid(t *testing.T) {
	d, _, _ := newDaemon(&fakeFactory{})

	r := d.Handle(context.Background(), ipc.NewRequest(ipc.ActionStart))

	wantCode(t, r, ipc.CodeInvalid)
}

func TestStartFactoryErrorMapsToResponse(t *testing.T) {
	d, _, _ := newDaemon(&fakeFactory{err: machine.ErrInvalidSettings})
	wantCode(t, handle(d, ipc.ActionStart), ipc.CodeInvalid)

	d, _, _ = newDaemon(&fakeFactory{err: errSomething})
	wantCode(t, handle(d, ipc.ActionStart), ipc.CodeInternal)
}

func TestControlActionsWhenIdleOrFinishedAreNotRunning(t *testing.T) {
	idle, _, _ := newDaemon(&fakeFactory{})
	finished, _ := finishedDaemon(t)
	for _, a := range []ipc.Action{ipc.ActionPause, ipc.ActionResume, ipc.ActionSkip, ipc.ActionStop} {
		wantCode(t, handle(idle, a), ipc.CodeNotRunning)
		wantCode(t, handle(finished, a), ipc.CodeNotRunning)
	}
}

func TestControlActionsForwardToActiveSession(t *testing.T) {
	d, ff := startedDaemon(t)

	wantOK(t, handle(d, ipc.ActionPause), machine.StatusPaused)
	wantOK(t, handle(d, ipc.ActionResume), machine.StatusRunning)
	wantOK(t, handle(d, ipc.ActionSkip), machine.StatusRunning)

	got := ff.last(t).called()
	want := []string{"pause", "resume", "skip"}
	if len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("calls = %v, want %v", got, want)
	}
}

func TestControlErrorsAreMapped(t *testing.T) {
	d, ff := startedDaemon(t)
	ff.last(t).pauseErr = machine.ErrAlreadyPaused

	wantCode(t, handle(d, ipc.ActionPause), ipc.CodeAlreadyPaused)
}

func TestStopReturnsFinalStateThenNotRunning(t *testing.T) {
	d, _ := startedDaemon(t)

	wantOK(t, handle(d, ipc.ActionStop), machine.StatusDone)

	eventually(t, func() bool { return handle(d, ipc.ActionPause).Code == ipc.CodeNotRunning })
}

func TestStatusIdle(t *testing.T) {
	d, _, _ := newDaemon(&fakeFactory{})

	wantOK(t, handle(d, ipc.ActionStatus), machine.StatusIdle)
}

func TestStatusActiveReportsCurrentState(t *testing.T) {
	d, _ := startedDaemon(t)
	handle(d, ipc.ActionPause)

	wantOK(t, handle(d, ipc.ActionStatus), machine.StatusPaused)
}

func TestStatusFinishedKeepsLastStateDone(t *testing.T) {
	d, _ := finishedDaemon(t)

	r := handle(d, ipc.ActionStatus)

	wantOK(t, r, machine.StatusDone)
	if r.State.Life != doneState.Life {
		t.Errorf("state = %+v, want the session's last state", r.State)
	}
}

func TestPanickingSessionIsRecoveredAndFinished(t *testing.T) {
	ff := &fakeFactory{panicOnRun: true}
	d, _, sink := newDaemon(ff)

	r := handle(d, ipc.ActionStart)

	if r.OK {
		t.Errorf("start of a panicking session = %+v, want failure", r)
	}
	eventually(t, func() bool { return sink.count() > 0 })
	wantOK(t, handle(d, ipc.ActionStatus), machine.StatusDone)
	wantCode(t, handle(d, ipc.ActionPause), ipc.CodeNotRunning)
	ff.panicOnRun = false
	wantOK(t, handle(d, ipc.ActionStart), machine.StatusRunning)
}

func TestPanicReplyIsInternalError(t *testing.T) {
	d, _, _ := newDaemon(&fakeFactory{panicOnRun: true})

	wantCode(t, handle(d, ipc.ActionStart), ipc.CodeInternal)
}

func TestSessionEndingBeforeFirstEventIsReportedDoneNotZeroState(t *testing.T) {
	d, _, _ := newDaemon(&fakeFactory{silent: true})

	r := handle(d, ipc.ActionStart)

	if r.OK && (r.State == nil || r.State.Status != machine.StatusDone) {
		t.Fatalf("start = %+v, want an error or a done state", r)
	}
	wantCode(t, handle(d, ipc.ActionPause), ipc.CodeNotRunning)
}

func TestStartRightAfterStopCreatesNewSession(t *testing.T) {
	ff := &fakeFactory{exitDelay: 50 * time.Millisecond}
	d, _, _ := newDaemon(ff)
	wantOK(t, handle(d, ipc.ActionStart), machine.StatusRunning)
	wantOK(t, handle(d, ipc.ActionStop), machine.StatusDone)

	wantOK(t, handle(d, ipc.ActionStart), machine.StatusRunning)
}
