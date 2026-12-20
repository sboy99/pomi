package app

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
	"github.com/sboy99/pomi/internal/view"
)

// manualTicks hands the test control of the poll clock.
type manualTicks struct{ ch chan time.Time }

func newManualTicks() *manualTicks { return &manualTicks{ch: make(chan time.Time)} }

func (m *manualTicks) source() (<-chan time.Time, func()) { return m.ch, func() {} }

func doneState() *machine.State {
	return &machine.State{
		Status: machine.StatusDone,
		Phase:  machine.Phase{Kind: machine.PhaseBreak, Length: 5 * time.Minute, Life: 1},
		Life:   1,
		Lives:  4,
	}
}

func liveAttached(t *testing.T, client *ipc.Client, in string, f *fakeTerm, ticks *manualTicks) (*Attached, *bytes.Buffer) {
	t.Helper()
	out := &bytes.Buffer{}
	a := NewAttached(&fakeEnsurer{}, client, out)
	a.live = liveConfig{
		term:  f.terminal(),
		in:    strings.NewReader(in),
		style: view.Style{},
		ticks: ticks.source,
	}
	return a, out
}

func TestAttachedRendersPolledStateUntilDone(t *testing.T) {
	polls := 0
	d := &scriptedDaemon{start: ipc.OKResponse(runningState())}
	d.statusFn = func() ipc.Response {
		polls++
		if polls >= 2 {
			return ipc.OKResponse(doneState())
		}
		return ipc.OKResponse(runningState())
	}
	client := serveDaemon(t, d)
	f := &fakeTerm{tty: true}
	ticks := newManualTicks()
	// A reader that never yields keeps stdin open so only done ends the view.
	a, out := liveAttached(t, client, "", f, ticks)
	pr, pw := newBlockingReader()
	defer pw()
	a.live.in = pr

	errc := make(chan error, 1)
	go func() {
		errc <- a.Start(context.Background(), machine.DefaultSettings(), config.Options{})
	}()
	ticks.ch <- time.Now()
	ticks.ch <- time.Now()

	if err := <-errc; err != nil {
		t.Fatalf("Start: %v", err)
	}
	if !strings.Contains(out.String(), "Pomi is going home.") {
		t.Fatalf("output lacks goodbye line: %q", out.String())
	}
	if !strings.Contains(out.String(), "\r\n") {
		t.Fatalf("raw-mode output lacks CRLF: %q", out.String())
	}
	if f.restored != 1 {
		t.Fatalf("terminal restored %d times, want 1", f.restored)
	}
}

func TestAttachedQDetachesWithoutStoppingSession(t *testing.T) {
	d := &scriptedDaemon{start: ipc.OKResponse(runningState()), status: ipc.OKResponse(runningState())}
	client := serveDaemon(t, d)
	f := &fakeTerm{tty: true}
	a, _ := liveAttached(t, client, "q", f, newManualTicks())

	err := a.Start(context.Background(), machine.DefaultSettings(), config.Options{})

	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	close(d.seen)
	for action := range d.seen {
		if action == ipc.ActionStop {
			t.Fatal("q sent a stop to the daemon")
		}
	}
	if f.restored != 1 {
		t.Fatalf("terminal restored %d times, want 1", f.restored)
	}
}

func attachExpectingLoss(t *testing.T, client *ipc.Client) (string, *fakeTerm, error) {
	t.Helper()
	f := &fakeTerm{tty: true}
	ticks := newManualTicks()
	a, out := liveAttached(t, client, "", f, ticks)
	pr, release := newBlockingReader()
	t.Cleanup(release)
	a.live.in = pr

	errc := make(chan error, 1)
	go func() { errc <- a.attach(context.Background(), machine.DefaultSettings(), *runningState()) }()
	ticks.ch <- time.Now()
	err := <-errc
	return out.String(), f, err
}

func TestAttachedDaemonLossReturnsUserFacingErrorOnce(t *testing.T) {
	gone := ipc.NewClient(filepath.Join(shortTempDir(t), "missing.sock"))

	out, f, err := attachExpectingLoss(t, gone)

	if !errors.Is(err, ipc.ErrDaemonNotRunning) {
		t.Fatalf("err = %v, want ErrDaemonNotRunning", err)
	}
	if err.Error() != "Pomi went home unexpectedly" {
		t.Errorf("err text = %q", err.Error())
	}
	if strings.Contains(out, "went home") {
		t.Errorf("loss message also printed to the view: %q", out)
	}
	if f.restored != 1 {
		t.Fatalf("terminal restored %d times, want 1", f.restored)
	}
}

func TestAttachedDaemonDroppingConnectionCountsAsLoss(t *testing.T) {
	dir := shortTempDir(t)
	path := filepath.Join(dir, "s.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			_ = conn.Close()
		}
	}()

	_, _, gotErr := attachExpectingLoss(t, ipc.NewClient(path))

	if gotErr == nil || gotErr.Error() != "Pomi went home unexpectedly" {
		t.Fatalf("err = %v, want daemon loss", gotErr)
	}
}

func TestWithTerminalReturnsACopyAndLeavesReceiverUntouched(t *testing.T) {
	base := NewAttached(&fakeEnsurer{}, nil, &bytes.Buffer{})

	configured := base.WithTerminal(os.Stdin, os.Stdout)

	if configured == base || base.live.in != nil {
		t.Fatalf("receiver was mutated: %+v", base.live)
	}
	if configured.live.in == nil {
		t.Fatal("copy lacks terminal config")
	}
}

func TestAttachedRestoresTerminalWhenContextCancelled(t *testing.T) {
	d := &scriptedDaemon{start: ipc.OKResponse(runningState()), status: ipc.OKResponse(runningState())}
	client := serveDaemon(t, d)
	f := &fakeTerm{tty: true}
	a, _ := liveAttached(t, client, "", f, newManualTicks())
	pr, release := newBlockingReader()
	defer release()
	a.live.in = pr
	ctx, cancel := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	go func() { errc <- a.Start(ctx, machine.DefaultSettings(), config.Options{}) }()

	cancel()

	if err := <-errc; err != nil {
		t.Fatalf("Start: %v", err)
	}
	if f.restored != 1 {
		t.Fatalf("terminal restored %d times, want 1", f.restored)
	}
}

// newBlockingReader returns a reader that blocks until release is called.
func newBlockingReader() (*blockingReader, func()) {
	r := &blockingReader{closed: make(chan struct{})}
	return r, func() { close(r.closed) }
}

type blockingReader struct{ closed chan struct{} }

func (b *blockingReader) Read([]byte) (int, error) {
	<-b.closed
	return 0, errors.New("closed")
}

// shortTempDir returns a directory whose path fits in a unix socket address.
func shortTempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "pomi")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}
