package app

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/clock"
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
	"github.com/sboy99/pomi/internal/notify"
	"github.com/sboy99/pomi/internal/sound"
)

// runTimeout bounds how long tests wait for a session to return.
const runTimeout = 5 * time.Second

type fakePlayer struct {
	mu     sync.Mutex
	played []sound.Sound
}

func (p *fakePlayer) Play(s sound.Sound) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.played = append(p.played, s)
	return nil
}

func (p *fakePlayer) count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.played)
}

type fakeNotifier struct {
	mu   sync.Mutex
	seen []notify.Notification
}

func (n *fakeNotifier) Notify(x notify.Notification) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.seen = append(n.seen, x)
	return nil
}

func (n *fakeNotifier) count() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.seen)
}

type eventLog struct {
	mu     sync.Mutex
	events []machine.Event
}

func (l *eventLog) OnEvent(e machine.Event) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, e)
}

func (l *eventLog) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.events)
}

type outcome struct {
	player   *fakePlayer
	notifier *fakeNotifier
	extra    *eventLog
	err      error
}

// runAndStop starts a session on a fake clock, stops it and returns once Run has returned.
func runAndStop(t *testing.T, opts config.Options) outcome {
	t.Helper()
	settings := machine.DefaultSettings()
	settings.Lives = 1
	o := outcome{player: &fakePlayer{}, notifier: &fakeNotifier{}, extra: &eventLog{}}
	clk := clock.NewFake(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))
	s, err := newSession(settings, opts, clk, o.player, o.notifier, o.extra)
	if err != nil {
		t.Fatalf("newSession: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Run(context.Background()) }()
	clk.BlockUntil(2)
	if _, err := s.Machine.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	select {
	case o.err = <-done:
	case <-time.After(runTimeout):
		t.Fatal("Run did not return")
	}
	return o
}

func TestRunClosesBusAfterMachineEndsSoListenersDrain(t *testing.T) {
	o := runAndStop(t, config.Options{})
	if o.err != nil {
		t.Fatalf("Run: %v", o.err)
	}
	if o.extra.count() == 0 {
		t.Fatal("extra listener received no events after Run returned")
	}
}

func TestBellIsAlwaysSubscribed(t *testing.T) {
	o := runAndStop(t, config.Options{NoNotify: true})
	if o.player.count() == 0 {
		t.Fatal("bell played nothing")
	}
}

func TestHushSilencesBell(t *testing.T) {
	o := runAndStop(t, config.Options{Hush: true})
	if got := o.player.count(); got != 0 {
		t.Fatalf("hushed bell played %d sounds", got)
	}
}

func TestMessengerSubscribedWhenNotificationsEnabled(t *testing.T) {
	o := runAndStop(t, config.Options{})
	if o.notifier.count() == 0 {
		t.Fatal("no notifications shown")
	}
}

func TestNoNotifySkipsMessenger(t *testing.T) {
	o := runAndStop(t, config.Options{NoNotify: true})
	if got := o.notifier.count(); got != 0 {
		t.Fatalf("got %d notifications with NoNotify", got)
	}
}

func TestNewSessionRejectsInvalidSettings(t *testing.T) {
	_, err := NewSession(machine.Settings{}, config.Options{})
	if err == nil {
		t.Fatal("expected error for invalid settings")
	}
}

func TestRunReturnsNilWhenContextCancelled(t *testing.T) {
	settings := machine.DefaultSettings()
	clk := clock.NewFake(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))
	log := &eventLog{}
	s, err := newSession(settings, config.Options{NoNotify: true}, clk, &fakePlayer{}, &fakeNotifier{}, log)
	if err != nil {
		t.Fatalf("newSession: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx) }()
	clk.BlockUntil(2)
	cancel()
	select {
	case err = <-done:
	case <-time.After(runTimeout):
		t.Fatal("Run did not return")
	}
	if err != nil {
		t.Fatalf("Run after cancel = %v, want nil", err)
	}
}

func TestSoundSwitchOffSilencesBell(t *testing.T) {
	o := runAndStop(t, config.Options{Sound: config.NewSwitch(false)})
	if got := o.player.count(); got != 0 {
		t.Fatalf("bell played %d sounds with the sound switch off", got)
	}
}

func TestNotificationSwitchOffSilencesMessenger(t *testing.T) {
	o := runAndStop(t, config.Options{Notifications: config.NewSwitch(false)})
	if got := o.notifier.count(); got != 0 {
		t.Fatalf("messenger showed %d notifications with the switch off", got)
	}
}
