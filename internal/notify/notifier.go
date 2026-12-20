package notify

import "os/exec"

// Notifier shows a desktop notification.
type Notifier interface {
	// Notify shows n, silently.
	Notify(n Notification) error
}

// runner launches an external process and waits for it.
type runner interface {
	Run(name string, args ...string) error
}

// lookPathFunc finds an executable on PATH, like exec.LookPath.
type lookPathFunc func(file string) (string, error)

// execRunner is the runner backed by os/exec.
type execRunner struct{}

// Run runs the named program with args and waits for it to finish.
func (execRunner) Run(name string, args ...string) error {
	return exec.Command(name, args...).Run()
}

// NewNotifier returns the best notifier for this OS, or a no-op notifier when
// the OS or its notification tool is unsupported.
func NewNotifier() Notifier {
	return newNotifier(exec.LookPath, execRunner{})
}

// newNotifier picks the platform notifier using the injected seams.
func newNotifier(lookPath lookPathFunc, r runner) Notifier {
	return platformNotifier(lookPath, r)
}
