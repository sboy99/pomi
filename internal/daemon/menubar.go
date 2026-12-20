package daemon

import (
	"context"
	"fmt"
	"os/exec"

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

// DocsURL is the project page About Pomi opens.
const DocsURL = "https://github.com/sboy99/pomi"

// Start begins a session with preset p, as an ipc start would.
func (d *Daemon) Start(p machine.Preset) error {
	settings := machine.DefaultSettings()
	settings.Preset = p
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

// Stop ends the running session; the daemon stays up.
func (d *Daemon) Stop() error {
	return d.stop().Err()
}

// Muted reports whether sounds are off.
func (d *Daemon) Muted() bool { return !d.sound.On() }

// SetMuted turns sounds off (true) or on (false) for every session, until the
// daemon exits.
func (d *Daemon) SetMuted(on bool) { d.sound.Set(!on) }

// Notify reports whether desktop notifications are on.
func (d *Daemon) Notify() bool { return d.notifications.On() }

// SetNotify turns desktop notifications on or off for every session, until
// the daemon exits.
func (d *Daemon) SetNotify(on bool) { d.notifications.Set(on) }

// OpenDocs opens the project page in the default browser.
func (d *Daemon) OpenDocs() error {
	if err := d.open(DocsURL); err != nil {
		return fmt.Errorf("open %s: %w", DocsURL, err)
	}
	return nil
}

// SetOpener replaces how OpenDocs opens a URL. Tests use it to avoid a browser.
func (d *Daemon) SetOpener(open func(url string) error) { d.open = open }

// openInBrowser runs the macOS open command; the daemon only needs it where
// the menu bar exists.
func openInBrowser(url string) error {
	return exec.Command("open", url).Run()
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
