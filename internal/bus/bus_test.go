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

const droppableFrom = 100

func droppableBus(buffer int) *bus.Bus[int] {
	return bus.New(bus.Options[int]{
		Buffer:    buffer,
		Droppable: func(e int) bool { return e >= droppableFrom },
	})
}

func TestDroppableEventDroppedOnlyWhenInboxFull(t *testing.T) {
	b := droppableBus(2)
	g := newGate()
	b.Subscribe(g)

	b.Publish(0)
	<-g.started // listener holds 0; inbox is empty
	b.Publish(droppableFrom)
	b.Publish(1) // inbox now full: [100, 1]
	b.Publish(droppableFrom + 1)
	close(g.release)
	b.Close()

	want := []int{0, droppableFrom, 1}
	if got := g.events(); !equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestNonDroppableEventWaitsForRoom(t *testing.T) {
	b := droppableBus(1)
	g := newGate()
	b.Subscribe(g)

	b.Publish(0)
	<-g.started
	b.Publish(1) // inbox full
	published := make(chan struct{})
	go func() { b.Publish(2); close(published) }()
	close(g.release)
	<-published
	b.Close()

	if got, want := g.events(), sequence(3); !equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// counter is a Listener[int] that records events and reports each on a channel.
type counter struct {
	recorder
	got chan struct{}
}

func (c *counter) OnEvent(e int) {
	c.recorder.OnEvent(e)
	c.got <- struct{}{}
}

func TestBlockedSubscriberDoesNotDelayOthers(t *testing.T) {
	const n = 50
	b := droppableBus(n)
	blocked := newGate()
	normal := &counter{got: make(chan struct{}, n)}
	b.Subscribe(blocked)
	b.Subscribe(normal)

	want := sequence(n)
	for _, e := range want {
		b.Publish(e)
	}
	for range n {
		<-normal.got // would hang if the blocked listener starved it
	}
	close(blocked.release)
	b.Close()

	if got := normal.events(); !equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestSubscribeIsNotStalledByBlockedPublish(_ *testing.T) {
	b := droppableBus(1)
	g := newGate()
	b.Subscribe(g)
	b.Publish(0)
	<-g.started
	b.Publish(1)    // inbox full
	go b.Publish(2) // blocks until the gate opens

	subscribed := make(chan struct{})
	go func() { b.Subscribe(&recorder{}); close(subscribed) }()
	<-subscribed

	close(g.release)
	b.Close()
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
