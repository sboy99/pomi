package machine

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

// shape renders an event without second_passed for sequence assertions.
func shape(e Event) string {
	switch e.Kind {
	case EventCueFired:
		return "cue:" + string(e.Cue)
	case EventPhaseStarted:
		return "phase:" + string(e.State.Phase.Kind)
	default:
		return string(e.Kind)
	}
}

func TestKittenSessionEmitsExpectedEvents(t *testing.T) {
	r := newRig(t, testSettings())
	r.start()
	for range 1800 {
		r.step()
	}
	if err := r.result(); err != nil {
		t.Fatalf("Run = %v", err)
	}

	var got []string
	seconds := 0
	for _, e := range r.rec.all() {
		if e.Kind == EventSecondPassed {
			seconds++
			continue
		}
		got = append(got, shape(e))
	}
	want := []string{"phase:focus", "cue:start"}
	for range 10 {
		want = append(want, "cue:tick")
	}
	want = append(want, "cue:warn", "cue:countdown", "cue:end",
		"phase:break", "cue:warn", "cue:countdown", "cue:end", "session_ended")
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("events\n got %v\nwant %v", got, want)
	}
	if seconds != 1798 {
		t.Fatalf("second_passed = %d, want 1798", seconds)
	}
}

func TestEventsCarryStateCopyAndClockTime(t *testing.T) {
	r := newRig(t, testSettings())
	r.start()
	for range 3 {
		r.step()
	}
	r.cancel()
	_ = r.result()

	evs := r.rec.all()
	last := evs[len(evs)-1]
	if last.Kind != EventSessionEnded || last.State.Status != StatusDone {
		t.Fatalf("last = %+v", last)
	}
	for _, e := range evs {
		if e.Kind == EventSecondPassed && !e.At.Equal(t0.Add(e.State.Elapsed)) {
			t.Fatalf("second at %v with elapsed %v", e.At, e.State.Elapsed)
		}
	}
	first := evs[0]
	if first.Kind != EventPhaseStarted || first.State.Elapsed != 0 || !first.At.Equal(t0) {
		t.Fatalf("first = %+v", first)
	}
}

func TestContextCancelEndsRunAndPublishesSessionEndedOnce(t *testing.T) {
	r := newRig(t, testSettings())
	r.start()
	r.step()

	r.cancel()
	err := r.result()

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run = %v, want context.Canceled", err)
	}
	ended := 0
	for _, e := range r.rec.all() {
		if e.Kind == EventSessionEnded {
			ended++
		}
	}
	if ended != 1 {
		t.Fatalf("session_ended published %d times", ended)
	}
}

func TestRunTwiceReturnsAlreadyRunning(t *testing.T) {
	r := newRig(t, testSettings())
	r.start()

	err := r.m.Run(context.Background())

	if !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("second Run = %v, want ErrAlreadyRunning", err)
	}
	r.cancel()
	_ = r.result()
}

func TestNewRejectsInvalidSettings(t *testing.T) {
	s := testSettings()
	s.Lives = -1
	r := newRig(t, testSettings())
	if _, err := New(s, r.clk, r.bus); !errors.Is(err, ErrInvalidSettings) {
		t.Fatalf("New = %v, want ErrInvalidSettings", err)
	}
}
