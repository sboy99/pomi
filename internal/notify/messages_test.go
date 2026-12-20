package notify

import (
	"errors"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

// useZone makes time.Local a fixed UTC+2 zone for the test.
func useZone(t *testing.T) {
	t.Helper()
	orig := time.Local
	time.Local = time.FixedZone("test", 2*3600)
	t.Cleanup(func() { time.Local = orig })
}

func phaseEvent(kind machine.PhaseKind, length time.Duration, life, lives int, endsAt time.Time) machine.Event {
	return machine.Event{
		Kind: machine.EventPhaseStarted,
		State: machine.State{
			Phase: machine.Phase{Kind: kind, Length: length, Life: life},
			Life:  life, Lives: lives, EndsAt: endsAt,
		},
	}
}

func TestMessageForPhaseStart(t *testing.T) {
	useZone(t)
	endsAt := time.Date(2026, 1, 2, 13, 4, 0, 0, time.UTC) // 3:04 PM at UTC+2
	tests := []struct {
		name string
		ev   machine.Event
		want Notification
	}{
		{"focus with lives", phaseEvent(machine.PhaseFocus, 25*time.Minute, 2, 4, endsAt),
			Notification{"Pomo 2 of 4 · Pomi is hunting", "Focus for 25 min. Done at 3:04 PM."}},
		{"focus open-ended", phaseEvent(machine.PhaseFocus, 90*time.Minute, 3, 0, endsAt),
			Notification{"Pomo 3 · Pomi is hunting", "Focus for 1 h 30 min. Done at 3:04 PM."}},
		{"break", phaseEvent(machine.PhaseBreak, 5*time.Minute, 2, 4, endsAt),
			Notification{"Doro time · Pomi is napping", "Break for 5 min. Back at 3:04 PM."}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok, err := messageFor(tt.ev)
			if err != nil || !ok || got != tt.want {
				t.Fatalf("got %+v, %v, %v; want %+v", got, ok, err, tt.want)
			}
		})
	}
}

func TestMessageForIgnoresOtherEvents(t *testing.T) {
	for _, k := range []machine.EventKind{
		machine.EventPaused, machine.EventResumed, machine.EventSkipped, machine.EventSecondPassed,
	} {
		if _, ok, _ := messageFor(machine.Event{Kind: k}); ok {
			t.Errorf("%s produced a notification", k)
		}
	}
	for _, c := range []machine.CueKind{machine.CueStart, machine.CueTick, machine.CueCountdown, machine.CueEnd} {
		if _, ok, _ := messageFor(machine.Event{Kind: machine.EventCueFired, Cue: c}); ok {
			t.Errorf("cue %s produced a notification", c)
		}
	}
}

func TestFormatLength(t *testing.T) {
	tests := map[time.Duration]string{
		45 * time.Second: "45 sec", 0: "0 sec", time.Minute: "1 min",
		25 * time.Minute: "25 min", time.Hour: "1 h", 90 * time.Minute: "1 h 30 min",
	}
	for d, want := range tests {
		if got := formatLength(d); got != want {
			t.Errorf("formatLength(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestFormatClockUsesLocalTime(t *testing.T) {
	useZone(t)
	if got := formatClock(time.Date(2026, 1, 2, 1, 5, 0, 0, time.UTC)); got != "3:05 AM" {
		t.Errorf("got %q", got)
	}
}

func warnEvent(kind machine.PhaseKind, remaining time.Duration) machine.Event {
	return machine.Event{
		Kind: machine.EventCueFired,
		Cue:  machine.CueWarn,
		State: machine.State{
			Phase:     machine.Phase{Kind: kind},
			Remaining: remaining,
		},
	}
}

func TestMessageForWarn(t *testing.T) {
	tests := []struct {
		name string
		ev   machine.Event
		want Notification
	}{
		{"focus 30s", warnEvent(machine.PhaseFocus, 30*time.Second),
			Notification{"30 seconds left", "Pomi’s whiskers are twitching. Break soon."}},
		{"focus 1 min", warnEvent(machine.PhaseFocus, time.Minute),
			Notification{"1 minute left", "Pomi’s whiskers are twitching. Break soon."}},
		{"break 2 min", warnEvent(machine.PhaseBreak, 2*time.Minute),
			Notification{"2 minutes left", "Pomi is stretching. Focus soon."}},
		{"break 1 sec", warnEvent(machine.PhaseBreak, time.Second),
			Notification{"1 second left", "Pomi is stretching. Focus soon."}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok, err := messageFor(tt.ev)
			if err != nil || !ok || got != tt.want {
				t.Fatalf("got %+v, %v, %v; want %+v", got, ok, err, tt.want)
			}
		})
	}
}

func TestFormatRemaining(t *testing.T) {
	tests := map[time.Duration]string{
		30 * time.Second: "30 seconds", time.Second: "1 second",
		time.Minute: "1 minute", 2 * time.Minute: "2 minutes",
		90 * time.Second: "2 minutes",
	}
	for d, want := range tests {
		if got := formatRemaining(d); got != want {
			t.Errorf("formatRemaining(%v) = %q, want %q", d, got, want)
		}
	}
}

func endEvent(kind machine.PhaseKind, life, lives int, remaining time.Duration) machine.Event {
	return machine.Event{
		Kind: machine.EventSessionEnded,
		State: machine.State{
			Phase: machine.Phase{Kind: kind},
			Life:  life, Lives: lives, Remaining: remaining,
		},
	}
}

func TestMessageForSessionEnded(t *testing.T) {
	done := Notification{"Session done", "All 3 lives done. Nice hunting!"}
	tests := []struct {
		name string
		ev   machine.Event
		want Notification
	}{
		{"all lives done", endEvent(machine.PhaseBreak, 3, 3, 0), done},
		{"stopped in focus of last life", endEvent(machine.PhaseFocus, 3, 3, 0),
			Notification{"Session stopped", "Stopped during life 3 of 3."}},
		{"stopped in break with time left", endEvent(machine.PhaseBreak, 3, 3, time.Second),
			Notification{"Session stopped", "Stopped during life 3 of 3."}},
		{"stopped early", endEvent(machine.PhaseBreak, 1, 3, 0),
			Notification{"Session stopped", "Stopped during life 1 of 3."}},
		{"open-ended", endEvent(machine.PhaseBreak, 4, 0, 0),
			Notification{"Session stopped", "Stopped after 4 lives."}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok, err := messageFor(tt.ev)
			if err != nil || !ok || got != tt.want {
				t.Fatalf("got %+v, %v, %v; want %+v", got, ok, err, tt.want)
			}
		})
	}
}

func TestMessageForReportsUnknownPhase(t *testing.T) {
	bogus := machine.PhaseKind("bogus")
	events := []machine.Event{
		phaseEvent(bogus, time.Minute, 1, 1, time.Time{}),
		{Kind: machine.EventCueFired, Cue: machine.CueWarn, State: machine.State{Phase: machine.Phase{Kind: bogus}}},
	}
	for _, ev := range events {
		if _, ok, err := messageFor(ev); ok || !errors.Is(err, errUnknownPhase) {
			t.Errorf("%s: ok=%v err=%v; want errUnknownPhase", ev.Kind, ok, err)
		}
	}
}

func TestMessengerReportsUnknownPhase(t *testing.T) {
	var got error
	m := NewMessenger(&recordingNotifier{}, MessengerOptions{OnError: func(err error) { got = err }})
	m.OnEvent(phaseEvent(machine.PhaseKind("bogus"), time.Minute, 1, 1, time.Time{}))
	if !errors.Is(got, errUnknownPhase) {
		t.Fatalf("OnError got %v", got)
	}
}
