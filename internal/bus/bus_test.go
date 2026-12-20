package bus_test

import (
	"sync"
	"testing"

	"github.com/sboy99/pomi/internal/bus"
)

// recorder is a Listener[int] that records every event it receives.
type recorder struct {
	mu   sync.Mutex
	seen []int
}

func (r *recorder) OnEvent(e int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seen = append(r.seen, e)
}

func (r *recorder) events() []int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]int(nil), r.seen...)
}

func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func sequence(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func TestPreservesOrderPerSubscriber(t *testing.T) {
	b := bus.New(bus.Options[int]{})
	r := &recorder{}
	b.Subscribe(r)

	want := sequence(500)
	for _, e := range want {
		b.Publish(e)
	}
	b.Close()

	if got := r.events(); !equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFansOutToAllSubscribers(t *testing.T) {
	b := bus.New(bus.Options[int]{})
	recs := []*recorder{{}, {}, {}}
	for _, r := range recs {
		b.Subscribe(r)
	}

	want := sequence(100)
	for _, e := range want {
		b.Publish(e)
	}
	b.Close()

	for i, r := range recs {
		if got := r.events(); !equal(got, want) {
			t.Fatalf("subscriber %d got %v, want %v", i, got, want)
		}
	}
}

// gate blocks OnEvent until released, signalling when the first event arrives.
type gate struct {
	recorder
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func newGate() *gate {
	return &gate{started: make(chan struct{}), release: make(chan struct{})}
}

func (g *gate) OnEvent(e int) {
	g.once.Do(func() { close(g.started) })
	<-g.release
	g.recorder.OnEvent(e)
}

func TestCloseDrainsQueuedEvents(t *testing.T) {
	b := bus.New(bus.Options[int]{Buffer: 8})
	g := newGate()
	b.Subscribe(g)

	b.Publish(0)
	<-g.started // listener is stuck on event 0; the rest queue up
	for i := 1; i <= 5; i++ {
		b.Publish(i)
	}

	closed := make(chan struct{})
	go func() { b.Close(); close(closed) }()
	close(g.release)
	<-closed

	if got, want := g.events(), sequence(6); !equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestCloseIsIdempotent(_ *testing.T) {
	b := bus.New(bus.Options[int]{})
	b.Subscribe(&recorder{})
	b.Close()
	b.Close()
}

func TestPublishAndSubscribeAfterCloseAreNoOps(t *testing.T) {
	b := bus.New(bus.Options[int]{})
	r := &recorder{}
	b.Subscribe(r)
	b.Publish(1)
	b.Close()

	late := &recorder{}
	b.Subscribe(late)
	b.Publish(2)
	b.Close()

	if got := r.events(); !equal(got, []int{1}) {
		t.Fatalf("got %v, want [1]", got)
	}
	if got := late.events(); len(got) != 0 {
		t.Fatalf("late subscriber got %v, want none", got)
	}
}

func TestDefaultBufferHoldsBurst(t *testing.T) {
	b := bus.New(bus.Options[int]{Buffer: 0})
	g := newGate()
	b.Subscribe(g)

	b.Publish(0)
	<-g.started
	// 64 more fit in the default inbox without blocking the publisher.
	for i := 1; i <= 64; i++ {
		b.Publish(i)
	}
	close(g.release)
	b.Close()

	if got, want := g.events(), sequence(65); !equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// panicker panics on the first event and records the rest.
type panicker struct {
	recorder
	once sync.Once
}

func (p *panicker) OnEvent(e int) {
	panicked := false
	p.once.Do(func() { panicked = true })
	if panicked {
		panic("boom")
	}
	p.recorder.OnEvent(e)
}

func TestPanickingListenerStillReceivesLaterEvents(t *testing.T) {
	b := bus.New(bus.Options[int]{})
	p := &panicker{}
	other := &recorder{}
	b.Subscribe(p)
	b.Subscribe(other)

	for _, e := range sequence(5) {
		b.Publish(e)
	}
	b.Close()

	if got, want := p.events(), []int{1, 2, 3, 4}; !equal(got, want) {
		t.Fatalf("panicking listener got %v, want %v", got, want)
	}
	if got, want := other.events(), sequence(5); !equal(got, want) {
		t.Fatalf("other listener got %v, want %v", got, want)
	}
}
