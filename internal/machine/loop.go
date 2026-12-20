package machine

import (
	"context"
	"time"
)

// loop is the machine's single goroutine: it reacts to the cue timer, the
// second timer, commands and context cancellation until the session is done.
func (m *Machine) loop(ctx context.Context) error {
	for m.state.Status != StatusDone {
		select {
		case <-ctx.Done():
			m.finish(true)
			return ctx.Err()
		case <-m.cueTimer:
			m.onCueTimer()
		case <-m.secondTimer:
			m.tickSecond()
		case cmd := <-m.commands:
			cmd.apply(m)
		}
	}
	return nil
}

// onCueTimer fires every cue that is due and schedules the next one.
func (m *Machine) onCueTimer() {
	m.syncElapsed()
	if m.fireDueCues() {
		m.armCue()
	}
}

// tickSecond publishes the per-second event. Cues due at the same instant are
// fired first, and nothing is published if that ended the phase.
func (m *Machine) tickSecond() {
	m.syncElapsed()
	if !m.fireDueCues() {
		return
	}
	m.publish(Event{Kind: EventSecondPassed})
	m.armSecond()
}

// syncElapsed brings state up to the clock's current time.
func (m *Machine) syncElapsed() {
	m.state = m.state.advance(m.clock.Now())
}

func (m *Machine) armCue() {
	d, ok := m.nextCueIn()
	if !ok {
		m.cueTimer = nil
		return
	}
	m.cueTimer = m.clock.After(d)
}

func (m *Machine) armSecond() {
	m.secondTimer = m.clock.After(m.untilNextSecond())
}

// stopTimers clears both timers.
func (m *Machine) stopTimers() {
	m.cueTimer, m.secondTimer = nil, nil
}

// nextCueIn returns how long until the next cue is due, and false when none is left.
func (m *Machine) nextCueIn() (time.Duration, bool) {
	if len(m.cues) == 0 {
		return 0, false
	}
	return max(m.cues[0].Offset-m.state.Elapsed, 0), true
}

// untilNextSecond returns how long until elapsed reaches the next whole second.
func (m *Machine) untilNextSecond() time.Duration {
	return time.Second - m.state.Elapsed%time.Second
}
