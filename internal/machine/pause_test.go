package machine

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestPauseAndResumeKeepRemainingTimeAndLaterCues(t *testing.T) {
	r := newRig(t, testSettings())
	r.start()
	for range 3 {
		r.step()
	}

	if err := r.m.Pause(); err != nil {
		t.Fatalf("Pause: %v", err)
	}
	r.clk.Advance(10 * time.Minute)
	if err := r.m.Resume(); err != nil {
		t.Fatalf("Resume: %v", err)
	}
	for range 1797 {
		r.step()
	}
	if err := r.result(); err != nil {
		t.Fatalf("Run = %v", err)
	}

	got, paused, resumed := splitPauseEvents(r.rec.all())
	want := []string{"phase:focus", "cue:start"}
	want = append(want, "cue:warn", "cue:countdown", "cue:end",
		"phase:break", "cue:warn", "cue:countdown", "cue:end", "session_ended")
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("cues differ from an uninterrupted session\n got %v\nwant %v", got, want)
	}
	assertPausedState(t, paused.State)
	assertResumedState(t, paused.State, resumed.State)
}

// splitPauseEvents returns the shapes of every event except second_passed,
// paused and resumed, plus the paused and resumed events themselves.
func splitPauseEvents(evs []Event) (shapes []string, paused, resumed Event) {
	for _, e := range evs {
		switch e.Kind {
		case EventSecondPassed:
		case EventPaused:
			paused = e
		case EventResumed:
			resumed = e
		default:
			shapes = append(shapes, shape(e))
		}
	}
	return shapes, paused, resumed
}

func assertPausedState(t *testing.T, s State) {
	t.Helper()
	if s.Status != StatusPaused || s.Elapsed != 3*time.Second ||
		!s.EndsAt.IsZero() || !s.PausedAt.Equal(t0.Add(3*time.Second)) {
		t.Fatalf("paused state = %+v", s)
	}
}

func assertResumedState(t *testing.T, paused, resumed State) {
	t.Helper()
	resumeAt := t0.Add(3*time.Second + 10*time.Minute)
	if resumed.Status != StatusRunning || resumed.Remaining != paused.Remaining ||
		!resumed.EndsAt.Equal(resumeAt.Add(paused.Remaining)) || !resumed.PausedAt.IsZero() {
		t.Fatalf("resumed state = %+v", resumed)
	}
}

func TestPauseTwiceReturnsErrAlreadyPaused(t *testing.T) {
	r := newRig(t, testSettings())
	r.start()
	if err := r.m.Pause(); err != nil {
		t.Fatalf("Pause: %v", err)
	}

	err := r.m.Pause()

	if !errors.Is(err, ErrAlreadyPaused) {
		t.Fatalf("second Pause = %v, want ErrAlreadyPaused", err)
	}
	r.cancel()
	_ = r.result()
}

func TestResumeWhileRunningReturnsErrNotPaused(t *testing.T) {
	r := newRig(t, testSettings())
	r.start()

	err := r.m.Resume()

	if !errors.Is(err, ErrNotPaused) {
		t.Fatalf("Resume = %v, want ErrNotPaused", err)
	}
	r.cancel()
	_ = r.result()
}

func TestCommandsBeforeRunReturnErrNotRunning(t *testing.T) {
	r := newRig(t, testSettings())

	if err := r.m.Pause(); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("Pause = %v, want ErrNotRunning", err)
	}
	if err := r.m.Resume(); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("Resume = %v, want ErrNotRunning", err)
	}
}

func TestCommandsAfterRunEndsReturnErrNotRunning(t *testing.T) {
	r := newRig(t, testSettings())
	r.start()
	r.cancel()
	_ = r.result()

	if err := r.m.Pause(); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("Pause = %v, want ErrNotRunning", err)
	}
}

func TestPauseFiresCuesAlreadyDueBeforeFreezing(t *testing.T) {
	settings := testSettings()
	settings.Preset.Focus = time.Minute
	settings.Warn = 58 * time.Second
	r := newRig(t, settings)
	r.m.startPhase()
	r.clk.Advance(2 * time.Second)

	err := r.m.handlePause()

	if err != nil {
		t.Fatalf("handlePause: %v", err)
	}
	r.bus.Close()
	var warns int
	for _, e := range r.rec.all() {
		if e.Kind == EventCueFired && e.Cue == CueWarn {
			warns++
		}
	}
	if warns != 1 {
		t.Fatalf("warn cues fired before pause = %d, want 1", warns)
	}
}
