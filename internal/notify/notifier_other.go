//go:build !darwin && !linux

package notify

// platformNotifier returns the notifier for this OS; currently a no-op.
func platformNotifier(_ lookPathFunc, _ runner) Notifier { return noopNotifier{} }
