package machine

// startPhase begins the phase at phaseIndex: it resets state, loads the cues,
// publishes phase_started, arms the second timer, fires the cues due at
// offset 0 and arms the cue timer. It finishes the session when the plan has no such phase.
func (m *Machine) startPhase() {
	phase, ok := m.plan.Next(m.phaseIndex)
	if !ok {
		m.finish()
		return
	}
	m.state = m.state.begin(phase, m.plan.Lives(), m.clock.Now())
	m.cues = cuesFor(phase, m.settings)
	m.publish(Event{Kind: EventPhaseStarted})
	m.armSecond()
	if m.fireDueCues() {
		m.armCue()
	}
}

// fireDueCues publishes every cue whose offset has been reached. When the end
// cue fires the phase ends and the next one starts. It reports whether the
// phase carries on (false when it ended or the session finished).
func (m *Machine) fireDueCues() bool {
	for len(m.cues) > 0 && m.cues[0].Offset <= m.state.Elapsed {
		cue := m.cues[0]
		m.cues = m.cues[1:]
		m.publish(Event{Kind: EventCueFired, Cue: cue.Kind})
		if cue.Kind == CueEnd {
			m.endPhase()
			return false
		}
	}
	return true
}

// endPhase moves on to the next phase, or finishes the session.
func (m *Machine) endPhase() {
	m.stopTimers()
	m.phaseIndex++
	m.startPhase()
}

// finish marks the session done and publishes session_ended exactly once.
func (m *Machine) finish() {
	if m.state.Status == StatusDone {
		return
	}
	m.stopTimers()
	m.cues = nil
	m.state = m.state.finish()
	m.publish(Event{Kind: EventSessionEnded})
}

// publish stamps e with a copy of the state and the clock's time, and sends it.
func (m *Machine) publish(e Event) {
	e.State = m.state
	e.At = m.clock.Now()
	m.bus.Publish(e)
}
