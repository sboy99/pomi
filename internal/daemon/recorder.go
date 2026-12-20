package daemon

import (
	"sync"

	"github.com/sboy99/pomi/internal/machine"
)

// recorder is a bus listener that remembers the latest state a session
// published, so the daemon can answer for a session that has finished.
type recorder struct {
	mu      sync.Mutex
	latest  machine.State
	seen    bool
	started chan struct{}
}

func newRecorder() *recorder { return &recorder{started: make(chan struct{})} }

// OnEvent implements bus.Listener.
func (r *recorder) OnEvent(e machine.Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.latest = e.State
	if !r.seen {
		r.seen = true
		close(r.started)
	}
}

// snapshot returns the latest state and whether any event arrived.
func (r *recorder) snapshot() (machine.State, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.latest, r.seen
}

// final returns the last state with its status forced to done.
func (r *recorder) final() machine.State {
	st, _ := r.snapshot()
	st.Status = machine.StatusDone
	return st
}
