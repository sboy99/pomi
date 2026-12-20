package daemon

import (
	"context"

	"github.com/sboy99/pomi/internal/bus"
	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
	"github.com/sboy99/pomi/internal/menubar"
)

// MenuBar is the menu bar the daemon shows. It listens to every session's
// events; Run blocks until Close.
type MenuBar interface {
	bus.Listener[machine.Event]
	Run() error
	Close()
}

var _ menubar.Controller = (*Daemon)(nil)

// Start begins a session with the default preset, as an ipc start would.
func (d *Daemon) Start() error {
	settings := machine.DefaultSettings()
	return d.start(context.Background(), ipc.Request{Action: ipc.ActionStart, Settings: &settings}).Err()
}

// Pause pauses the running session.
func (d *Daemon) Pause() error {
	return d.control(func(s Session) error { return s.Pause() }).Err()
}

// Resume resumes the paused session.
func (d *Daemon) Resume() error {
	return d.control(func(s Session) error { return s.Resume() }).Err()
}

// Skip skips to the next phase.
func (d *Daemon) Skip() error {
	return d.control(func(s Session) error { return s.Skip() }).Err()
}

// Quit stops any session, discarding its state, and ends the daemon.
func (d *Daemon) Quit() {
	d.requestShutdown()
}

// serveWithMenu serves on a goroutine and gives the calling goroutine to the
// menu bar. A menu bar that cannot start is logged and dropped; the daemon
// carries on without it.
func (d *Daemon) serveWithMenu(ctx context.Context, opts Options) error {
	bar := opts.MenuBar(d)
	d.setMenuBar(bar)
	done := make(chan error, 1)
	go func() {
		err := d.serve(ctx, opts)
		bar.Close()
		done <- err
	}()
	if err := bar.Run(); err != nil {
		d.logf("error: menu bar: %v; continuing without it", err)
		d.setMenuBar(nil)
	}
	return <-done
}

func (d *Daemon) setMenuBar(bar MenuBar) {
	d.mu.Lock()
	d.menu = bar
	d.mu.Unlock()
	d.touch()
}

func (d *Daemon) hasMenuBar() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.menu != nil
}
