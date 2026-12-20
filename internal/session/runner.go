package session

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/sboy99/pomi/internal/clock"
)

var (
	// ErrNotRunning is returned by control calls once the session has ended.
	ErrNotRunning = errors.New("session: not running")
	// ErrAlreadyRun is returned when Run is called more than once.
	ErrAlreadyRun = errors.New("session: runner already used")
)

type commandKind int

const (
	cmdPause commandKind = iota
	cmdResume
	cmdSkip
	cmdStop
	cmdState
)

type command struct {
	kind  commandKind
	reply chan State
}

// Runner walks a Plan against a Clock and announces Events. One goroutine
// (Run) owns all mutable state; control calls send a command and wait for
// the reply (see ADR-0001).
type Runner struct {
	plan      Plan
	warnLead  time.Duration
	clk       clock.Clock
	listeners []Listener

	cmds    chan command
	done    chan struct{}
	final   State // written before done closes
	started atomic.Bool
}

// NewRunner builds a runner. warnLead is the warning lead time; 0 disables it.
func NewRunner(plan Plan, warnLead time.Duration, clk clock.Clock, listeners ...Listener) *Runner {
	return &Runner{
		plan:      plan,
		warnLead:  warnLead,
		clk:       clk,
		listeners: listeners,
		cmds:      make(chan command),
		done:      make(chan struct{}),
	}
}

// Run drives the session until it completes or is stopped (nil), or until
// ctx is cancelled (wrapped context error).
func (r *Runner) Run(ctx context.Context) error {
	if !r.started.CompareAndSwap(false, true) {
		return ErrAlreadyRun
	}
	defer close(r.done)

	m := newMachine(r)
	ended := m.begin()
	for !ended {
		select {
		case <-m.timerC():
			ended = m.onTimer()
		case c := <-r.cmds:
			ended = m.handle(c)
		case <-ctx.Done():
			m.abort()
			r.final = m.snapshot()
			return fmt.Errorf("session: run cancelled: %w", ctx.Err())
		}
	}
	r.final = m.last
	return nil
}

// Pause freezes the timer. It is a no-op when already paused.
func (r *Runner) Pause() error { return r.control(cmdPause) }

// Resume restarts a paused timer. It is a no-op when not paused.
func (r *Runner) Resume() error { return r.control(cmdResume) }

// Skip ends the current phase early and starts the next one.
func (r *Runner) Skip() error { return r.control(cmdSkip) }

// Stop ends the session at once.
func (r *Runner) Stop() error { return r.control(cmdStop) }

// State returns a snapshot of the session; after the session ended it is the
// final snapshot. It blocks until Run has started.
func (r *Runner) State() State {
	st, _ := r.send(cmdState)
	return st
}

func (r *Runner) control(k commandKind) error {
	_, err := r.send(k)
	return err
}

func (r *Runner) send(k commandKind) (State, error) {
	c := command{kind: k, reply: make(chan State, 1)}
	select {
	case r.cmds <- c:
		return <-c.reply, nil
	case <-r.done:
		return r.final, ErrNotRunning
	}
}
