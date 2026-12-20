package notify

// noopNotifier ignores every notification.
type noopNotifier struct{}

// Notify does nothing and returns nil.
func (noopNotifier) Notify(Notification) error { return nil }
