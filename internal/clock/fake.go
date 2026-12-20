package clock

import (
	"runtime"
	"sort"
	"sync"
	"time"
)

const (
	// settleTimeout bounds, in real time, how long Advance waits after a
	// firing for the consumer to react by arming or stopping a timer. It is
	// only reached when the consumer reacts with neither (for example a
	// final firing), so it is a ceiling, not a typical cost.
	settleTimeout = 100 * time.Millisecond
	// drainTimeout bounds how long Advance waits for a consumer to receive
	// a fired timer; it keeps Advance from hanging when nobody reads.
	drainTimeout = 100 * time.Millisecond
)

// Fake is a manually driven Clock for tests. Time only moves on Advance.
type Fake struct {
	mu    sync.Mutex
	armed *sync.Cond
	now   time.Time
	live  []*fakeTimer
	gen   uint64 // bumped whenever a timer is armed or stopped
}

// NewFake returns a Fake whose Now() starts at start.
func NewFake(start time.Time) *Fake {
	f := &Fake{now: start}
	f.armed = sync.NewCond(&f.mu)
	return f
}

// Now returns the fake time.
func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// NewTimer arms a timer due d from the fake Now().
func (f *Fake) NewTimer(d time.Duration) Timer {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := &fakeTimer{f: f, deadline: f.now.Add(d), ch: make(chan time.Time, 1)}
	f.live = append(f.live, t)
	f.gen++
	f.armed.Broadcast()
	return t
}

// Advance moves time forward by d. Due timers fire in deadline order; Now()
// reports each deadline while it fires. After each firing Advance waits until
// the consumer has received it and then until the consumer arms or stops a
// timer (the sign it has acted on the firing), bounded by settleTimeout when
// it does neither. So one large Advance can cross several phases of a
// consumer that re-arms from its own goroutine.
func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	target := f.now.Add(d)
	f.mu.Unlock()

	for {
		t, gen := f.fireNext(target)
		if t == nil {
			break
		}
		f.awaitConsumer(t.ch, gen)
	}

	f.mu.Lock()
	f.now = target
	f.mu.Unlock()
}

// fireNext fires the earliest timer due by target, or returns nil if none.
// It also returns the arm/stop generation observed just after firing.
func (f *Fake) fireNext(target time.Time) (*fakeTimer, uint64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.live) == 0 {
		return nil, 0
	}
	sort.SliceStable(f.live, func(i, j int) bool { return f.live[i].deadline.Before(f.live[j].deadline) })
	next := f.live[0]
	if next.deadline.After(target) {
		return nil, 0
	}
	f.live = f.live[1:]
	f.now = next.deadline
	next.ch <- next.deadline
	return next, f.gen
}

// awaitConsumer waits for ch to be received from, then for a timer to be
// armed or stopped after generation gen, each bounded in real time.
func (f *Fake) awaitConsumer(ch chan time.Time, gen uint64) {
	spinUntil(drainTimeout, func() bool { return len(ch) == 0 })
	spinUntil(settleTimeout, func() bool {
		f.mu.Lock()
		defer f.mu.Unlock()
		return f.gen != gen
	})
}

func spinUntil(limit time.Duration, done func() bool) {
	deadline := time.Now().Add(limit)
	for !done() && time.Now().Before(deadline) {
		runtime.Gosched()
	}
}

// BlockUntil returns once at least n timers are armed. Stopped and fired
// timers are not counted.
func (f *Fake) BlockUntil(n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for len(f.live) < n {
		f.armed.Wait()
	}
}

type fakeTimer struct {
	f        *Fake
	deadline time.Time
	ch       chan time.Time
}

func (t *fakeTimer) C() <-chan time.Time { return t.ch }

// Stop disarms the timer and reports whether it was still armed.
func (t *fakeTimer) Stop() bool {
	t.f.mu.Lock()
	defer t.f.mu.Unlock()
	for i, l := range t.f.live {
		if l == t {
			t.f.live = append(t.f.live[:i:i], t.f.live[i+1:]...)
			t.f.gen++
			return true
		}
	}
	return false
}
