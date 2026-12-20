package machine

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/bus"
	"github.com/sboy99/pomi/internal/clock"
)

// recorder collects every event delivered by the bus.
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

// rig runs a machine on a fake clock and a real bus.
type rig struct {
	t       *testing.T
	clk     *clock.Fake
	bus     *bus.Bus[Event]
	rec     *recorder
	m       *Machine
	cancel  context.CancelFunc
	runDone chan error
}

func newRig(t *testing.T, s Settings) *rig {
	t.Helper()
	clk := clock.NewFake(t0)
	b := bus.New(bus.Options[Event]{Buffer: 4096, Droppable: Droppable})
	rec := &recorder{}
	b.Subscribe(rec)
	m, err := New(s, clk, b)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return &rig{t: t, clk: clk, bus: b, rec: rec, m: m}
}

// start runs the machine in a goroutine and waits until it is armed.
func (r *rig) start() {
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	r.runDone = make(chan error, 1)
	go func() { r.runDone <- r.m.Run(ctx) }()
	r.clk.BlockUntil(2)
}

// step advances one second once both timers are armed.
func (r *rig) step() {
	r.clk.BlockUntil(2)
	r.clk.Advance(time.Second)
}

// result waits for Run and flushes the bus.
func (r *rig) result() error {
	r.t.Helper()
	err := <-r.runDone
	r.bus.Close()
	return err
}

func testSettings() Settings {
	s := DefaultSettings()
	s.Lives = 1
	return s
}
