package machine

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/sboy99/pomi/internal/bus"
	"github.com/sboy99/pomi/internal/clock"
)

// Machine runs one Pomodoro session. Everything below the guard field is owned
// by the goroutine running Run, which is its only reader and writer.
type Machine struct {
	settings Settings
	clock    clock.Clock
	bus      *bus.Bus[Event]
	plan     Plan

	// commands carries control commands into the loop.
	commands chan command
	// running is true while Run is active.
	running atomic.Bool
	// exited is closed when the current Run returns; nil before the first Run.
	exited atomic.Pointer[chan struct{}]

	state      State
	phaseIndex int
	cues       []Cue
	// cueTimer and secondTimer are nil while their timer is stopped.
	cueTimer    <-chan time.Time
	secondTimer <-chan time.Time
}

// New validates settings and returns an idle Machine publishing to b.
func New(settings Settings, c clock.Clock, b *bus.Bus[Event]) (*Machine, error) {
	if err := settings.Validate(); err != nil {
		return nil, err
	}
	return &Machine{
		settings: settings,
		clock:    c,
		bus:      b,
		plan:     NewPlan(settings),
		commands: make(chan command),
		state:    State{Status: StatusIdle, Lives: settings.Lives},
	}, nil
}

// Run starts the session and blocks until the plan finishes, a stop command
// arrives or ctx is cancelled. It returns nil on plan end or stop and the
// context error on cancel; a session-ended event is published either way.
// A concurrent Run returns ErrAlreadyRunning.
func (m *Machine) Run(ctx context.Context) error {
	if !m.running.CompareAndSwap(false, true) {
		return ErrAlreadyRunning
	}
	exited := make(chan struct{})
	m.exited.Store(&exited)
	defer func() {
		m.running.Store(false)
		close(exited)
	}()

	m.phaseIndex = 0
	m.startPhase()
	return m.loop(ctx)
}
