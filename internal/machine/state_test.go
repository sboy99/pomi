package machine

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)

func focusPhase() Phase {
	return Phase{Kind: PhaseFocus, Length: 25 * time.Minute, Life: 2}
}

func assertInvariant(t *testing.T, s State) {
	t.Helper()
	if s.Elapsed+s.Remaining != s.Phase.Length {
		t.Fatalf("elapsed %v + remaining %v != length %v", s.Elapsed, s.Remaining, s.Phase.Length)
	}
}

func TestStateZeroIsIdle(t *testing.T) {
	var s State
	if s.Status != StatusIdle && s.Status != "" {
		t.Fatalf("status = %q", s.Status)
	}
	if !s.EndsAt.IsZero() || !s.PausedAt.IsZero() {
		t.Fatal("idle state must have zero EndsAt and PausedAt")
	}
}

func TestBeginStartsRunningPhase(t *testing.T) {
	s := State{}.begin(focusPhase(), 4, t0)

	if s.Status != StatusRunning || s.Life != 2 || s.Lives != 4 {
		t.Fatalf("got %+v", s)
	}
	if s.Elapsed != 0 || s.Remaining != 25*time.Minute {
		t.Fatalf("elapsed %v remaining %v", s.Elapsed, s.Remaining)
	}
	if want := t0.Add(25 * time.Minute); !s.EndsAt.Equal(want) {
		t.Fatalf("EndsAt = %v, want %v", s.EndsAt, want)
	}
	if !s.PausedAt.IsZero() {
		t.Fatal("PausedAt must be zero while running")
	}
	assertInvariant(t, s)
}

func TestAdvanceDerivesElapsedFromClock(t *testing.T) {
	s := State{}.begin(focusPhase(), 4, t0).advance(t0.Add(7 * time.Second))

	if s.Elapsed != 7*time.Second || s.Remaining != 25*time.Minute-7*time.Second {
		t.Fatalf("elapsed %v remaining %v", s.Elapsed, s.Remaining)
	}
	assertInvariant(t, s)
}

func TestAdvanceClampsAtPhaseLength(t *testing.T) {
	s := State{}.begin(focusPhase(), 4, t0).advance(t0.Add(time.Hour))

	if s.Elapsed != 25*time.Minute || s.Remaining != 0 {
		t.Fatalf("elapsed %v remaining %v", s.Elapsed, s.Remaining)
	}
	assertInvariant(t, s)
}

func TestPauseFreezesElapsedAndClearsEndsAt(t *testing.T) {
	pausedAt := t0.Add(10 * time.Second)
	s := State{}.begin(focusPhase(), 4, t0).pause(pausedAt)

	if s.Status != StatusPaused || !s.PausedAt.Equal(pausedAt) || !s.EndsAt.IsZero() {
		t.Fatalf("got %+v", s)
	}
	if s.Elapsed != 10*time.Second {
		t.Fatalf("elapsed = %v", s.Elapsed)
	}
	assertInvariant(t, s)
}

func TestAdvanceWhilePausedDoesNotChangeElapsed(t *testing.T) {
	s := State{}.begin(focusPhase(), 4, t0).pause(t0.Add(10 * time.Second)).
		advance(t0.Add(10 * time.Minute))

	if s.Elapsed != 10*time.Second {
		t.Fatalf("elapsed = %v", s.Elapsed)
	}
	assertInvariant(t, s)
}

func TestResumeExcludesPausedTime(t *testing.T) {
	resumeAt := t0.Add(10*time.Minute + 10*time.Second)
	s := State{}.begin(focusPhase(), 4, t0).pause(t0.Add(10 * time.Second)).resume(resumeAt)

	if s.Status != StatusRunning || !s.PausedAt.IsZero() {
		t.Fatalf("got %+v", s)
	}
	if want := resumeAt.Add(25*time.Minute - 10*time.Second); !s.EndsAt.Equal(want) {
		t.Fatalf("EndsAt = %v, want %v", s.EndsAt, want)
	}
	s = s.advance(resumeAt.Add(5 * time.Second))
	if s.Elapsed != 15*time.Second {
		t.Fatalf("elapsed = %v", s.Elapsed)
	}
	assertInvariant(t, s)
}

func TestFinishedStateKeepsEndsAtZero(t *testing.T) {
	s := State{}.begin(focusPhase(), 4, t0).finish()

	if s.Status != StatusDone || !s.EndsAt.IsZero() || !s.PausedAt.IsZero() {
		t.Fatalf("got %+v", s)
	}
}

func TestMutatorsDoNotModifyReceiver(t *testing.T) {
	orig := State{}.begin(focusPhase(), 4, t0)
	_ = orig.pause(t0.Add(time.Second))
	_ = orig.advance(t0.Add(time.Second))

	if orig.Status != StatusRunning || orig.Elapsed != 0 {
		t.Fatalf("receiver mutated: %+v", orig)
	}
}

func TestDroppableOnlyForSecondPassed(t *testing.T) {
	kinds := []EventKind{EventPhaseStarted, EventCueFired, EventPaused, EventResumed,
		EventSkipped, EventSecondPassed, EventSessionEnded}
	for _, k := range kinds {
		got := Droppable(Event{Kind: k})
		if want := k == EventSecondPassed; got != want {
			t.Errorf("Droppable(%s) = %v, want %v", k, got, want)
		}
	}
}

func TestStatusIsValid(t *testing.T) {
	for _, s := range []Status{StatusIdle, StatusRunning, StatusPaused, StatusDone} {
		if !s.IsValid() {
			t.Errorf("status %q reported invalid", s)
		}
	}
	if Status("bogus").IsValid() {
		t.Error("unknown status reported valid")
	}
}

func TestStatusValuesAreSpelledAsSpecified(t *testing.T) {
	got := []Status{StatusIdle, StatusRunning, StatusPaused, StatusDone}
	want := []string{"idle", "running", "paused", "done"}
	for i := range want {
		if string(got[i]) != want[i] {
			t.Errorf("value %d = %q, want %q", i, got[i], want[i])
		}
	}
}
