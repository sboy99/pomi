package session

import (
	"time"

	"github.com/sboy99/pomi/internal/clock"
)

// machine is the state owned by the Run goroutine. Nothing outside Run
// touches it; only immutable values (State, Event, Summary) leave it.
type machine struct {
	r     *Runner
	start time.Time

	idx     int
	phase   Phase
	cues    []Cue
	nextCue int

	paused   bool
	base     time.Duration // active time in the phase before segStart
	segStart time.Time     // when the running segment began
	timer    clock.Timer

	summary Summary
	last    State // snapshot taken when the session ended
}

func newMachine(r *Runner) *machine {
	return &machine{r: r}
}

func (m *machine) timerC() <-chan time.Time {
	if m.timer == nil {
		return nil
	}
	return m.timer.C()
}

// begin announces the session and starts the first phase.
func (m *machine) begin() bool {
	m.start = m.r.clk.Now()
	m.emit(Event{Type: EventSessionStarted})
	return m.beginPhase(0)
}

func (m *machine) elapsed() time.Duration {
	if m.paused {
		return m.base
	}
	return m.base + m.r.clk.Now().Sub(m.segStart)
}

func (m *machine) snapshot() State {
	el := min(m.elapsed(), m.phase.Length)
	st := State{
		Phase:        m.phase.Kind,
		Round:        m.phase.Round,
		Rounds:       m.r.plan.Rounds(),
		Paused:       m.paused,
		Remaining:    m.phase.Length - el,
		SessionStart: m.start,
	}
	if !m.paused {
		st.PhaseEnd = m.r.clk.Now().Add(st.Remaining)
	}
	return st
}

func (m *machine) emit(e Event) {
	e.State = m.snapshot()
	for _, l := range m.r.listeners {
		l.OnEvent(e)
	}
}

// beginPhase starts phase idx, staying paused if the session is paused.
// It reports true when the plan has no such phase and the session ended.
func (m *machine) beginPhase(idx int) bool {
	p, ok := m.r.plan.Phase(idx)
	if !ok {
		m.finish(ReasonCompleted)
		return true
	}
	m.idx, m.phase = idx, p
	m.cues, m.nextCue = Schedule(p, m.r.warnLead), 0
	m.base, m.segStart = 0, m.r.clk.Now()
	m.emit(Event{Type: EventPhaseStarted})
	if !m.paused {
		m.fireDue()
		m.arm()
	}
	return false
}

// fireDue announces every cue whose offset has been reached.
func (m *machine) fireDue() {
	el := m.elapsed()
	for m.nextCue < len(m.cues) && m.cues[m.nextCue].Offset <= el {
		m.emit(Event{Type: EventCueFired, Cue: m.cues[m.nextCue].Kind})
		m.nextCue++
	}
}

// arm sets one timer for the next cue or the phase end, whichever is first.
func (m *machine) arm() {
	due := m.phase.Length
	if m.nextCue < len(m.cues) && m.cues[m.nextCue].Offset < due {
		due = m.cues[m.nextCue].Offset
	}
	m.timer = m.r.clk.NewTimer(max(due-m.elapsed(), 0))
}

func (m *machine) stopTimer() {
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
}

func (m *machine) onTimer() bool {
	m.timer = nil
	m.fireDue()
	if m.elapsed() >= m.phase.Length {
		return m.endPhase(true)
	}
	m.arm()
	return false
}

// bookPhase stops the timer and adds the current phase to the summary.
func (m *machine) bookPhase(ranToCompletion bool) {
	m.stopTimer()
	m.summary = m.summary.withPhase(m.phase.Kind, min(m.elapsed(), m.phase.Length), ranToCompletion)
}

// endPhase books the phase into the summary and moves to the next one.
func (m *machine) endPhase(ranToCompletion bool) bool {
	m.bookPhase(ranToCompletion)
	return m.beginPhase(m.idx + 1)
}

func (m *machine) finish(reason EndReason) {
	m.summary = m.summary.withReason(reason)
	m.emit(Event{Type: EventSessionEnded, Summary: m.summary})
	m.last = m.snapshot()
}

// abort ends the session because the context was cancelled.
func (m *machine) abort() {
	m.bookPhase(false)
	m.finish(ReasonStopped)
}

func (m *machine) handle(c command) bool {
	ended := false
	switch c.kind {
	case cmdPause:
		m.pause()
	case cmdResume:
		m.resume()
	case cmdSkip:
		m.emit(Event{Type: EventSkipped})
		ended = m.endPhase(false)
	case cmdStop:
		m.abort()
		ended = true
	}
	st := m.snapshot()
	if ended {
		st = m.last
	}
	c.reply <- st
	return ended
}

func (m *machine) pause() {
	if m.paused {
		return
	}
	m.stopTimer()
	m.base = m.elapsed()
	m.paused = true
	m.emit(Event{Type: EventPaused})
}

func (m *machine) resume() {
	if !m.paused {
		return
	}
	m.paused = false
	m.segStart = m.r.clk.Now()
	for m.nextCue < len(m.cues) && m.cues[m.nextCue].Offset < m.base {
		m.nextCue++ // passed while the countdown was frozen: dropped, not replayed
	}
	m.emit(Event{Type: EventResumed})
	m.fireDue()
	m.arm()
}
