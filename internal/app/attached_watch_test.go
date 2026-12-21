package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
)

func idleState() *machine.State { return &machine.State{Status: machine.StatusIdle} }

func TestWatchOnTerminalRendersLiveViewAndQLeavesSessionRunning(t *testing.T) {
	// Arrange
	d := &scriptedDaemon{status: ipc.OKResponse(runningState())}
	client := serveDaemon(t, d)
	f := &fakeTerm{tty: true}
	a, out := liveAttached(t, client, "q", f, newManualTicks())

	// Act
	err := a.Watch(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}
	if !strings.Contains(out.String(), "12:34 left") {
		t.Errorf("live view not drawn: %q", out.String())
	}
	close(d.seen)
	for action := range d.seen {
		if action == ipc.ActionStop || action == ipc.ActionStart {
			t.Fatalf("Watch sent %s to the daemon", action)
		}
	}
	if f.restored != 1 {
		t.Errorf("terminal restored %d times, want 1", f.restored)
	}
}

func TestWatchWithoutTerminalPrintsStatusLine(t *testing.T) {
	d := &scriptedDaemon{status: ipc.OKResponse(runningState())}
	client := serveDaemon(t, d)
	a, out := liveAttached(t, client, "", &fakeTerm{tty: false}, newManualTicks())

	err := a.Watch(context.Background())

	if err != nil {
		t.Fatalf("Watch: %v", err)
	}
	want := "Pomi is hunting. 13 minutes left, pomo 2 of 4.\n"
	if out.String() != want {
		t.Errorf("output %q, want %q", out.String(), want)
	}
}

func TestWatchWhenIdleReturnsNotRunning(t *testing.T) {
	d := &scriptedDaemon{status: ipc.OKResponse(idleState())}
	client := serveDaemon(t, d)
	a, out := liveAttached(t, client, "", &fakeTerm{tty: true}, newManualTicks())

	err := a.Watch(context.Background())

	if !errors.Is(err, machine.ErrNotRunning) {
		t.Fatalf("err = %v, want ErrNotRunning", err)
	}
	if out.Len() != 0 {
		t.Errorf("drew %q for an idle daemon", out.String())
	}
}

func TestWatchWithoutDaemonReturnsDaemonNotRunningAndNeverSpawns(t *testing.T) {
	ens := &fakeEnsurer{}
	a := NewAttached(ens, ipc.NewClient(shortTempDir(t)+"/none.sock"), &strings.Builder{})

	err := a.Watch(context.Background())

	if !errors.Is(err, ipc.ErrDaemonNotRunning) {
		t.Fatalf("err = %v, want ErrDaemonNotRunning", err)
	}
	if ens.calls != 0 {
		t.Errorf("EnsureRunning called %d times, want 0", ens.calls)
	}
}
