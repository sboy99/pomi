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
	titles  []string
	menus   []menuModel
	labels  []labelUpdate
	checks  []checkUpdate
	quits   int
	onClick func(menuItem)
	ready   chan struct{}
	stop    chan struct{}
	runErr  error
	runs    int
}

func newFakeTray() *fakeTray {
	return &fakeTray{ready: make(chan struct{}), stop: make(chan struct{})}
}

func (f *fakeTray) Run(onReady func(), onClick func(menuItem)) error {
	f.mu.Lock()
	f.onClick = onClick
	f.runs++
	f.mu.Unlock()
	if f.runErr != nil {
		return f.runErr
	}
	onReady()
	close(f.ready)
	<-f.stop
	return nil
}

func (f *fakeTray) SetTitle(t string) {
	f.mu.Lock()
	f.titles = append(f.titles, t)
	f.mu.Unlock()
}
func (f *fakeTray) SetMenu(m menuModel) { f.mu.Lock(); f.menus = append(f.menus, m); f.mu.Unlock() }
func (f *fakeTray) SetLabel(i int, l string) {
	f.mu.Lock()
	f.labels = append(f.labels, labelUpdate{i, l})
	f.mu.Unlock()
}

func (f *fakeTray) SetChecked(i int, c bool) {
	f.mu.Lock()
	f.checks = append(f.checks, checkUpdate{i, c})
	f.mu.Unlock()
}

type checkUpdate struct {
	index   int
	checked bool
}

type labelUpdate struct {
	index int
	label string
}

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

func (f *fakeTray) snapshot() (titles []string, menus int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.titles...), len(f.menus)
}

// lastMenu returns the most recent menu written to the tray.
func (f *fakeTray) lastMenu() menuModel {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.menus[len(f.menus)-1]
}

// click clicks the first row of kind in the latest menu.
func (f *fakeTray) click(kind itemKind) {
	f.mu.Lock()
	cb := f.onClick
	var row menuItem
	for _, r := range f.menus[len(f.menus)-1] {
		if r.Kind == kind {
			row = r
			break
		}
	}
	f.mu.Unlock()
	cb(row)
}

type fakeController struct {
	mu     sync.Mutex
	calls  []string
	err    error
	muted  bool
	notify bool
	preset machine.Preset
}

func (c *fakeController) rec(n string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls = append(c.calls, n)
	return c.err
}

func (c *fakeController) Start(p machine.Preset) error {
	c.mu.Lock()
	c.preset = p
	c.mu.Unlock()
	return c.rec("start")
}
func (c *fakeController) Pause() error    { return c.rec("pause") }
func (c *fakeController) Resume() error   { return c.rec("resume") }
func (c *fakeController) Skip() error     { return c.rec("skip") }
func (c *fakeController) Stop() error     { return c.rec("stop") }
func (c *fakeController) OpenDocs() error { return c.rec("docs") }
func (c *fakeController) Quit()           { _ = c.rec("quit") }
func (c *fakeController) Muted() bool     { c.mu.Lock(); defer c.mu.Unlock(); return c.muted }
func (c *fakeController) Notify() bool    { c.mu.Lock(); defer c.mu.Unlock(); return c.notify }
func (c *fakeController) SetMuted(on bool) {
	c.mu.Lock()
	c.muted = on
	c.mu.Unlock()
}
func (c *fakeController) SetNotify(on bool) {
	c.mu.Lock()
	c.notify = on
	c.mu.Unlock()
}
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
	h.mb = newMenuBar(h.tray, h.ctl, h.clk, logger, DefaultOptions())
	go func() { h.done <- h.mb.Run() }()
	<-h.tray.ready
	t.Cleanup(h.mb.Close)
	return h
}

func ev(kind machine.EventKind, s machine.State) machine.Event {
	return machine.Event{Kind: kind, State: s}
}

func lastTitle(h *harness) string {
	titles, _ := h.tray.snapshot()
	return titles[len(titles)-1]
}

func TestRunWritesIdleOnReady(t *testing.T) {
	h := start(t)
	titles, menus := h.tray.snapshot()
	if len(titles) != 1 || titles[0] != pad("o_o") || menus != 1 {
		t.Errorf("got titles=%q menus=%d", titles, menus)
	}
}

