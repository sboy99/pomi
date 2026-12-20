package bus

import "sync"

// DefaultBuffer is the inbox size used when Options.Buffer is not positive.
const DefaultBuffer = 64

// Listener receives events from a Bus. OnEvent is called for one event at a
// time, in publish order, so implementations need no internal locking.
type Listener[T any] interface {
	// OnEvent handles a single event.
	OnEvent(e T)
}

// Options configures a Bus.
type Options[T any] struct {
	// Buffer is the inbox size per subscriber; DefaultBuffer when not positive.
	Buffer int
	// Droppable reports whether an event may be dropped when an inbox is full.
	// A nil predicate means nothing is droppable.
	Droppable func(e T) bool
}

// Bus fans events out to subscribers, each with its own buffered inbox and
// delivery goroutine.
type Bus[T any] struct {
	mu     sync.RWMutex
	subs   []*subscription[T]
	closed bool
	opts   Options[T]
	wg     sync.WaitGroup // subscriber goroutines
	pubs   sync.WaitGroup // in-flight Publish calls
}

// New returns a Bus with defaults applied to opts.
func New[T any](opts Options[T]) *Bus[T] {
	if opts.Buffer <= 0 {
		opts.Buffer = DefaultBuffer
	}
	if opts.Droppable == nil {
		opts.Droppable = func(T) bool { return false }
	}
	return &Bus[T]{opts: opts}
}

// Subscribe registers l and starts its delivery goroutine. It is a no-op
// after Close.
func (b *Bus[T]) Subscribe(l Listener[T]) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	s := newSubscription(l, b.opts.Buffer)
	b.subs = append(b.subs, s)
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		s.run()
	}()
}

// Publish delivers e to every subscriber's inbox. When an inbox is full, a
// droppable event is dropped for that subscriber and any other event waits for
// room. Every inbox is tried first without blocking, and only the full ones
// are waited on (concurrently), so a stuck subscriber never delays the others
// or Subscribe/Close bookkeeping. It is a no-op after Close.
func (b *Bus[T]) Publish(e T) {
	subs, ok := b.beginPublish()
	if !ok {
		return
	}
	defer b.pubs.Done()
	droppable := b.opts.Droppable(e)
	var full []*subscription[T]
	for _, s := range subs {
		if !s.tryEnqueue(e) && !droppable {
			full = append(full, s)
		}
	}
	waitForRoom(full, e)
}

// waitForRoom blocks until e is queued on every subscription in full.
func waitForRoom[T any](full []*subscription[T], e T) {
	var wg sync.WaitGroup
	for _, s := range full {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.enqueueWait(e)
		}()
	}
	wg.Wait()
}

// beginPublish snapshots the subscriptions and registers an in-flight
// publish, so Close cannot close inboxes until it finishes.
func (b *Bus[T]) beginPublish() ([]*subscription[T], bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.closed {
		return nil, false
	}
	b.pubs.Add(1)
	return b.subs[:len(b.subs):len(b.subs)], true
}

// Close stops accepting events, waits for in-flight publishes, then waits
// until every subscriber has been delivered everything already queued. It is
// safe to call more than once.
func (b *Bus[T]) Close() {
	b.mu.Lock()
	first := !b.closed
	b.closed = true
	subs := b.subs
	b.mu.Unlock()
	if first {
		b.pubs.Wait()
		for _, s := range subs {
			s.close()
		}
	}
	b.wg.Wait()
}
