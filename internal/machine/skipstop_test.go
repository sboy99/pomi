package machine

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

// shapesWithout returns event shapes minus the given kind.
func shapesWithout(evs []Event, skip EventKind) []string {
	var out []string
	for _, e := range evs {
		if e.Kind != skip {
			out = append(out, shape(e))
		}
	}
	return out
}

func TestSkipMidFocusDropsFocusCuesAndStartsBreakAtOnce(t *testing.T) {
	r := newRig(t, testSettings())
	r.start()
	for range 3 {
		r.step()
	}

	if err := r.m.Skip(); err != nil {
		t.Fatalf("Skip: %v", err)
	}
	st, err := r.m.State()
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	r.clk.Advance(PresetShort.Focus)
	if err := r.result(); err != nil {
		t.Fatalf("Run = %v", err)
	}

	got := shapesWithout(r.rec.all(), EventSecondPassed)
	want := []string{"phase:focus", "cue:start", "skipped", "phase:break",
		"cue:warn", "cue:countdown", "cue:end", "session_ended"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("events\n got %v\nwant %v", got, want)
	}
	if st.Status != StatusRunning || st.Phase.Kind != PhaseBreak || st.Elapsed != 0 {
		t.Fatalf("state after skip = %+v", st)
	}
}

func TestSkipWhilePausedStartsNextPhaseRunning(t *testing.T) {
	r := newRig(t, testSettings())
	r.start()
	if err := r.m.Pause(); err != nil {
		t.Fatalf("Pause: %v", err)
	}

	if err := r.m.Skip(); err != nil {
		t.Fatalf("Skip: %v", err)
	}

	st, _ := r.m.State()
	if st.Status != StatusRunning || st.Phase.Kind != PhaseBreak {
		t.Fatalf("state = %+v", st)
	}
	r.cancel()
	_ = r.result()
}

func TestSkippingLastPhaseFinishesSession(t *testing.T) {
	r := newRig(t, testSettings())
	r.start()
	if err := r.m.Skip(); err != nil {
		t.Fatalf("Skip focus: %v", err)
	}

	if err := r.m.Skip(); err != nil {
		t.Fatalf("Skip break: %v", err)
	}

	if err := r.result(); err != nil {
		t.Fatalf("Run = %v", err)
	}
	got := shapesWithout(r.rec.all(), EventSecondPassed)
	want := []string{"phase:focus", "cue:start", "skipped", "phase:break",
		"skipped", "session_ended"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("events\n got %v\nwant %v", got, want)
	}
}

func TestStopReturnsFinalStateAndRunReturnsNil(t *testing.T) {
	r := newRig(t, testSettings())
	r.start()
	r.step()

	st, err := r.m.Stop()

	if err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if st.Status != StatusDone {
		t.Fatalf("final state = %+v", st)
	}
	if err := r.result(); err != nil {
		t.Fatalf("Run = %v", err)
	}
	got := shapesWithout(r.rec.all(), EventSecondPassed)
	want := []string{"phase:focus", "cue:start", "session_ended"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("events\n got %v\nwant %v", got, want)
	}
}

func TestStopWhilePausedFinishes(t *testing.T) {
	r := newRig(t, testSettings())
	r.start()
	if err := r.m.Pause(); err != nil {
		t.Fatalf("Pause: %v", err)
	}

	st, err := r.m.Stop()

	if err != nil || st.Status != StatusDone {
		t.Fatalf("Stop = %+v, %v", st, err)
	}
	if err := r.result(); err != nil {
		t.Fatalf("Run = %v", err)
	}
}

func TestStateReturnsCopyAndPublishesNothing(t *testing.T) {
	r := newRig(t, testSettings())
	r.start()
	r.clk.Advance(time.Second)
	r.clk.BlockUntil(2)
	before, _ := r.m.State()
	r.clk.Advance(2 * time.Second)
	after, _ := r.m.State()
	r.cancel()
	_ = r.result()

	if before.Status != StatusRunning || after.Elapsed <= before.Elapsed {
		t.Fatalf("before %+v after %+v", before, after)
	}
	for _, e := range r.rec.all() {
		if e.Kind == EventSkipped || e.Kind == EventPaused {
			t.Fatalf("unexpected event %v", e.Kind)
		}
	}
}

func TestSkipStopStateBeforeAndAfterRunReturnErrNotRunning(t *testing.T) {
	r := newRig(t, testSettings())
	check := func(when string) {
		t.Helper()
		if err := r.m.Skip(); !errors.Is(err, ErrNotRunning) {
			t.Fatalf("%s Skip = %v", when, err)
		}
		if _, err := r.m.Stop(); !errors.Is(err, ErrNotRunning) {
			t.Fatalf("%s Stop = %v", when, err)
		}
		if _, err := r.m.State(); !errors.Is(err, ErrNotRunning) {
			t.Fatalf("%s State = %v", when, err)
		}
	}
	check("before")
	r.start()
	r.cancel()
	_ = r.result()
	check("after")
}

func TestSkipAndStopRejectNonActiveStatus(t *testing.T) {
	m := &Machine{}
	if err := m.handleSkip(); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("handleSkip = %v", err)
	}
	if err := m.handleStop(new(State)); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("handleStop = %v", err)
	}
}

func TestSessionEndedMarksStopOnlyWhenStopped(t *testing.T) {
	stopped := newRig(t, testSettings())
	stopped.start()
	if _, err := stopped.m.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	_ = stopped.result()
	if !lastOfKind(stopped.rec.all(), EventSessionEnded).Stopped {
		t.Error("session_ended after Stop should be marked Stopped")
	}

	natural := newRig(t, testSettings())
	natural.start()
	natural.clk.Advance(PresetShort.Focus)
	natural.clk.BlockUntil(2)
	natural.clk.Advance(PresetShort.Break)
	_ = natural.result()
	if lastOfKind(natural.rec.all(), EventSessionEnded).Stopped {
		t.Error("session_ended after the plan finished must not be marked Stopped")
	}
}

func lastOfKind(evs []Event, k EventKind) Event {
	var out Event
	for _, e := range evs {
		if e.Kind == k {
			out = e
		}
	}
	return out
}

func TestStateCarriesConfiguredWarn(t *testing.T) {
	s := testSettings()
	s.Warn = 17 * time.Second
	r := newRig(t, s)
	r.start()
	st, err := r.m.State()
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if st.Warn != 17*time.Second {
		t.Errorf("State.Warn = %v, want 17s", st.Warn)
	}
	_, _ = r.m.Stop()
	_ = r.result()
}
