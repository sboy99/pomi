package machine

// command is a control request run by the loop goroutine. Pause, resume, skip,
// stop and state implement it; the loop calls apply for each one it receives.
type command interface {
	apply(m *Machine)
}

// handler runs on the loop goroutine and may touch machine state.
type handler func(m *Machine) error

// request is a command that runs a handler and replies with its error.
type request struct {
	handle handler
	reply  chan error
}

func (r request) apply(m *Machine) { r.reply <- r.handle(m) }

// send runs h on the loop goroutine and returns its error. It returns
// ErrNotRunning, without blocking, when Run is not active or exits first.
func (m *Machine) send(h handler) error {
	exited := m.activeExit()
	if exited == nil {
		return ErrNotRunning
	}
	req := request{handle: h, reply: make(chan error, 1)}
	select {
	case m.commands <- req:
	case <-exited:
		return ErrNotRunning
	}
	return <-req.reply
}

// Pause freezes the session. It returns ErrNotRunning when no session runs
// and ErrAlreadyPaused when it is already paused.
func (m *Machine) Pause() error { return m.send((*Machine).handlePause) }

// Resume continues a paused session. It returns ErrNotRunning when no session
// runs and ErrNotPaused when it is not paused.
func (m *Machine) Resume() error { return m.send((*Machine).handleResume) }

func (m *Machine) handlePause() error {
	if m.state.Status == StatusPaused {
		return ErrAlreadyPaused
	}
	if m.state.Status != StatusRunning {
		return ErrNotRunning
	}
	m.syncElapsed()
	m.fireDueCues()
	if m.state.Status != StatusRunning {
		return nil
	}
	m.state = m.state.pause(m.clock.Now())
	m.stopTimers()
	m.publish(Event{Kind: EventPaused})
	return nil
}

func (m *Machine) handleResume() error {
	if m.state.Status == StatusRunning {
		return ErrNotPaused
	}
	if m.state.Status != StatusPaused {
		return ErrNotRunning
	}
	m.state = m.state.resume(m.clock.Now())
	m.armCue()
	m.armSecond()
	m.publish(Event{Kind: EventResumed})
	return nil
}

// Skip ends the current phase early, dropping its remaining cues, and starts
// the next phase or finishes the session. It works while running or paused and
// returns ErrNotRunning otherwise.
func (m *Machine) Skip() error { return m.send((*Machine).handleSkip) }

// Stop ends the session and returns its final state; Run then returns nil. It
// works while running or paused and returns ErrNotRunning otherwise.
func (m *Machine) Stop() (State, error) {
	var final State
	err := m.send(func(m *Machine) error { return m.handleStop(&final) })
	return final, err
}

// State returns a copy of the current state and publishes nothing. It returns
// ErrNotRunning when no session runs.
func (m *Machine) State() (State, error) {
	var current State
	err := m.send(func(m *Machine) error { return m.handleState(&current) })
	return current, err
}

// active reports whether a session is running or paused.
func (m *Machine) active() bool {
	return m.state.Status == StatusRunning || m.state.Status == StatusPaused
}

func (m *Machine) handleSkip() error {
	if !m.active() {
		return ErrNotRunning
	}
	m.syncElapsed()
	m.cues = nil
	m.publish(Event{Kind: EventSkipped})
	m.endPhase()
	return nil
}

func (m *Machine) handleStop(final *State) error {
	if !m.active() {
		return ErrNotRunning
	}
	m.finish(true)
	*final = m.state
	return nil
}

func (m *Machine) handleState(out *State) error {
	m.syncElapsed()
	*out = m.state
	return nil
}
