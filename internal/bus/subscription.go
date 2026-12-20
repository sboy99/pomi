package bus

// subscription owns one listener's inbox and the goroutine that drains it.
type subscription[T any] struct {
	inbox    chan T
	listener Listener[T]
}

// newSubscription creates a subscription with an inbox of the given size.
// The caller starts run.
func newSubscription[T any](l Listener[T], buffer int) *subscription[T] {
	return &subscription[T]{inbox: make(chan T, buffer), listener: l}
}

// run delivers queued events in order until the inbox is closed and empty.
func (s *subscription[T]) run() {
	for e := range s.inbox {
		s.deliver(e)
	}
}

// tryEnqueue puts e in the inbox without blocking and reports whether it fit.
func (s *subscription[T]) tryEnqueue(e T) bool {
	select {
	case s.inbox <- e:
		return true
	default:
		return false
	}
}

// enqueueWait puts e in the inbox, blocking until there is room.
func (s *subscription[T]) enqueueWait(e T) {
	s.inbox <- e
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
