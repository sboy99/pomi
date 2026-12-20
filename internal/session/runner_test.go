package session

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/clock"
)

const (
	testFocus = 20 * time.Second
	testRest  = 10 * time.Second
	testLead  = 5 * time.Second
)

var t0 = time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)

type recorder struct {
	mu     sync.Mutex
	events []Event
}

func (r *recorder) OnEvent(e Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, e)
}

func (r *recorder) all() []Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Event(nil), r.events...)
}

// log renders events compactly, hiding paw ticks to keep expectations short.
func (r *recorder) log() string {
	var parts []string
	for _, e := range r.all() {
		if e.Type == EventCueFired && e.Cue == CuePawTick {
			continue
		}
		s := e.Type.String()
		switch e.Type {
		case EventCueFired:
			s += ":" + e.Cue.String()
		case EventPhaseStarted:
			s += fmt.Sprintf(":%s%d", e.State.Phase, e.State.Round)
		case EventSessionEnded:
			s += ":" + e.Summary.Reason.String()
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, " ")
}

type harness struct {
	t    *testing.T
	clk  *clock.Fake
	r    *Runner
	rec  *recorder
	done chan error
}

func start(t *testing.T, rounds int) *harness {
	return startCtx(t, context.Background(), rounds)
}

func startCtx(t *testing.T, ctx context.Context, rounds int) *harness {
	t.Helper()
	clk := clock.NewFake(t0)
	rec := &recorder{}
	r := NewRunner(NewPlan(testFocus, testRest, rounds), testLead, clk, rec)
	h := &harness{t: t, clk: clk, r: r, rec: rec, done: make(chan error, 1)}
	go func() { h.done <- r.Run(ctx) }()
	clk.BlockUntil(1)
	return h
}

// advance moves time in one-second steps, letting the runner settle after
// each so it re-arms its timer before the clock moves on.
func (h *harness) advance(d time.Duration) {
	for d > 0 {
		step := min(d, time.Second)
		h.clk.Advance(step)
		h.r.State()
		d -= step
	}
}

func (h *harness) wait() error {
	h.t.Helper()
	select {
	case err := <-h.done:
		return err
	case <-time.After(5 * time.Second):
		h.t.Fatal("Run did not return")
		return nil
	}
}

func (h *harness) must(err error) {
	h.t.Helper()
	if err != nil {
		h.t.Fatalf("unexpected error: %v", err)
	}
}

func (h *harness) expectLog(want string) {
	h.t.Helper()
	if got := h.rec.log(); got != want {
		h.t.Fatalf("events:\n got  %s\n want %s", got, want)
	}
}

func (h *harness) summary() Summary {
	h.t.Helper()
	evs := h.rec.all()
	last := evs[len(evs)-1]
	if last.Type != EventSessionEnded {
		h.t.Fatalf("last event is %s, want session-ended", last.Type)
	}
	return last.Summary
}

func TestRunCompletesPlanWithAllCues(t *testing.T) {
	h := start(t, 2)
	h.advance(2*(testFocus+testRest) + time.Second)
	if err := h.wait(); err != nil {
		t.Fatalf("Run = %v, want nil", err)
	}
	focus := "phase-started:focus%d cue-fired:start cue-fired:warning cue-fired:countdown "
	rest := "phase-started:break%d cue-fired:warning cue-fired:countdown "
	want := "session-started " + fmt.Sprintf(focus, 1) + fmt.Sprintf(rest, 1) +
		fmt.Sprintf(focus, 2) + fmt.Sprintf(rest, 2) + "session-ended:completed"
	// warning (15s) precedes countdown (16s) in focus; in break warning 5s, countdown 6s.
	h.expectLog(strings.TrimSpace(want))
	got := h.summary()
	want2 := Summary{Rounds: 2, Focus: 2 * testFocus, Break: 2 * testRest, Reason: ReasonCompleted}
	if got != want2 {
		t.Fatalf("summary = %+v, want %+v", got, want2)
	}
}

func TestPawTicksFireEverySecondOfFocusStart(t *testing.T) {
	h := start(t, 1)
	h.advance(testFocus)
	ticks := 0
	for _, e := range h.rec.all() {
		if e.Type == EventCueFired && e.Cue == CuePawTick {
			ticks++
		}
	}
	if ticks != 10 {
		t.Fatalf("paw ticks = %d, want 10", ticks)
	}
}

func TestStateSnapshots(t *testing.T) {
	h := start(t, 2)
	h.advance(7 * time.Second)
	got := h.r.State()
	want := State{Phase: PhaseFocus, Round: 1, Rounds: 2, Remaining: 13 * time.Second,
		SessionStart: t0, PhaseEnd: t0.Add(testFocus)}
	if got != want {
		t.Fatalf("state = %+v, want %+v", got, want)
	}
	h.advance(13 * time.Second)
	got = h.r.State()
	if got.Phase != PhaseBreak || got.Remaining != testRest || got.PhaseEnd != t0.Add(testFocus+testRest) {
		t.Fatalf("state after focus = %+v", got)
	}
	h.must(h.r.Stop())
	h.wait()
}

func TestPauseFreezesAndResumeReArmsCues(t *testing.T) {
	h := start(t, 1)
	h.advance(10 * time.Second)
	h.must(h.r.Pause())
	st := h.r.State()
	if !st.Paused || st.Remaining != 10*time.Second || !st.PhaseEnd.IsZero() {
		t.Fatalf("paused state = %+v", st)
	}
	h.clk.Advance(time.Hour) // nothing may fire while paused
	h.r.State()
	h.expectLog("session-started phase-started:focus1 cue-fired:start paused")
	h.must(h.r.Resume())
	h.advance(5 * time.Second) // 15s elapsed: warning
	h.expectLog("session-started phase-started:focus1 cue-fired:start paused resumed cue-fired:warning")
	h.advance(time.Second) // countdown
	h.advance(4 * time.Second)
	h.must(h.r.Stop()) // already moved to break
	h.wait()
}

func TestPauseDuringCountdownPlaysRemainingCues(t *testing.T) {
	h := start(t, 1)
	h.advance(17 * time.Second) // past warning (15) and countdown (16)
	h.must(h.r.Pause())
	h.must(h.r.Resume())
	h.advance(3 * time.Second)
	h.expectLog("session-started phase-started:focus1 cue-fired:start cue-fired:warning cue-fired:countdown paused resumed phase-started:break1")
}

func TestResumeDropsCuesPassedWhilePausedBoundary(t *testing.T) {
	h := start(t, 1)
	h.advance(14 * time.Second)
	h.must(h.r.Pause())
	h.must(h.r.Resume())
	h.advance(time.Second)
	h.expectLog("session-started phase-started:focus1 cue-fired:start paused resumed cue-fired:warning")
	h.must(h.r.Stop())
	h.wait()
}

func TestSkipMidPhaseDropsPendingCues(t *testing.T) {
	h := start(t, 2)
	h.advance(3 * time.Second)
	h.must(h.r.Skip())
	h.expectLog("session-started phase-started:focus1 cue-fired:start skipped phase-started:break1")
	h.advance(testRest)
	got := h.rec.log()
	if !strings.HasSuffix(got, "phase-started:focus2 cue-fired:start") {
		t.Fatalf("log = %s", got)
	}
	h.must(h.r.Stop())
	h.wait()
	s := h.summary()
	if s.Rounds != 0 || s.Focus != 3*time.Second || s.Break != testRest {
		t.Fatalf("summary = %+v", s)
	}
}

func TestSkipLastBreakCompletesSession(t *testing.T) {
	h := start(t, 1)
	h.advance(testFocus)
	h.advance(4 * time.Second)
	h.must(h.r.Skip())
	if err := h.wait(); err != nil {
		t.Fatalf("Run = %v", err)
	}
	s := h.summary()
	want := Summary{Rounds: 1, Focus: testFocus, Break: 4 * time.Second, Reason: ReasonCompleted}
	if s != want {
		t.Fatalf("summary = %+v, want %+v", s, want)
	}
}

func TestSkipWhilePausedStaysPausedOnNextPhase(t *testing.T) {
	h := start(t, 1)
	h.advance(5 * time.Second)
	h.must(h.r.Pause())
	h.must(h.r.Skip())
	st := h.r.State()
	if st.Phase != PhaseBreak || !st.Paused || st.Remaining != testRest {
		t.Fatalf("state = %+v", st)
	}
	h.clk.Advance(time.Hour)
	h.r.State()
	h.expectLog("session-started phase-started:focus1 cue-fired:start paused skipped phase-started:break1")
	h.must(h.r.Resume())
	h.advance(testRest)
	if err := h.wait(); err != nil {
		t.Fatal(err)
	}
	s := h.summary()
	if s.Focus != 5*time.Second || s.Break != testRest || s.Rounds != 0 || s.Reason != ReasonCompleted {
		t.Fatalf("summary = %+v", s)
	}
}

func TestSkipWhilePausedOnFocusPlaysStartChimeOnResume(t *testing.T) {
	h := start(t, 2)
	h.must(h.r.Pause())
	h.must(h.r.Skip()) // break 1, paused
	h.must(h.r.Skip()) // focus 2, paused
	h.must(h.r.Resume())
	if !strings.HasSuffix(h.rec.log(), "phase-started:focus2 resumed cue-fired:start") {
		t.Fatalf("log = %s", h.rec.log())
	}
	h.must(h.r.Stop())
	h.wait()
}

func TestStop(t *testing.T) {
	tests := []struct {
		name  string
		setup func(h *harness)
		want  Summary
	}{
		{"mid-focus", func(h *harness) { h.advance(8 * time.Second) },
			Summary{Focus: 8 * time.Second, Reason: ReasonStopped}},
		{"mid-break", func(h *harness) { h.advance(testFocus + 3*time.Second) },
			Summary{Rounds: 1, Focus: testFocus, Break: 3 * time.Second, Reason: ReasonStopped}},
		{"while paused", func(h *harness) {
			h.advance(6 * time.Second)
			h.must(h.r.Pause())
			h.clk.Advance(time.Hour)
		}, Summary{Focus: 6 * time.Second, Reason: ReasonStopped}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := start(t, 3)
			tc.setup(h)
			h.must(h.r.Stop())
			if err := h.wait(); err != nil {
				t.Fatalf("Run = %v, want nil", err)
			}
			if got := h.summary(); got != tc.want {
				t.Fatalf("summary = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestSummaryExcludesPausedTime(t *testing.T) {
	h := start(t, 1)
	h.advance(4 * time.Second)
	h.must(h.r.Pause())
	h.clk.Advance(10 * time.Minute)
	h.must(h.r.Resume())
	h.advance(testFocus - 4*time.Second)
	h.must(h.r.Stop())
	h.wait()
	s := h.summary()
	if s.Focus != testFocus || s.Rounds != 1 || s.Reason != ReasonStopped {
		t.Fatalf("summary = %+v", s)
	}
}

func TestUnboundedRunsUntilStopped(t *testing.T) {
	h := start(t, 0)
	for i := 0; i < 5; i++ {
		h.advance(testFocus + testRest)
	}
	select {
	case err := <-h.done:
		t.Fatalf("Run ended early: %v", err)
	default:
	}
	if st := h.r.State(); st.Round != 6 || st.Rounds != 0 {
		t.Fatalf("state = %+v", st)
	}
	h.must(h.r.Stop())
	if err := h.wait(); err != nil {
		t.Fatal(err)
	}
	if s := h.summary(); s.Rounds != 5 || s.Reason != ReasonStopped {
		t.Fatalf("summary = %+v", s)
	}
}

func TestContextCancellationReturnsWrappedError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	h := startCtx(t, ctx, 1)
	h.advance(2 * time.Second)
	cancel()
	err := h.wait()
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run = %v, want wrapping context.Canceled", err)
	}
	if err == context.Canceled {
		t.Fatal("error should be wrapped with context")
	}
	if s := h.summary(); s.Reason != ReasonStopped || s.Focus != 2*time.Second {
		t.Fatalf("summary = %+v", s)
	}
}

func TestControlAfterEndReturnsErrNotRunning(t *testing.T) {
	h := start(t, 1)
	h.must(h.r.Stop())
	h.wait()
	for name, call := range map[string]func() error{
		"pause": h.r.Pause, "resume": h.r.Resume, "skip": h.r.Skip, "stop": h.r.Stop,
	} {
		if err := call(); !errors.Is(err, ErrNotRunning) {
			t.Errorf("%s after end = %v, want ErrNotRunning", name, err)
		}
	}
	if st := h.r.State(); st.Phase != PhaseFocus {
		t.Fatalf("final state = %+v", st)
	}
}

func TestRepeatedPauseAndResumeAreNoOps(t *testing.T) {
	h := start(t, 1)
	h.must(h.r.Resume())
	h.must(h.r.Pause())
	h.must(h.r.Pause())
	h.must(h.r.Resume())
	h.expectLog("session-started phase-started:focus1 cue-fired:start paused resumed")
	h.must(h.r.Stop())
	h.wait()
}

func TestRunTwiceFails(t *testing.T) {
	h := start(t, 1)
	if err := h.r.Run(context.Background()); !errors.Is(err, ErrAlreadyRun) {
		t.Fatalf("second Run = %v, want ErrAlreadyRun", err)
	}
	h.must(h.r.Stop())
	h.wait()
}

func TestEmptyPlanCompletesImmediately(t *testing.T) {
	r := NewRunner(NewPlan(testFocus, testRest, -1), 0, clock.NewFake(t0))
	if err := r.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestListenerFuncAdaptsFunction(t *testing.T) {
	var got []EventType
	l := ListenerFunc(func(e Event) { got = append(got, e.Type) })
	l.OnEvent(Event{Type: EventPaused})
	if len(got) != 1 || got[0] != EventPaused {
		t.Fatalf("got %v", got)
	}
}

func TestStringers(t *testing.T) {
	if EventType(99).String() != "unknown" || EndReason(99).String() != "unknown" {
		t.Fatal("unknown values should render as unknown")
	}
}