func TestSecondPassedUpdatesTitle(t *testing.T) {
	h := start(t)
	h.mb.OnEvent(ev(machine.EventPhaseStarted, running(machine.PhaseFocus, 25*time.Minute)))
	h.mb.OnEvent(ev(machine.EventSecondPassed, running(machine.PhaseFocus, 25*time.Minute-time.Second)))
	if got := lastTitle(h); got != pad("0_0 24:59") {
		t.Errorf("title = %q, want 0_0 24:59", got)
	}
}

func TestUnchangedValuesAreNotRewritten(t *testing.T) {
	h := start(t)
	s := running(machine.PhaseFocus, time.Minute)
	h.mb.OnEvent(ev(machine.EventPhaseStarted, s))
	h.mb.OnEvent(ev(machine.EventCueFired, s))
	titles, menus := h.tray.snapshot()
	if len(titles) != 2 || menus != 2 {
		t.Errorf("titles=%q menus=%d, want no repeat writes", titles, menus)
	}
}

func TestPauseShowsPausedFace(t *testing.T) {
	h := start(t)
	s := running(machine.PhaseFocus, time.Minute)
	h.mb.OnEvent(ev(machine.EventPhaseStarted, s))
	h.mb.OnEvent(ev(machine.EventPaused, withStatus(s, machine.StatusPaused)))
	if got := lastTitle(h); got != pad("o_0 1:00") {
		t.Errorf("title = %q", got)
	}
}

func TestWarnFaceFollowsStateWarn(t *testing.T) {
	h := start(t)
	s := running(machine.PhaseFocus, 8*time.Second)
	s.Warn = 10 * time.Second
	h.mb.OnEvent(ev(machine.EventSecondPassed, s))
	if got := lastTitle(h); got != pad("O_O 0:08") {
		t.Errorf("title = %q, want warn face", got)
	}
}

func TestDoneRevertsToIdleAfterFiveSeconds(t *testing.T) {
	h := start(t)
	s := running(machine.PhaseBreak, 0)
	h.mb.OnEvent(ev(machine.EventPhaseStarted, running(machine.PhaseFocus, time.Minute)))
	h.mb.OnEvent(ev(machine.EventSessionEnded, withStatus(s, machine.StatusDone)))
	if got := lastTitle(h); got != pad("^_^") {
		t.Fatalf("title = %q, want done face", got)
	}
	h.clk.BlockUntil(1)
	h.clk.Advance(doneDuration - time.Nanosecond)
	if got := lastTitle(h); got != pad("^_^") {
		t.Fatal("reverted too early")
	}
	h.clk.Advance(time.Nanosecond)
	waitFor(t, func() bool { titles, _ := h.tray.snapshot(); return titles[len(titles)-1] == pad("o_o") })
	if m := h.tray.lastMenu(); m[0].Kind != itemStart {
		t.Errorf("menu after done = %+v, want idle menu with Start", m)
	}
}

func TestNewSessionCancelsDoneRevert(t *testing.T) {
	h := start(t)
	h.mb.OnEvent(ev(machine.EventSessionEnded, withStatus(running(machine.PhaseBreak, 0), machine.StatusDone)))
	h.clk.BlockUntil(1)
	h.mb.OnEvent(ev(machine.EventPhaseStarted, running(machine.PhaseFocus, time.Minute)))
	h.clk.Advance(doneDuration)
	time.Sleep(20 * time.Millisecond) // negative check: nothing should change
	if got := lastTitle(h); got != pad("0_0 1:00") {
		t.Errorf("title = %q, want focus kept", got)
	}
}

func TestStoppedSessionReturnsToIdleAtOnce(t *testing.T) {
	h := start(t)
	h.mb.OnEvent(ev(machine.EventPhaseStarted, running(machine.PhaseFocus, time.Minute)))
	e := ev(machine.EventSessionEnded, withStatus(running(machine.PhaseFocus, time.Minute), machine.StatusDone))
	e.Stopped = true
	h.mb.OnEvent(e)
	if got := lastTitle(h); got != pad("o_o") {
		t.Errorf("title = %q, want idle", got)
	}
}

func TestEveryMenuItemReachesController(t *testing.T) {
	h := start(t)
	h.tray.click(itemStart) // idle menu: first Start row is kitten
	h.mb.OnEvent(ev(machine.EventPhaseStarted, running(machine.PhaseFocus, time.Minute)))
	for _, k := range []itemKind{itemLoaf, itemHop, itemStop, itemAbout, itemQuit} {
		h.tray.click(k)
	}
	h.mb.OnEvent(ev(machine.EventPaused, withStatus(running(machine.PhaseFocus, time.Minute), machine.StatusPaused)))
	h.tray.click(itemWake)
	want := "start,pause,skip,stop,docs,quit,resume"
	if got := strings.Join(h.ctl.got(), ","); got != want {
		t.Errorf("calls = %s, want %s", got, want)
	}
}

