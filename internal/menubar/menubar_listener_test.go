package menubar

import (
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/bus"
	"github.com/sboy99/pomi/internal/clock"
	"github.com/sboy99/pomi/internal/machine"
)

var _ bus.Listener[machine.Event] = (*MenuBar)(nil)

// fakeTray records every call made to it and never touches the real menu bar.
type fakeTray struct {
	mu      sync.Mutex
	icons   []Icon
	titles  []string
	menus   []menuModel
	quits   int
	onClick func(itemKind)
	ready   chan struct{}
	stop    chan struct{}
	runErr  error
}

func newFakeTray() *fakeTray {
	return &fakeTray{ready: make(chan struct{}), stop: make(chan struct{})}
}

func (f *fakeTray) Run(onReady func(), onClick func(itemKind)) error {
	f.mu.Lock()
	f.onClick = onClick
	f.mu.Unlock()
	if f.runErr != nil {
		return f.runErr
	}
	onReady()
	close(f.ready)
	<-f.stop
	return nil
}

func (f *fakeTray) SetIcon(i Icon) { f.mu.Lock(); f.icons = append(f.icons, i); f.mu.Unlock() }
func (f *fakeTray) SetTitle(t string) {
	f.mu.Lock()
	f.titles = append(f.titles, t)
	f.mu.Unlock()
}
func (f *fakeTray) SetMenu(m menuModel) { f.mu.Lock(); f.menus = append(f.menus, m); f.mu.Unlock() }
func (f *fakeTray) Quit() {
	f.mu.Lock()
	f.quits++
	f.mu.Unlock()
	select {
	case <-f.stop:
	default:
		close(f.stop)
	}
}

func (f *fakeTray) snapshot() (icons []Icon, titles []string, menus int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Icon(nil), f.icons...), append([]string(nil), f.titles...), len(f.menus)
}

func (f *fakeTray) click(k itemKind) {
	f.mu.Lock()
	cb := f.onClick
	f.mu.Unlock()
	cb(k)
}

type fakeController struct {
	mu    sync.Mutex
	calls []string
	err   error
}

func (c *fakeController) rec(n string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls = append(c.calls, n)
	return c.err
}
func (c *fakeController) Start() error  { return c.rec("start") }
func (c *fakeController) Pause() error  { return c.rec("pause") }
func (c *fakeController) Resume() error { return c.rec("resume") }
func (c *fakeController) Skip() error   { return c.rec("skip") }
func (c *fakeController) Quit()         { _ = c.rec("quit") }
func (c *fakeController) got() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.calls...)
}

type harness struct {
	mb   *MenuBar
	tray *fakeTray
	ctl  *fakeController
	clk  *clock.Fake
	logs *strings.Builder
	done chan error
}

func start(t *testing.T) *harness {
	t.Helper()
	h := &harness{
		tray: newFakeTray(),
		ctl:  &fakeController{},
		clk:  clock.NewFake(time.Unix(0, 0)),
		logs: &strings.Builder{},
		done: make(chan error, 1),
	}
	logger := slog.New(slog.NewTextHandler(h.logs, nil))
	h.mb = newMenuBar(h.tray, h.ctl, warn, h.clk, logger)
	go func() { h.done <- h.mb.Run() }()
	<-h.tray.ready
	t.Cleanup(h.mb.Close)
	return h
}

func ev(kind machine.EventKind, s machine.State) machine.Event {
	return machine.Event{Kind: kind, State: s}
}

func TestRunWritesIdleOnReady(t *testing.T) {
	h := start(t)
	icons, titles, menus := h.tray.snapshot()
	if len(icons) != 1 || icons[0] != IconIdle || len(titles) != 1 || titles[0] != "" || menus != 1 {
		t.Errorf("got icons=%v titles=%q menus=%d", icons, titles, menus)
	}
}

func TestSecondPassedUpdatesTitleOnly(t *testing.T) {
	h := start(t)
	h.mb.OnEvent(ev(machine.EventPhaseStarted, running(machine.PhaseFocus, 25*time.Minute)))
	h.mb.OnEvent(ev(machine.EventSecondPassed, running(machine.PhaseFocus, 25*time.Minute-time.Second)))
	icons, titles, _ := h.tray.snapshot()
	if len(icons) != 2 || icons[1] != IconFocus {
		t.Errorf("icons = %v, want idle then focus once", icons)
	}
	if got := titles[len(titles)-1]; got != "24:59" {
		t.Errorf("title = %q, want 24:59", got)
	}
}

