package sound

import "os/exec"

// execRunner starts real processes and reaps them in the background.
type execRunner struct{}

// Start launches name with args and returns once the process has started,
// without waiting for it to exit. A background goroutine reaps the process so
// it does not linger as a zombie.
func (execRunner) Start(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		// The exit status of a fire-and-forget sound player is of no use to
		// the caller; Wait is called only to reap the process.
		_ = cmd.Wait()
	}()
	return nil
}