func TestStartItemsStartTheirPreset(t *testing.T) {
	h := start(t)
	menu := h.tray.lastMenu()
	for _, want := range []machine.Preset{machine.PresetShort, machine.PresetLong} {
		for _, row := range menu {
			if row.Kind == itemStart && row.Preset == want {
				h.tray.onClick(row)
			}
		}
		if h.ctl.preset != want {
			t.Errorf("Start got preset %+v, want %+v", h.ctl.preset, want)
		}
	}
}

func TestMuteToggleFlipsSwitchAndCheckMarkInPlace(t *testing.T) {
	h := start(t)
	_, menusBefore := h.tray.snapshot()
	h.tray.click(itemMute)
	if !h.ctl.Muted() {
		t.Fatal("first click should mute")
	}
	h.tray.mu.Lock()
	checks := append([]checkUpdate(nil), h.tray.checks...)
	h.tray.mu.Unlock()
	if len(checks) != 1 || !checks[0].checked {
		t.Errorf("checks = %v, want one check on", checks)
	}
	if _, menusAfter := h.tray.snapshot(); menusAfter != menusBefore {
		t.Error("toggle rebuilt the menu")
	}
	h.tray.click(itemMute)
	if h.ctl.Muted() {
		t.Error("second click should unmute")
	}
}

func TestNotifyToggleFlipsSwitch(t *testing.T) {
	h := start(t)
	h.ctl.SetNotify(true)
	h.tray.click(itemNotify)
	if h.ctl.Notify() {
		t.Error("click should turn notifications off")
	}
}

func TestControllerErrorIsLoggedNotFatal(t *testing.T) {
	h := start(t)
	h.ctl.err = errors.New("boom")
	h.tray.click(itemStart)
	h.tray.click(itemAbout)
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
	mb := newMenuBar(tr, &fakeController{}, clock.NewFake(time.Unix(0, 0)), slog.New(slog.NewTextHandler(io.Discard, nil)), DefaultOptions())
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

func TestSecondPassedUpdatesLabelWithoutRebuildingMenu(t *testing.T) {
	h := start(t)
	h.mb.OnEvent(ev(machine.EventPhaseStarted, running(machine.PhaseFocus, 25*time.Minute)))
	_, before := h.tray.snapshot()
	h.mb.OnEvent(ev(machine.EventSecondPassed, running(machine.PhaseFocus, 25*time.Minute-time.Second)))
	_, after := h.tray.snapshot()
	if after != before {
		t.Errorf("SetMenu calls = %d, want %d (label-only change)", after, before)
	}
	h.tray.mu.Lock()
	defer h.tray.mu.Unlock()
	if len(h.tray.labels) != 1 || h.tray.labels[0] != (labelUpdate{0, "Pomo 0 · 24:59"}) {
		t.Errorf("labels = %v", h.tray.labels)
	}
}

func TestStructureChangeStillRebuildsMenu(t *testing.T) {
	h := start(t)
	s := running(machine.PhaseFocus, time.Minute)
	h.mb.OnEvent(ev(machine.EventPhaseStarted, s))
	_, before := h.tray.snapshot()
	h.mb.OnEvent(ev(machine.EventPaused, withStatus(s, machine.StatusPaused)))
	if _, after := h.tray.snapshot(); after != before+1 {
		t.Errorf("SetMenu calls = %d, want %d", after, before+1)
	}
}

func TestCloseBeforeRunMakesRunReturn(t *testing.T) {
	tr := newFakeTray()
	mb := newMenuBar(tr, &fakeController{}, clock.NewFake(time.Unix(0, 0)), slog.New(slog.NewTextHandler(io.Discard, nil)), DefaultOptions())
	mb.Close()
	done := make(chan error, 1)
	go func() { done <- mb.Run() }()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run = %v, want nil", err)
		}
		tr.mu.Lock()
		defer tr.mu.Unlock()
		if tr.runs != 0 {
			t.Errorf("tray.Run called %d times after Close, want 0", tr.runs)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run blocked after Close")
	}
}
