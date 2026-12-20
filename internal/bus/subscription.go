package bus

import "sync"

// subscription owns one listener's inbox and the goroutine that drains it.
type subscription[T any] struct {
	inbox    chan T
	listener Listener[T]
}

// newSubscription creates a subscription with an inbox of the given size and
// starts its delivery goroutine, tracked by wg.
func newSubscription[T any](l Listener[T], buffer int, wg *sync.WaitGroup) *subscription[T] {
	s := &subscription[T]{inbox: make(chan T, buffer), listener: l}
	wg.Add(1)
	go s.run(wg)
	return s
}

// run delivers queued events in order until the inbox is closed and empty.
func (s *subscription[T]) run(wg *sync.WaitGroup) {
	defer wg.Done()
	for e := range s.inbox {
		s.deliver(e)
	}
}

// enqueue puts e in the inbox. When the inbox is full a droppable event is
// dropped; any other event blocks until there is room.
func (s *subscription[T]) enqueue(e T, droppable bool) {
	if !droppable {
		s.inbox <- e
		return
	}
	select {
	case s.inbox <- e:
	default:
	}
}

// deliver calls OnEvent, recovering a panic so only that call is lost.
func (s *subscription[T]) deliver(e T) {
	defer func() { _ = recover() }()
	s.listener.OnEvent(e)
}

// close stops accepting events; queued events are still delivered.
func (s *subscription[T]) close() {
	close(s.inbox)
}
