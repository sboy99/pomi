package clock

import (
	"runtime"
	"sort"
	"sync"
	"time"
)

const (
	// yieldSpins bounds how long Advance waits for a consumer to drain a
	// fired timer before moving on; it keeps Advance from hanging when
	// nobody reads the channel.
	yieldSpins = 10000
	// settleSpins gives the consumer a few more scheduler turns to act on
	// what it received, while Now() still shows the deadline.
	settleSpins = 50
)

// Fake is a manually driven Clock for tests. Time only moves on Advance.
type Fake struct {
	mu    sync.Mutex
	armed *sync.Cond
	now   time.Time
	live  []*fakeTimer
}

// NewFake returns a Fake whose Now() starts at start.
func NewFake(start time.Time) *Fake {
	f := &Fake{now: start}
	f.armed = sync.NewCond(&f.mu)
	return f
}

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
	f.armed.Broadcast()
	return t
}

// Advance moves time forward by d. Due timers fire in deadline order; Now()
// reports each deadline while it fires, and Advance yields after each firing
// so the consumer can handle it before the next one.
func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	target := f.now.Add(d)
	f.mu.Unlock()

	for {
		t := f.fireNext(target)
		if t == nil {
			break
		}
		yieldUntilDrained(t.ch)
	}

	f.mu.Lock()
	f.now = target
	f.mu.Unlock()
}

// fireNext fires the earliest timer due by target, or returns nil if none.
func (f *Fake) fireNext(target time.Time) *fakeTimer {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.live) == 0 {
		return nil
	}
	sort.SliceStable(f.live, func(i, j int) bool { return f.live[i].deadline.Before(f.live[j].deadline) })
	next := f.live[0]
	if next.deadline.After(target) {
		return nil
	}
	f.live = f.live[1:]
	f.now = next.deadline
	next.ch <- next.deadline
	return next
}

func yieldUntilDrained(ch chan time.Time) {
	for i := 0; i < yieldSpins && len(ch) > 0; i++ {
		runtime.Gosched()
	}
	for i := 0; i < settleSpins; i++ {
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
			return true
		}
	}
	return false
}
