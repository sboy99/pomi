package machine

import (
	"context"
	"sync"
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
	// mu guards exited.
	mu sync.Mutex
	// exited is non-nil while Run is active and is closed when it returns.
	exited chan struct{}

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
		state:    State{Status: StatusIdle, Lives: settings.Lives, Warn: settings.Warn},
	}, nil
}

// Run starts the session and blocks until the plan finishes, a stop command
// arrives or ctx is cancelled. It returns nil on plan end or stop and the
// context error on cancel; a session-ended event is published either way.
// A concurrent Run returns ErrAlreadyRunning.
func (m *Machine) Run(ctx context.Context) error {
	exited, ok := m.enter()
	if !ok {
		return ErrAlreadyRunning
	}
	defer m.leave(exited)

	m.phaseIndex = 0
	m.startPhase()
	return m.loop(ctx)
}

// enter marks Run active and returns the channel closed when it leaves. It
// reports false when a Run is already active.
func (m *Machine) enter() (chan struct{}, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.exited != nil {
		return nil, false
	}
	m.exited = make(chan struct{})
	return m.exited, true
}

// leave marks Run inactive and releases commands waiting on exited.
func (m *Machine) leave(exited chan struct{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.exited = nil
	close(exited)
}

// activeExit returns the exit channel of the active Run, or nil when idle.
func (m *Machine) activeExit() chan struct{} {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.exited
}
