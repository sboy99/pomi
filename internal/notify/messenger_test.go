package notify

import (
	"errors"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
)

type recordingNotifier struct {
	got []Notification
	err error
}

func (r *recordingNotifier) Notify(n Notification) error {
	r.got = append(r.got, n)
	return r.err
}

func TestMessengerNotifiesOnPhaseStart(t *testing.T) {
	useZone(t)
	rec := &recordingNotifier{}
	m := NewMessenger(rec, MessengerOptions{})

	m.OnEvent(phaseEvent(machine.PhaseBreak, 5*time.Minute, 1, 2, time.Date(2026, 1, 2, 13, 4, 0, 0, time.UTC)))

	want := Notification{"Doro time · Pomi is napping", "Break for 5 min. Back at 3:04 PM."}
	if len(rec.got) != 1 || rec.got[0] != want {
		t.Fatalf("got %+v", rec.got)
	}
}

func TestMessengerSkipsEventsWithoutMessage(t *testing.T) {
	rec := &recordingNotifier{}
	NewMessenger(rec, MessengerOptions{}).OnEvent(machine.Event{Kind: machine.EventSecondPassed})
	if len(rec.got) != 0 {
		t.Fatalf("notifier called: %+v", rec.got)
	}
}

func TestMessengerReportsNotifierError(t *testing.T) {
	boom := errors.New("boom")
	var reported error
	m := NewMessenger(&recordingNotifier{err: boom}, MessengerOptions{OnError: func(e error) { reported = e }})
	m.OnEvent(phaseEvent(machine.PhaseFocus, time.Minute, 1, 1, time.Now()))
	if !errors.Is(reported, boom) {
		t.Fatalf("reported %v", reported)
	}
}

func TestMessengerToleratesErrorWithoutOnError(_ *testing.T) {
	m := NewMessenger(&recordingNotifier{err: errors.New("x")}, MessengerOptions{})
	m.OnEvent(phaseEvent(machine.PhaseFocus, time.Minute, 1, 1, time.Now()))
}

func TestNewNotifierFallsBackToNoop(t *testing.T) {
	n := newNotifier(func(string) (string, error) { return "", errors.New("missing") }, nil)
	if err := n.Notify(Notification{Title: "t"}); err != nil {
		t.Fatal(err)
	}
}

func TestMessengerNotifiesOnWarn(t *testing.T) {
	rec := &recordingNotifier{}
	NewMessenger(rec, MessengerOptions{}).OnEvent(warnEvent(machine.PhaseFocus, 30*time.Second))
	want := Notification{"30 seconds left", "Pomi’s whiskers are twitching. Break soon."}
	if len(rec.got) != 1 || rec.got[0] != want {
		t.Fatalf("got %+v", rec.got)
	}
}

func TestMessengerNotifiesOnSessionEnded(t *testing.T) {
	rec := &recordingNotifier{}
	NewMessenger(rec, MessengerOptions{}).OnEvent(endEvent(machine.PhaseBreak, 2, 2, 0))
	want := Notification{"Session done", "All 2 lives done. Nice hunting!"}
	if len(rec.got) != 1 || rec.got[0] != want {
		t.Fatalf("got %+v", rec.got)
	}
}

func TestMessengerSwitchOffShowsNothing(t *testing.T) {
	rec := &recordingNotifier{}
	sw := config.NewSwitch(false)
	m := NewMessenger(rec, MessengerOptions{Switch: sw})
	e := phaseEvent(machine.PhaseBreak, 5*time.Minute, 1, 2, time.Date(2026, 1, 2, 13, 4, 0, 0, time.UTC))

	m.OnEvent(e)
	if len(rec.got) != 0 {
		t.Fatalf("notified %+v with the switch off", rec.got)
	}
	sw.Set(true)
	m.OnEvent(e)
	if len(rec.got) != 1 {
		t.Errorf("got %d notifications after turning the switch on, want 1", len(rec.got))
	}
}