func TestUnchangedValuesAreNotRewritten(t *testing.T) {
	h := start(t)
	s := running(machine.PhaseFocus, time.Minute)
	h.mb.OnEvent(ev(machine.EventPhaseStarted, s))
	h.mb.OnEvent(ev(machine.EventCueFired, s))
	icons, titles, menus := h.tray.snapshot()
	if len(icons) != 2 || len(titles) != 2 || menus != 2 {
		t.Errorf("icons=%v titles=%q menus=%d, want no repeat writes", icons, titles, menus)
	}
}

func TestPauseChangesIcon(t *testing.T) {
	h := start(t)
	s := running(machine.PhaseFocus, time.Minute)
	h.mb.OnEvent(ev(machine.EventPhaseStarted, s))
	h.mb.OnEvent(ev(machine.EventPaused, withStatus(s, machine.StatusPaused)))
	icons, titles, _ := h.tray.snapshot()
	if icons[len(icons)-1] != IconPaused || titles[len(titles)-1] != "1:00 ⏸" {
		t.Errorf("icons=%v titles=%q", icons, titles)
	}
}

func TestDoneRevertsToIdleAfterFiveSeconds(t *testing.T) {
	h := start(t)
	s := running(machine.PhaseBreak, 0)
	h.mb.OnEvent(ev(machine.EventPhaseStarted, running(machine.PhaseFocus, time.Minute)))
	h.mb.OnEvent(ev(machine.EventSessionEnded, withStatus(s, machine.StatusDone)))
	icons, titles, _ := h.tray.snapshot()
	if icons[len(icons)-1] != IconDone || titles[len(titles)-1] != "Done" {
		t.Fatalf("icons=%v titles=%q, want done", icons, titles)
	}
	h.clk.BlockUntil(1)
	h.clk.Advance(doneDuration - time.Nanosecond)
	if i, _, _ := h.tray.snapshot(); i[len(i)-1] != IconDone {
		t.Fatal("reverted too early")
	}
	h.clk.Advance(time.Nanosecond)
	waitFor(t, func() bool {
		i, ti, _ := h.tray.snapshot()
		return i[len(i)-1] == IconIdle && ti[len(ti)-1] == ""
	})
}

func TestNewSessionCancelsDoneRevert(t *testing.T) {
	h := start(t)
	h.mb.OnEvent(ev(machine.EventSessionEnded, withStatus(running(machine.PhaseBreak, 0), machine.StatusDone)))
	h.clk.BlockUntil(1)
	h.mb.OnEvent(ev(machine.EventPhaseStarted, running(machine.PhaseFocus, time.Minute)))
	h.clk.Advance(doneDuration)
	time.Sleep(20 * time.Millisecond) // negative check: nothing should change
	i, _, _ := h.tray.snapshot()
	if i[len(i)-1] != IconFocus {
		t.Errorf("icons=%v, want focus kept", i)
	}
}

func TestMenuClicksReachController(t *testing.T) {
	h := start(t)
	for _, k := range []itemKind{itemStart, itemLoaf, itemWake, itemHop, itemQuit} {
		h.tray.click(k)
	}
	want := []string{"start", "pause", "resume", "skip", "quit"}
	got := h.ctl.got()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("calls = %v, want %v", got, want)
	}
}

func TestControllerErrorIsLoggedNotFatal(t *testing.T) {
	h := start(t)
	h.ctl.err = errors.New("boom")
	h.tray.click(itemStart)
	if !strings.Contains(h.logs.String(), "boom") {
		t.Errorf("log = %q, want error logged", h.logs.String())
	}
	h.mb.OnEvent(ev(machine.EventPhaseStarted, running(machine.PhaseFocus, time.Minute)))
}

func TestCloseStopsTrayAndRun(t *testing.T) {
	h := start(t)
	h.mb.Close()
	h.mb.Close()
	if err := <-h.done; err != nil {
		t.Errorf("Run = %v", err)
	}
	if h.tray.quits < 1 {
		t.Error("tray not quit")
	}
}

func TestRunReturnsTrayError(t *testing.T) {
	tr := newFakeTray()
	tr.runErr = errors.New("no tray")
	mb := newMenuBar(tr, &fakeController{}, warn, clock.NewFake(time.Unix(0, 0)), slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := mb.Run(); err == nil {
		t.Error("want error")
	}
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("condition not met")
		}
		time.Sleep(time.Millisecond)
	}
}
