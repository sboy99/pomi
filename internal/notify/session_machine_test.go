package notify

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/bus"
	"github.com/sboy99/pomi/internal/clock"
	"github.com/sboy99/pomi/internal/machine"
)

// lockedNotifier records notifications; the bus delivers on its own goroutine.
type lockedNotifier struct {
	mu  sync.Mutex
	got []Notification
}

func (l *lockedNotifier) Notify(n Notification) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.got = append(l.got, n)
	return nil
}

func (l *lockedNotifier) all() []Notification {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]Notification(nil), l.got...)
}

// runSession drives a real one-life machine to the end on a fake clock and
// returns every notification the Messenger showed.
func runSession(t *testing.T, cancelAfter int) []Notification {
	t.Helper()
	settings := machine.DefaultSettings()
	settings.Lives = 1
	clk := clock.NewFake(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))
	b := bus.New(bus.Options[machine.Event]{Buffer: 4096, Droppable: machine.Droppable})
	notifier := &lockedNotifier{}
	b.Subscribe(NewMessenger(notifier, MessengerOptions{}))
	m, err := machine.New(settings, clk, b)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- m.Run(ctx) }()
	clk.BlockUntil(2)

	total := int((settings.Preset.Focus + settings.Preset.Break) / time.Second)
	steps := total
	if cancelAfter > 0 {
		steps = cancelAfter
	}
	for range steps {
		clk.BlockUntil(2)
		clk.Advance(time.Second)
	}
	if cancelAfter > 0 {
		cancel()
	}
	if err := <-done; cancelAfter == 0 && err != nil {
		t.Fatalf("Run: %v", err)
	}
	cancel()
	b.Close()
	return notifier.all()
}

func TestMessengerAnnouncesSessionDoneWhenRealMachineCompletes(t *testing.T) {
	got := runSession(t, 0)

	last := got[len(got)-1]
	if last.Title != "Session done" || last.Body != "All 1 lives done. Nice hunting!" {
		t.Fatalf("last notification = %+v", last)
	}
}

func TestMessengerAnnouncesStoppedWhenRealMachineIsCancelledInFinalBreak(t *testing.T) {
	focusSeconds := int(machine.PresetShort.Focus / time.Second)
	got := runSession(t, focusSeconds+60)

	last := got[len(got)-1]
	if last.Title != "Session stopped" || last.Body != "Stopped during life 1 of 1." {
		t.Fatalf("last notification = %+v", last)
	}
}
